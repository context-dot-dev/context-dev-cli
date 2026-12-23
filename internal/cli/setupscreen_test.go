package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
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
			open:  func() error { _, _ = io.WriteString(screen, "[opened]"); return nil },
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
		// Setup is done here, so other commands must be able to run.
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if release, err := lock(ctx, "setup"); err != nil {
			t.Error("the last page still holds the setup lock", err)
		} else {
			release()
		}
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
	// Space on the blocked Claude Code row must not select it.
	screen := drive(t, a, 100, press{"enter install", " "}, press{"enter install", "\r"}, press{"enter try a free search", "q"})
	_, stderr := invoke(t, a, 0, "init")
	if !strings.Contains(textFile(t, filepath.Join(home, ".codex", "AGENTS.md")), routingRule) || textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")) != "Other" {
		t.Fatal("one symlink should not block the other agent")
	}
	if !strings.Contains(escapes.ReplaceAllString(screen.all, ""), "needs a look first") || !strings.Contains(stderr, "export PATH=") {
		t.Fatal("expected an explanation and manual PATH help", stderr)
	}

	// Plain prompts skip the same agent, and all of them if none is ready.
	invoke(t, a, 0, "setup", "undo", "--yes")
	a.testDisplay = nil
	pi := filepath.Join(home, ".pi", "agent", "AGENTS.md") // Not detected at first.
	for _, answers := range []string{"\n\n", "claude,codex\ncodex\n\n", "codex,pi\ncodex\n\n"} {
		if strings.Contains(answers, "pi") {
			if err := errors.Join(os.MkdirAll(filepath.Dir(pi), 0700), os.Symlink(profile, pi)); err != nil {
				t.Fatal(err)
			}
		}
		a.in = strings.NewReader(answers)
		_, stderr = invoke(t, a, 0, "init", "--offline")
		if !strings.Contains(stderr, "Not ready  claude-code") || !strings.Contains(stderr, "Enter for codex,") ||
			!strings.Contains(textFile(t, filepath.Join(home, ".codex", "AGENTS.md")), routingRule) || textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")) != "Other" {
			t.Fatalf("%q: one symlink should not stop plain setup\n%s", answers, stderr)
		}
		if strings.Contains(answers, "pi") != strings.Contains(stderr, "Not ready  pi") {
			t.Fatal("typed agents need the same check", stderr)
		}
		invoke(t, a, 0, "uninstall", "--yes")
	}
	if err := os.RemoveAll(filepath.Join(home, ".pi")); err != nil {
		t.Fatal(err)
	}
	if err := os.RemoveAll(filepath.Join(home, ".codex")); err != nil {
		t.Fatal(err)
	}
	a.in = strings.NewReader("\n\n")
	_, stderr = invoke(t, a, 0, "init", "--offline")
	if target, _ := nativePath(); !exists(target) || !strings.Contains(stderr, "Enter for CLI only,") {
		t.Fatal("expected the CLI alone", stderr)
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
		if lines := s.render(cols, 40); !strings.Contains(escapes.ReplaceAllString(strings.Join(lines, ""), ""), "q finish") {
			t.Fatal("key hints cut off at", cols)
		}
	}
	// Opening the display would steal the first answer from plain prompts.
	screen := drive(t, a, 40)
	a.in = strings.NewReader("\n\n\n")
	invoke(t, a, 0, "init", "--offline")
	target, _ := nativePath()
	if screen.all != "" || !exists(target) {
		t.Fatalf("a tiny terminal should use plain prompts, got %q", screen.all)
	}
}

