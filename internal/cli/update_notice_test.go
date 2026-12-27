package cli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cobra"
)

func noticeCmd() *cobra.Command { return command("version", "", 0, 0, nil) }
func noticeApp(t *testing.T, version, latest string, calls *int) *application {
	t.Helper()
	isolate(t)
	a := testApp(t, nil)
	a.version = version
	a.interactive, a.terminal = true, true
	a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) {
		*calls++
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"tag_name":"` + latest + `"}`)), Header: make(http.Header)}, nil
	})
	return a
}
func TestUpdateNoticeVersionOrdering(t *testing.T) {
	cases := []struct {
		current, latest string
		want            bool
	}{{"2.0.0", "v2.0.0", false}, {"2.1.0", "v2.0.0", false}, {"bogus", "v2.1.0", false}, {"2.0.0-beta.1", "v2.1.0", false}, {"2.9.0", "v2.10.0", true}, {"2.0.0", "v2.1.0-rc.1", false}}
	for _, tc := range cases {
		t.Run(tc.current+"/"+tc.latest, func(t *testing.T) {
			calls := 0
			a := noticeApp(t, tc.current, tc.latest, &calls)
			var err bytes.Buffer
			a.stderr = &err
			a.checkForUpdate(context.Background(), noticeCmd())
			if got := strings.Contains(err.String(), "Update available"); got != tc.want {
				t.Fatalf("notice=%v output=%q", got, err.String())
			}
		})
	}
}
func TestUpdateNoticeCacheAndFailure(t *testing.T) {
	calls := 0
	a := noticeApp(t, "2.0.0", "v2.1.0", &calls)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	a.now = func() time.Time { return now }
	a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, context.DeadlineExceeded })
	a.checkForUpdate(context.Background(), noticeCmd())
	a.checkForUpdate(context.Background(), noticeCmd())
	if calls != 1 {
		t.Fatalf("failed lookup retried: %d", calls)
	}
	now = now.Add(24*time.Hour - time.Nanosecond)
	a.checkForUpdate(context.Background(), noticeCmd())
	if calls != 1 {
		t.Fatal("checked before 24h")
	}
	now = now.Add(time.Nanosecond)
	a.checkForUpdate(context.Background(), noticeCmd())
	if calls != 2 {
		t.Fatal("did not check at 24h")
	}
}
func TestUpdateNoticeSkipsModes(t *testing.T) {
	for _, name := range []string{"json", "agent", "dry-run", "optout", "ci", "update", "uninstall"} {
		t.Run(name, func(t *testing.T) {
			calls := 0
			a := noticeApp(t, "2.0.0", "v2.1.0", &calls)
			cmd := noticeCmd()
			switch name {
			case "json":
				a.opts.json = true
			case "agent":
				a.opts.agent = true
			case "dry-run":
				a.opts.dryRun = true
			case "optout":
				t.Setenv("CONTEXT_DEV_NO_UPDATE_NOTIFIER", "1")
			case "ci":
				t.Setenv("CI", "1")
			case "update":
				cmd = command("update", "", 0, 0, nil)
			case "uninstall":
				cmd = command("uninstall", "", 0, 0, nil)
			}
			a.checkForUpdate(context.Background(), cmd)
			if calls != 0 {
				t.Fatalf("%s checked", name)
			}
		})
	}
}

func TestUpdateNoticeSkipsSchemaExecute(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	a.version = "2.0.0"
	a.interactive, a.terminal = true, true
	calls := 0
	a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, nil })
	invoke(t, a, 0, "schema")
	if calls != 0 {
		t.Fatal("schema checked for updates")
	}
}

func TestUpdateNoticeSkipsCompletionChildrenExecute(t *testing.T) {
	for _, shell := range []string{"bash", "zsh"} {
		t.Run(shell, func(t *testing.T) {
			isolate(t)
			a := testApp(t, nil)
			a.version = "2.0.0"
			a.interactive, a.terminal = true, true
			calls := 0
			a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, nil })
			invoke(t, a, 0, "completion", shell)
			if calls != 0 {
				t.Fatalf("completion %s checked", shell)
			}
		})
	}
}

func TestManagedExecutable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "context-dev")
	marker := filepath.Join(dir, "binary.sha256")
	writeTestFile(t, target, "managed")
	writeTestFile(t, marker, digest([]byte("managed")))
	if !managedExecutable(target, target, marker) {
		t.Fatal("regular managed target rejected")
	}
	copy := filepath.Join(dir, "copy")
	writeTestFile(t, copy, "managed")
	if managedExecutable(copy, target, marker) {
		t.Fatal("identical external copy accepted")
	}
	if managedExecutable(target, target, filepath.Join(dir, "missing")) {
		t.Fatal("missing marker accepted")
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err == nil && managedExecutable(link, link, marker) {
		t.Fatal("symlinked managed target accepted")
	}
}

func TestUpdateNoticeSkipsNoInputAndBackground(t *testing.T) {
	isolate(t)
	for _, args := range [][]string{{"--version", "--no-input"}, {"search", "--help", "--no-input"}} {
		t.Run(strings.Join(args, "/"), func(t *testing.T) {
			isolate(t)
			a := testApp(t, nil)
			a.version = "2.0.0"
			a.interactive, a.terminal = true, true
			calls := 0
			a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, nil })
			invoke(t, a, 0, args...)
			if calls != 0 {
				t.Fatal("checked")
			}
		})
	}
	a := testApp(t, nil)
	a.version = "2.0.0"
	a.interactive, a.terminal = true, true
	a.foreground = func() bool { return false }
	calls := 0
	a.http.Transport = updateTransport(func(*http.Request) (*http.Response, error) { calls++; return nil, nil })
	a.checkForUpdate(context.Background(), noticeCmd())
	if runtime.GOOS != "windows" && calls != 0 {
		t.Fatal("background checked")
	}
}

func TestOfferUpgradePassive(t *testing.T) {
	a := testApp(t, nil)
	a.foreground = func() bool { return false }
	in := strings.NewReader("y\n")
	a.in = in
	var out bytes.Buffer
	a.stderr = &out
	a.offerUpgrade(context.Background(), "v2.0.0", release{Tag: "v2.1.0"}, nil)
	if in.Len() != 2 || !strings.Contains(out.String(), "Run context-dev update") || strings.Contains(out.String(), "[Y/n]") {
		t.Fatal(out.String())
	}
}
