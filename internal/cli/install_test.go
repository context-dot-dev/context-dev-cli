package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

type updateTransport func(*http.Request) (*http.Response, error)

func (f updateTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestUpdateOnlyInstallsVerifiedBytes(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	t.Setenv("CONTEXT_DEV_API_KEY", "never-send-to-github")
	executable, _ := nativePath()
	marker, _ := statePath("binary.sha256")
	name := "context-dev-" + runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	const tag = "v2.1.0"
	url := "https://github.com/" + repo + "/releases/download/" + tag + "/" + name
	content := "new executable bytes"
	asset := object{"name": name, "browser_download_url": url, "digest": "sha256:" + digest([]byte(content))}
	downloads := 0
	a.http.Transport = updateTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "" || r.Header.Get("X-API-Key") != "" {
			t.Fatal("credential escaped to GitHub")
		}
		var body string
		switch r.URL.String() {
		case latestRelease:
			b, _ := json.Marshal(object{"tag_name": tag, "assets": []object{asset}})
			body = string(b)
		case url:
			downloads++
			body = content
		default:
			t.Fatalf("unexpected download from %q", r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})
	invoke(t, a, 0, "update", "--check")
	if downloads != 0 || exists(executable) {
		t.Fatal("checking for updates had side effects")
	}
	invoke(t, a, 0, "init", "--install-only", "--yes")
	before := textFile(t, marker)
	asset["browser_download_url"] = "https://example.com/other"
	invoke(t, a, 1, "update", "--yes")
	if downloads != 0 {
		t.Fatal("accepted an unrelated asset")
	}
	asset["browser_download_url"] = url
	content = "corrupted"
	_, stderr := invoke(t, a, 1, "update", "--yes")
	actual, err := fileHash(executable)
	if err != nil || actual != before || textFile(t, marker) != before || !strings.Contains(stderr, "digest mismatch") {
		t.Fatal("corrupt update affected the managed binary", stderr, err)
	}
	content = "new executable bytes"
	invoke(t, a, 0, "update", "--yes")
	if downloads != 2 || textFile(t, executable) != content || textFile(t, marker) != digest([]byte(content)) {
		t.Fatal("verified update did not install")
	}
	writeTestFile(t, executable, "external replacement")
	invoke(t, a, 1, "update", "--yes")
	invoke(t, a, 1, "uninstall", "--yes")
	if textFile(t, executable) != "external replacement" {
		t.Fatal("replaced a user-managed file")
	}
}

func TestLegacyLinkMigration(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX-only legacy layout")
	}
	home := isolate(t)
	target, _ := nativePath()
	link := filepath.Join(home, ".local", "share", "okibi", "clis", "context-dev", "versions", "3", "context-dev")
	writeTestFile(t, link, "old binary")
	if err := os.MkdirAll(filepath.Dir(target), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(link, target); err != nil {
		t.Fatal(err)
	}
	if _, err := planInstall(true); err == nil {
		t.Fatal("trusted an unmarked path")
	}
	writeTestFile(t, filepath.Join(filepath.Dir(link), ".okibi-update"), "managed")
	if _, err := planInstall(false); err == nil {
		t.Fatal("implicit replacement")
	}
	plan, err := planInstall(true)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.install([]byte("new binary")); err != nil {
		t.Fatal(err)
	}
	if textFile(t, link) != "old binary" || textFile(t, target) != "new binary" || !legacySearch() {
		t.Fatal("target modified or web search enabled without approval")
	}
	if err := plan.install([]byte("stale plan")); err == nil {
		t.Fatal("replaced a changed file")
	}
	invoke(t, testApp(t, nil), 0, "init", "--skip-install", "--client", "codex", "--migrate", "--yes", "--offline")
	if legacySearch() {
		t.Fatal("approved migration ignored")
	}
}

func TestLocalSetupWizard(t *testing.T) {
	home := isolate(t)
	writeTestFile(t, filepath.Join(home, ".codex", "AGENTS.md"), "Original")
	writeTestFile(t, filepath.Join(home, ".claude", "CLAUDE.md"), "Other")
	a := testApp(t, nil)
	a.interactive = true
	a.in = strings.NewReader("q\n")
	invoke(t, a, 0, "init")
	target, _ := nativePath()
	if exists(target) {
		t.Fatal("installed after cancel")
	}
	a.in = strings.NewReader("codex\ny\n")
	invoke(t, a, 0, "init")
	if !exists(target) || textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")) != "Other" {
		t.Fatal("selected agent ignored")
	}
	invoke(t, a, 0, "setup", "undo", "--yes")
	if textFile(t, filepath.Join(home, ".codex", "AGENTS.md")) != "Original" {
		t.Fatal("lost original bytes")
	}
}