// Enter approves every listed file, so each one must be readable in any window.
func TestSetupScreenPreviewReachesEveryFile(t *testing.T) {
	home, _ := setupHome(t)
	codex := filepath.Join(home, strings.Repeat("long-folder-name-", 9), "codex")
	t.Setenv("CODEX_HOME", codex)
	for _, dir := range []string{codex, filepath.Join(home, ".cursor"), filepath.Join(home, ".cline")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	a := testApp(t, nil)
	for _, cols := range []int{52, 80, 120} {
		for _, height := range []int{17, 24, 60} {
			drive(t, a, cols)
			s, err := a.newSetupScreen()
			if err != nil || s == nil {
				t.Fatal(cols, height, err)
			}
			s.size = func() (int, int) { return cols, height }
			s.frame = s.armed
			s.files = true
			s.reveal(1)
			width, _ := layout(cols, height)
			for _, step := range []int{1, -1} {
				seen, rows := map[string]bool{}, map[int]bool{}
				for range 100 {
					rows[s.cursor] = true
					frame := s.render(cols, height)
					text := escapes.ReplaceAllString(strings.Join(frame, "\n"), "")
					if len(frame) >= height || !strings.Contains(text, "enter install") || !strings.Contains(text, "Set up the agents") {
						t.Fatalf("%dx%d lost its title or keys\n%s", cols, height, text)
					}
					if !strings.Contains(text, "❯") && step > 0 && s.top == 0 {
						t.Fatalf("%dx%d hides the selected row\n%s", cols, height, text)
					}
					for _, line := range strings.Split(text, "\n") {
						// Drop the logo column.
						if r := []rune(line); cols >= 80 && len(r) > logoWidth {
							line = string(r[logoWidth+3:])
						}
						seen[strings.TrimSpace(line)] = true
					}
					s.move(step)
				}
				if len(rows) != len(s.rows) {
					t.Fatalf("%dx%d reached %d of %d rows", cols, height, len(rows), len(s.rows))
				}
				for _, row := range s.rows {
					for _, file := range row.files {
						for _, part := range wrap(file, width-6) {
							if !seen[strings.TrimSpace(part)] {
								t.Errorf("%dx%d step %d never shows %q", cols, height, step, part)
							}
						}
					}
				}
				if !seen["CLI  "+s.binary] {
					t.Errorf("%dx%d never shows the CLI path", cols, height)
				}
			}
		}
	}
}

func TestSetupScreenStopsOnInterrupt(t *testing.T) {
	home, profile := setupHome(t)
	a := testApp(t, nil)
	release, err := lock(t.Context(), "setup")
	if err != nil {
		t.Fatal(err)
	}
	// Raw mode turns Ctrl-C into a key, here while another command holds the lock.
	drive(t, a, 100, press{"enter install", "\r"}, press{"Setting up", "\x03"})
	_, stderr := invoke(t, a, 130, "init")
	release()
	target, _ := nativePath()
	if exists(target) || textFile(t, profile) != "alias ll='ls -l'" || textFile(t, filepath.Join(home, ".codex", "AGENTS.md")) != "Original" ||
		!strings.Contains(stderr, "No changes applied") {
		t.Fatal("setup continued after Ctrl-C", stderr)
	}

	keys := make(chan string)
	s := &setupScreen{display: &display{keys: keys}}
	work, stop := s.watch(t.Context())
	keys <- "x"
	stop()
	stop()
	go func() { keys <- "q" }()
	if key := <-s.keys; key != "q" || work.Err() == nil {
		t.Fatal("the next page lost a key", key)
	}
}

func TestShellProfiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("profiles are POSIX only")
	}
	home := isolate(t)
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("ZDOTDIR", "")
	check := func(shell string, want ...string) {
		t.Helper()
		t.Setenv("SHELL", shell)
		for i := range want {
			want[i] = filepath.Join(home, want[i])
		}
		if got := shellProfiles(home); !slices.Equal(got, want) {
			t.Error(shell, got)
		}
	}
	check("/bin/zsh", ".zshrc")
	check("/opt/homebrew/bin/fish", ".config/fish/config.fish")
	// Login and other interactive shells read different files. A new
	// .bash_profile would hide an existing .profile.
	check("/bin/bash", ".bashrc", ".bash_profile")
	writeTestFile(t, filepath.Join(home, ".profile"), "")
	check("/bin/bash", ".bashrc", ".profile")
	writeTestFile(t, filepath.Join(home, ".bash_login"), "")
	check("/bin/bash", ".bashrc", ".bash_login")
	bashrc := filepath.Join(home, ".bashrc")
	writeTestFile(t, bashrc, shellBlock(".bashrc"))
	if items, pending := shellEntries(home); len(items) != 1 || pending {
		t.Error("only the login file still needs the line", items, pending)
	}
	// An edited line may no longer work, so don't call it done.
	for _, name := range []string{".bashrc", ".bash_login"} {
		writeTestFile(t, filepath.Join(home, name), strings.Replace(shellBlock(name), ".local", ".old", 1))
	}
	if items, pending := shellEntries(home); items != nil || pending {
		t.Error("trusted an edited PATH line", items, pending)
	}
	if err := os.Remove(bashrc); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(home, ".profile"), bashrc); err != nil {
		t.Fatal(err)
	}
	if items, _ := shellEntries(home); items != nil {
		t.Error("offered an edit that only works in some terminals", items)
	}
	if !strings.Contains(shellBlock("config.fish"), "set -gx PATH") {
		t.Error("fish needs its own syntax")
	}
	t.Setenv("SHELL", "/bin/csh")
	if items, pending := shellEntries(home); items != nil || pending {
		t.Error("guessed a profile for an unknown shell")
	}
	t.Setenv("SHELL", "/bin/zsh")
	target, _ := nativePath()
	t.Setenv("PATH", filepath.Dir(target))
	if items, _ := shellEntries(home); items != nil {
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

func TestBashFindsTheCommandInEveryShell(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs bash")
	}
	home, _ := setupHome(t)
	t.Setenv("SHELL", bash)
	a := testApp(t, nil)
	drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "q"})
	invoke(t, a, 0, "init")
	target, _ := nativePath()
	for _, flag := range []string{"-ic", "-lc"} {
		c := exec.Command(bash, flag, "command -v context-dev")
		c.Env = []string{"HOME=" + home, "PATH=/usr/bin:/bin"}
		if out, err := c.Output(); err != nil || strings.TrimSpace(string(out)) != target {
			t.Errorf("bash %s found %q %v", flag, out, err)
		}
	}
	a.testDisplay = nil
	invoke(t, a, 0, "uninstall", "--yes")
	if exists(filepath.Join(home, ".bashrc")) || exists(filepath.Join(home, ".bash_profile")) {
		t.Error("uninstall left profiles that setup created")
	}
}

