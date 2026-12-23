package cli

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

var escapes = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

type fakeScreen struct {
	sync.Mutex
	all, recent string
}

func (f *fakeScreen) Write(b []byte) (int, error) {
	f.Lock()
	defer f.Unlock()
	f.all += string(b)
	f.recent += escapes.ReplaceAllString(string(b), "")
	return len(b), nil
}

func (f *fakeScreen) saw(text string) bool {
	f.Lock()
	defer f.Unlock()
	if !strings.Contains(f.recent, text) {
		return false
	}
	f.recent = ""
	return true
}

type press struct{ after, key string }

// drive opens the setup screen on a fake terminal. Each key waits for its text.
func drive(t *testing.T, a *application, cols int, keys ...press) *fakeScreen {
	t.Helper()
	return driveAt(t, a, cols, time.Millisecond, keys...)
}

func driveAt(t *testing.T, a *application, cols int, tick time.Duration, keys ...press) *fakeScreen {
	t.Helper()
	screen := &fakeScreen{}
	a.interactive = true
	a.testDisplay = func() *display {
		ch := make(chan string)
		go func() {
			defer close(ch)
			for _, k := range keys {
				for deadline := time.Now().Add(10 * time.Second); !screen.saw(k.after); time.Sleep(time.Millisecond) {
					if time.Now().After(deadline) {
						t.Errorf("never saw %q", k.after)
						return
					}
				}
				ch <- k.key
			}
		}()
		return &display{out: screen, keys: ch, tick: tick, size: func() (int, int) { return cols, 40 },
			close: func() { _, _ = io.WriteString(screen, "[closed]") }}
	}
	return screen
}

func setupHome(t *testing.T) (home, profile string) {
	home = isolate(t)
	t.Setenv("PATH", t.TempDir())
	t.Setenv("SHELL", "/bin/zsh")
	t.Setenv("ZDOTDIR", "")
	writeTestFile(t, filepath.Join(home, ".codex", "AGENTS.md"), "Original")
	writeTestFile(t, filepath.Join(home, ".claude", "CLAUDE.md"), "Other")
	profile = filepath.Join(home, ".zshrc")
	writeTestFile(t, profile, "alias ll='ls -l'") // No final newline.
	return home, profile
}

func TestSetupScreenInstallsWithOneEnter(t *testing.T) {
	home, profile := setupHome(t)
	a := testApp(t, nil) // Any request fails the test.
	drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "q"})
	invoke(t, a, 0, "init")
	target, _ := nativePath()
	claude, codex := filepath.Join(home, ".claude", "CLAUDE.md"), filepath.Join(home, ".codex", "AGENTS.md")
	if !exists(target) || !strings.Contains(textFile(t, claude), routingRule) || !strings.Contains(textFile(t, codex), routingRule) {
		t.Fatal("one Enter should install the CLI and both agents")
	}
	if runtime.GOOS != "windows" {
		if got := textFile(t, profile); got != "alias ll='ls -l'\n"+shellBlock(profile) {
			t.Fatalf("unexpected profile %q", got)
		}
	}
	added := textFile(t, profile)
	a.testDisplay = nil
	invoke(t, a, 0, "setup", "undo", "--yes")
	if textFile(t, claude) != "Other" || textFile(t, codex) != "Original" || textFile(t, profile) != added {
		t.Fatal("undo should disconnect agents and keep the command on PATH")
	}
	invoke(t, a, 0, "uninstall", "--yes")
	if exists(target) || textFile(t, profile) != "alias ll='ls -l'" {
		t.Fatalf("uninstall should restore the profile, got %q", textFile(t, profile))
	}
}

