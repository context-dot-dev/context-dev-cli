package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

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
	invoke(t, a, 0, "init", "--offline")
	target, _ := nativePath()
	if exists(target) {
		t.Fatal("installed after cancel")
	}
	a.in = strings.NewReader("codex\ny\n")
	invoke(t, a, 0, "init", "--offline")
	if !exists(target) || textFile(t, filepath.Join(home, ".claude", "CLAUDE.md")) != "Other" {
		t.Fatal("selected agent ignored")
	}
	invoke(t, a, 0, "setup", "undo", "--yes")
	if textFile(t, filepath.Join(home, ".codex", "AGENTS.md")) != "Original" {
		t.Fatal("lost original bytes")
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
	for _, client := range []string{"claude-code", "cursor", "copilot", "gemini", "windsurf", "opencode"} {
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