func TestUninstallSurvivesAChangedProfile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("setup does not edit profiles")
	}
	for name, change := range map[string]func(t *testing.T, profile string){
		"linked": func(t *testing.T, profile string) {
			if err := errors.Join(os.Rename(profile, profile+".real"), os.Symlink(profile+".real", profile)); err != nil {
				t.Fatal(err)
			}
		},
		"edited": func(t *testing.T, profile string) {
			writeTestFile(t, profile, strings.Replace(textFile(t, profile), "$HOME", "/home/me", 1))
		},
	} {
		t.Run(name, func(t *testing.T) {
			home, profile := setupHome(t)
			a := testApp(t, nil)
			drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "q"})
			invoke(t, a, 0, "init")
			a.testDisplay = nil
			change(t, profile)
			before := textFile(t, profile)
			if out, _ := invoke(t, a, 0, "uninstall", "--dry-run"); !strings.Contains(out, "Left "+profile+" alone") {
				t.Fatal("the plan should mention the manual step", out)
			}
			out, _ := invoke(t, a, 0, "uninstall", "--yes", "--json")
			target, _ := nativePath()
			if exists(target) || textFile(t, filepath.Join(home, ".codex", "AGENTS.md")) != "Original" || textFile(t, profile) != before {
				t.Fatal("expected everything but the profile to be removed")
			}
			if !strings.Contains(out, "manual_cleanup") || !strings.Contains(out, ".zshrc") {
				t.Fatal("JSON output should list the manual step", out)
			}
			if state, err := readState(); err != nil || len(state) != 0 {
				t.Fatal(state, err)
			}
		})
	}
}

func TestPlainPromptsCanSkipPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("setup does not edit profiles")
	}
	_, profile := setupHome(t)
	a := testApp(t, nil)
	a.interactive = true
	target, _ := nativePath()
	a.in = strings.NewReader("-\nn\n\n") // CLI only, no PATH, apply.
	out, _ := invoke(t, a, 0, "init", "--offline")
	if !exists(target) || textFile(t, profile) != "alias ll='ls -l'" || !strings.Contains(out, "export PATH") || strings.Contains(out, "agent session") {
		t.Fatal("expected only the CLI and manual PATH help", out)
	}
}

func TestSetupSkipsAReadOnlyAgent(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions")
	}
	home, _ := setupHome(t)
	claude := filepath.Join(home, ".claude")
	t.Cleanup(func() { _ = os.Chmod(claude, 0700) })
	if err := os.Chmod(claude, 0500); err != nil {
		t.Fatal(err)
	}
	a := testApp(t, nil)
	for _, plain := range []bool{true, false} {
		a.interactive, a.in = true, strings.NewReader("\n\n\n")
		if !plain {
			drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "q"})
		}
		invoke(t, a, 0, "init", "--offline="+fmt.Sprint(plain))
		a.testDisplay = nil
		target, _ := nativePath()
		if !exists(target) || !strings.Contains(textFile(t, filepath.Join(home, ".codex", "AGENTS.md")), routingRule) || textFile(t, filepath.Join(claude, "CLAUDE.md")) != "Other" {
			t.Fatal("a read-only agent folder should not stop the others, plain:", plain)
		}
		invoke(t, a, 0, "uninstall", "--yes")
	}
}