func TestSetupScreenIgnoresKeysTypedAhead(t *testing.T) {
	home, profile := setupHome(t)
	a := testApp(t, nil)
	// An Enter already waiting in the terminal arrives before the key hints.
	screen := driveAt(t, a, 100, 100*time.Millisecond, press{"", "\r"}, press{"enter install", "q"})
	out, _ := invoke(t, a, 0, "init")
	target, _ := nativePath()
	if exists(target) || !strings.Contains(out, "Cancelled.") || textFile(t, profile) != "alias ll='ls -l'" ||
		textFile(t, filepath.Join(home, ".codex", "AGENTS.md")) != "Original" {
		t.Fatal("a stray Enter approved setup", out)
	}
	if !strings.Contains(screen.all, "[closed]") {
		t.Fatal("terminal was not restored")
	}
	drive(t, a, 100, press{"enter install", "\x03"})
	invoke(t, a, 130, "init")
	drive(t, a, 100) // Input closes.
	invoke(t, a, 0, "init")
	if exists(target) {
		t.Fatal("installed after an interruption")
	}
}

func TestSetupScreenSelectionAndFreeSearch(t *testing.T) {
	home, profile := setupHome(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "never-send")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/search" || r.Header.Get("Authorization") != "" || r.Header.Get("X-API-Key") != "" {
			t.Error("the sample must be one anonymous search", r.URL.Path)
		}
		_, _ = io.WriteString(w, `{"results":[{"title":"Webhooks","url":"https://docs.stripe.com/webhooks"}]}`)
	})
	keys := []press{{"enter install", " "}} // Skip Claude Code.
	if runtime.GOOS != "windows" {
		keys = append(keys, press{"enter install", "\x1b[A"}, press{"enter install", " "}) // Wrap to PATH and skip it.
	}
	keys = append(keys, press{"enter install", "d"}, press{".codex", "\r"}, press{"enter try a free search", "\r"})
	screen := drive(t, a, 100, keys...)
	out, stderr := invoke(t, a, 0, "init")
	if textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")) != "Other" || textFile(t, profile) != "alias ll='ls -l'" {
		t.Fatal("changed something that was unchecked")
	}
	if !strings.Contains(textFile(t, filepath.Join(home, ".codex", "AGENTS.md")), routingRule) {
		t.Fatal("skipped the checked agent")
	}
	if !strings.Contains(out, "https://docs.stripe.com/webhooks") || !strings.Contains(stderr, ".local") {
		t.Fatal("expected search results and PATH help", out, stderr)
	}
	if strings.Contains(escapes.ReplaceAllString(screen.all, ""), "sign in") {
		t.Fatal("offered sign-in despite an API key")
	}

	a = testApp(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTooManyRequests) })
	drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "\r"})
	if _, stderr = invoke(t, a, 0, "init"); !strings.Contains(stderr, "Setup is complete.") {
		t.Fatal("a rate limit must not fail setup", stderr)
	}
	screen = drive(t, a, 100, press{"enter install", "\r"})
	if _, stderr = invoke(t, a, 0, "init", "--offline"); strings.Contains(stderr, "search") {
		t.Fatal("offline setup offered a request", stderr)
	}
	frames := strings.Split(screen.all, "\x1b[?2026h")
	last := frames[len(frames)-1]
	if !strings.Contains(last, "Ready") || strings.Contains(last, "finish") || !strings.Contains(last, logoRows(sweepFrames-1, logo256)[4]) {
		t.Fatal("the last frame should show the result and a complete logo")
	}
}

func TestSetupScreenLeavesUnusualFilesUnchecked(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symlinks need extra rights")
	}
	home, profile := setupHome(t)
	for _, path := range []string{filepath.Join(home, ".claude", "CLAUDE.md"), profile} {
		if err := os.Rename(path, path+".real"); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(path+".real", path); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(t, nil)
	screen := drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "q"})
	_, stderr := invoke(t, a, 0, "init")
	if !strings.Contains(textFile(t, filepath.Join(home, ".codex", "AGENTS.md")), routingRule) || textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")) != "Other" {
		t.Fatal("one symlink should not block the other agent")
	}
	if !strings.Contains(escapes.ReplaceAllString(screen.all, ""), "needs a look first") || !strings.Contains(stderr, "export PATH=") {
		t.Fatal("expected an explanation and manual PATH help", stderr)
	}
}