func TestRateLimitOnlyAffectsLiveChecks(t *testing.T) {
	home := isolate(t)
	target, _ := nativePath()
	marker, _ := statePath("binary.sha256")
	writeTestFile(t, target, "previous version")
	writeTestFile(t, marker, digest([]byte("previous version")))
	rule := filepath.Join(home, ".codex", "AGENTS.md")
	writeTestFile(t, rule, "Personal instructions\n")
	t.Setenv("PATH", filepath.Dir(target))
	var requests atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.Header().Set("Retry-After", "29755")
		w.WriteHeader(http.StatusTooManyRequests)
		io.WriteString(w, `{"message":"Keyless limit reached."}`)
	})
	a.interactive = true
	a.in = strings.NewReader("\ny\nn\n")
	out, stderr := invoke(t, a, 0, "init")
	if !strings.Contains(out, "Context.dev is installed.") || strings.Contains(out+stderr, "Verify with anonymous search") {
		t.Fatal(out, stderr)
	}
	if strings.Count(out+stderr, "Update managed binary") != 1 {
		t.Fatal("expected to see the plan once before confirmation", out, stderr)
	}
	if !onPath() || !strings.Contains(textFile(t, rule), routingRule) {
		t.Fatal("expected a managed binary update and agent configuration")
	}
	out, stderr = invoke(t, a, 0, "init", "--client", "codex", "--yes", "--agent")
	report := decode(t, out)
	if report["applied"] != true || report["verified"] != nil || stderr != "" || requests.Load() != 0 {
		t.Fatal("init should finish locally without claiming a live check", out, stderr, requests.Load())
	}

	_, stderr = invoke(t, a, 4, "doctor", "--live", "--agent")
	if f := obj(decode(t, stderr)["error"]); f["code"] != "RATE_LIMITED" || f["retry_after"] != "29755" || f["next_command"] != nil {
		t.Fatal(stderr)
	}
	invoke(t, a, 4, "setup", "defaults", "--client", "codex", "--strict", "--confirm-strict")
	if exists(filepath.Join(home, ".codex", "config.toml")) {
		t.Fatal("restricted native tools despite failed verification")
	}
}

func TestDoctorLiveChecksAnonymousSearchAndScrape(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "never-send")
	var searched, scraped atomic.Bool
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" || !strings.HasPrefix(r.Header.Get("User-Agent"), "ContextDev/CLI-Check ") {
			t.Error("probe must be anonymous and distinguishable from real use")
		}
		var payload object
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			t.Error(err)
		}
		switch r.URL.Path {
		case "/v1/search":
			searched.Store(true)
			if payload["query"] != "Context.dev web search" {
				t.Error("unexpected probe query")
			}
			io.WriteString(w, `{"results":[]}`)
		case "/v1/web/scrape":
			scraped.Store(true)
			if payload["url"] != "https://docs.context.dev/introduction" {
				t.Error("unexpected probe URL")
			}
			io.WriteString(w, `{"markdown":{"success":true,"data":"Hello"}}`)
		default:
			t.Error("unexpected probe request", r.URL.Path)
		}
	})
	invoke(t, a, 0, "doctor")
	if searched.Load() || scraped.Load() {
		t.Fatal("doctor ran a live check without --live")
	}
	out, _ := invoke(t, a, 0, "doctor", "--live", "--agent")
	if decode(t, out)["live"] != "passed" || !searched.Load() || !scraped.Load() {
		t.Fatal(out)
	}
}

func TestSetupOffersOptionalLoginOnlyWhenInteractive(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	a.interactive = true
	a.openBrowser = func(string) error { t.Fatal("unexpected browser"); return nil }
	a.clientID = ""
	args := []string{"init", "--skip-install", "--client", "codex"}
	invoke(t, a, 3, append(args, "--browser", "--yes")...)
	invoke(t, a, 2, append(args, "--browser", "--offline")...)
	if exists(filepath.Join(home, ".codex", "AGENTS.md")) {
		t.Fatal("invalid login applied settings")
	}
	a.clientID = "test"
	a.in = strings.NewReader("y\nn\n")
	_, stderr := invoke(t, a, 0, args...)
	if !strings.Contains(stderr, "Sign in now") || !exists(filepath.Join(home, ".codex", "AGENTS.md")) {
		t.Fatal(stderr)
	}
	for _, flag := range []string{"--yes", "--anonymous", "--offline"} {
		a.in = strings.NewReader("y\ny\n")
		_, stderr := invoke(t, a, 0, append(args, flag)...)
		if strings.Contains(stderr, "Sign in now") {
			t.Error("offered sign-in with", flag)
		}
	}
}

func TestOptionalSignInDoesNotFailCompletedSetup(t *testing.T) {
	isolate(t)
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/.well-known/oauth-authorization-server" {
			t.Error("unexpected request", r.URL.Path)
		}
		w.WriteHeader(http.StatusServiceUnavailable)
	})
	a.auth = &fakeVault{}
	a.interactive = true
	a.in = strings.NewReader("y\ny\n")
	out, stderr := invoke(t, a, 0, "init", "--client", "codex", "--profile", "work")
	if !strings.Contains(out, "Applied 2 integration changes") || !strings.Contains(stderr, "context-dev login --profile work") {
		t.Fatal(out, stderr)
	}
	// A required sign-in can fail, but the user should still see what was installed.
	out, _ = invoke(t, a, 1, "init", "--client", "codex", "--browser", "--yes")
	if !strings.Contains(out, "Context.dev is installed.") {
		t.Fatal("missing installation result before browser sign-in", out)
	}
}

func TestUpdateManagedInstructionsAndSettings(t *testing.T) {
	m := entry{Kind: "rule", Block: "<!-- context-dev:start -->\nprevious text\n<!-- context-dev:end -->\n"}
	updated, err := edit(&m, []byte("unrelated\n"+m.Block), false, true)
	if err != nil || !strings.Contains(string(updated), routingRule) {
		t.Fatal(err)
	}
	old, err := edit(&m, updated, true, true)
	if err != nil || string(old) != "unrelated\n" {
		t.Fatal(err)
	}
	for _, client := range []string{"claude-code", "cursor", "copilot", "gemini", "windsurf", "opencode", "cline"} {
		info := entry{Kind: "mcp", Client: client}
		next, err := editJSON(&info, []byte(`{"unrelated":true}`), false, false)
		if err != nil || !json.Valid(next) {
			t.Fatalf("invalid JSON for %s %v", client, err)
		}
		restored, err := editJSON(&info, next, true, true)
		if err != nil || !json.Valid(restored) || decode(t, string(restored))["unrelated"] != true {
			t.Fatal(client, err)
		}
	}
}