// An optional PATH edit must never fail after the agents are set up.
func TestSetupSkipsAReadOnlyProfile(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs POSIX permissions")
	}
	for _, name := range []string{"folder", "file", "missing"} {
		for _, plain := range []bool{true, false} {
			t.Run(fmt.Sprintf("%s plain=%t", name, plain), func(t *testing.T) {
				home, _ := setupHome(t)
				zsh := t.TempDir()
				t.Setenv("ZDOTDIR", zsh)
				profile, locked := filepath.Join(zsh, ".zshrc"), zsh
				if name != "missing" {
					writeTestFile(t, profile, "mine\n")
				} else {
					t.Setenv("ZDOTDIR", filepath.Join(zsh, "not", "there"))
				}
				if name == "file" {
					locked = profile
				}
				lockAgain := func() {
					if err := os.Chmod(locked, 0500); err != nil {
						t.Fatal(err)
					}
				}
				unlock := func() { _ = os.Chmod(locked, 0700) }
				t.Cleanup(unlock)
				lockAgain()
				a := testApp(t, nil)
				install := func() string {
					a.interactive, a.in = true, strings.NewReader("\n\n\n")
					if !plain {
						drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "q"})
					}
					out, stderr := invoke(t, a, 0, "init")
					a.testDisplay = nil
					return out + stderr
				}
				target, _ := nativePath()
				if text := install(); !exists(target) || !strings.Contains(textFile(t, filepath.Join(home, ".codex", "AGENTS.md")), routingRule) ||
					strings.Contains(text, "PATH in") || !strings.Contains(text, "export PATH=") {
					t.Fatal("expected agents to work and manual PATH help", text)
				}
				if name == "missing" {
					return
				}
				// The profile can also become read-only after setup.
				unlock()
				install()
				if !strings.Contains(textFile(t, profile), shellMarker) {
					t.Fatal("a writable profile should get the line")
				}
				lockAgain()
				if out, _ := invoke(t, a, 0, "uninstall", "--yes"); exists(target) || !strings.Contains(out, "Left "+profile+" alone") {
					t.Fatal(out)
				}
			})
		}
	}
}

func TestUninstallNeverReadsAPipe(t *testing.T) {
	mkfifo, err := exec.LookPath("mkfifo")
	if err != nil || runtime.GOOS == "windows" {
		t.Skip("needs mkfifo")
	}
	_, profile := setupHome(t)
	a := testApp(t, nil)
	drive(t, a, 100, press{"enter install", "\r"}, press{"enter try a free search", "q"})
	invoke(t, a, 0, "init")
	a.testDisplay = nil
	pipe := profile + ".pipe"
	if err := errors.Join(exec.Command(mkfifo, pipe).Run(), os.Remove(profile), os.Symlink(pipe, profile)); err != nil {
		t.Fatal(err)
	}
	done := make(chan string, 1)
	go func() {
		out, _ := invoke(t, a, 0, "uninstall", "--yes")
		done <- out
	}()
	select {
	case out := <-done:
		if target, _ := nativePath(); exists(target) || !strings.Contains(out, "Left "+profile+" alone") {
			t.Fatal(out)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("uninstall is waiting on a pipe")
	}
}

func TestSplitKeys(t *testing.T) {
	got := splitKeys("\x1b[B\x1bOA \r\x1b")
	if want := []string{"\x1b[B", "\x1bOA", " ", "\r", "\x1b"}; !slices.Equal(got, want) {
		t.Fatalf("%q", got)
	}
}

func TestPlainSetupPrompts(t *testing.T) {
	home, profile := setupHome(t)
	a := testApp(t, nil)
	a.interactive = true
	target, _ := nativePath()
	path := "\n" // Answers the PATH question.
	if runtime.GOOS == "windows" {
		path = ""
	}
	for _, input := range []string{"", "\n", "\n" + path, "\n" + path + "n\n", "-\n" + path + "n\n"} {
		a.in = strings.NewReader(input)
		if out, _ := invoke(t, a, 0, "init", "--offline"); !strings.Contains(out, "Cancelled.") {
			t.Fatalf("%q: %s", input, out)
		}
	}
	if exists(target) || textFile(t, profile) != "alias ll='ls -l'" {
		t.Fatal("installed without approval")
	}
	a.in = strings.NewReader("clade\nclaude\n" + path + "\n")
	out, stderr := invoke(t, a, 0, "init", "--offline")
	if runtime.GOOS != "windows" {
		if !strings.Contains(stderr, "Add context-dev to PATH in ~/.zshrc? [Y/n]") || !strings.Contains(stderr, "Install shell path  "+profile) ||
			!strings.Contains(textFile(t, profile), shellBlock(profile)) || !strings.Contains(out, "Open a new terminal") || strings.Contains(out, "export PATH") {
			t.Fatal("plain prompts should set up PATH too", out, stderr)
		}
	}
	if !strings.Contains(stderr, "Unknown agent clade") || !exists(target) ||
		!strings.Contains(textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")), routingRule) ||
		textFile(t, filepath.Join(home, ".codex", "AGENTS.md")) != "Original" {
		t.Fatal("expected a second try, then Claude Code only", stderr)
	}
}