func TestSetupScreenFitsTheTerminal(t *testing.T) {
	setupHome(t)
	a := testApp(t, nil)
	a.version = "2.1.4-0.20261223015922-f4ba3d663dec"
	for _, cols := range []int{52, 60, 79, 80, 120} {
		drive(t, a, cols)
		s, err := a.newSetupScreen()
		if err != nil || s == nil {
			t.Fatal(cols, err)
		}
		for _, stage := range []setupStage{stagePick, stageWork, stageDone} {
			for _, files := range []bool{false, true} {
				s.enter(stage)
				s.frame, s.files, s.search, s.signIn = s.armed, files, true, true
				for _, height := range []int{12, 40} {
					lines := s.render(cols, height)
					if len(lines) >= height {
						t.Fatalf("%d lines in a %d line terminal", len(lines), height)
					}
					for _, line := range lines {
						if n := utf8.RuneCountInString(escapes.ReplaceAllString(line, "")); n >= cols {
							t.Fatalf("%d columns at %d: %q", n, cols, line)
						}
					}
					if logo := strings.Contains(strings.Join(lines, ""), "▀"); logo != (cols >= 80) {
						t.Fatal("logo shown at", cols, logo)
					}
				}
			}
		}
		if hint := s.panel()[len(s.panel())-1]; !strings.Contains(escapes.ReplaceAllString(clip("  "+hint, cols-1), ""), "finish") {
			t.Fatal("key hints cut off at", cols)
		}
	}
	drive(t, a, 40)
	if s, err := a.newSetupScreen(); s != nil || err != nil {
		t.Fatal("a tiny terminal should use plain prompts")
	}
}

func TestShellProfiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("profiles are POSIX only")
	}
	home := isolate(t)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("ZDOTDIR", "")
	bash := ".bashrc"
	if runtime.GOOS == "darwin" {
		bash = ".bash_profile"
	}
	for shell, want := range map[string]string{"/bin/zsh": ".zshrc", "/opt/homebrew/bin/fish": ".config/fish/config.fish", "/bin/bash": bash} {
		t.Setenv("SHELL", shell)
		if got := shellProfile(home); got != filepath.Join(home, want) {
			t.Error(shell, got)
		}
	}
	if !strings.Contains(shellBlock("config.fish"), "set -gx PATH") {
		t.Error("fish needs its own syntax")
	}
	t.Setenv("SHELL", "/bin/csh")
	if item, pending := shellEntry(home); item != nil || pending {
		t.Error("guessed a profile for an unknown shell")
	}
	t.Setenv("SHELL", "/bin/zsh")
	target, _ := nativePath()
	t.Setenv("PATH", filepath.Dir(target))
	if item, _ := shellEntry(home); item != nil {
		t.Error("PATH already works")
	}
	// Someone who deletes our line can still uninstall, or add it back.
	item := entry{Client: "shell", Kind: "path", Path: filepath.Join(home, ".zshrc"), Block: shellBlock(".zshrc")}
	if b, err := edit(&item, []byte("mine\n"), true, true); err != nil || string(b) != "mine\n" {
		t.Error("undo after manual removal", string(b), err)
	}
	if b, err := edit(&item, []byte("mine\n"), false, true); err != nil || string(b) != "mine\n"+shellBlock(".zshrc") {
		t.Error("adding the line again", string(b), err)
	}
}

func TestSplitKeys(t *testing.T) {
	got := splitKeys("\x1b[B\x1bOA \r\x1b")
	if want := []string{"\x1b[B", "\x1bOA", " ", "\r", "\x1b"}; !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestPlainSetupPrompts(t *testing.T) {
	home, _ := setupHome(t)
	a := testApp(t, nil)
	a.interactive = true
	target, _ := nativePath()
	a.in = strings.NewReader("\n") // Input ends before the approval.
	invoke(t, a, 0, "init", "--offline")
	a.in = strings.NewReader("\nn\n")
	invoke(t, a, 0, "init", "--offline")
	if exists(target) {
		t.Fatal("installed without approval")
	}
	a.in = strings.NewReader("clade\nclaude\n\n")
	_, stderr := invoke(t, a, 0, "init", "--offline")
	if !strings.Contains(stderr, "Unknown agent clade") || !exists(target) ||
		!strings.Contains(textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")), routingRule) ||
		textFile(t, filepath.Join(home, ".codex", "AGENTS.md")) != "Original" {
		t.Fatal("expected a second try, then Claude Code only", stderr)
	}
}
