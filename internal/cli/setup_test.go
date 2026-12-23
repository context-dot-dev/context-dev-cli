package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/context-dot-dev/context-dev-cli/v2/skills"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pelletier/go-toml/v2"
	"github.com/tailscale/hujson"
)

func writeTestFile(t *testing.T, p, s string) {
	t.Helper()
	if err := atomicWrite(p, []byte(s), 0600); err != nil {
		t.Fatal(err)
	}
}
func textFile(t *testing.T, p string) string {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return string(b)
}
func TestInstallIdempotentAndUndo(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	all := "codex,claude-code,opencode,pi,gemini,hermes,copilot,windsurf,cursor,openclaw,goose,cline"
	rule := filepath.Join(home, ".codex", "AGENTS.md")
	writeTestFile(t, rule, "# Personal\n")
	invoke(t, a, 0, "setup", "--client", all, "--dry-run")
	if exists(filepath.Join(home, ".claude")) {
		t.Fatal("dry run wrote files")
	}
	invoke(t, a, 2, "setup", "--client", all, "--no-input")
	invoke(t, a, 0, "setup", "--client", all, "--yes")
	before := textFile(t, rule)
	out, _ := invoke(t, a, 0, "setup", "--client", all, "--agent", "-y")
	if decode(t, out)["changed"] != float64(0) || textFile(t, rule) != before {
		t.Fatal("setup was not idempotent")
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "do-not-write")
	invoke(t, a, 0, "setup", "mcp", "--client", all, "--yes")
	invoke(t, a, 0, "setup", "mcp", "--client", all, "--yes")
	state, e := readState()
	if e != nil {
		t.Fatal(e)
	}
	if len(state) != 26 { // Codex and Goose share one skill.
		t.Fatalf("got %d managed entries", len(state))
	}
	for _, entry := range state {
		if strings.Contains(textFile(t, entry.Path), "do-not-write") {
			t.Fatal("credential in settings")
		}
	}
	writeTestFile(t, rule, before+"Keep this note.\n")
	invoke(t, a, 0, "setup", "undo", "--client", "codex", "-y")
	if textFile(t, rule) != "# Personal\nKeep this note.\n" {
		t.Fatal("lost existing or added instructions")
	}
	if !exists(filepath.Join(home, ".claude", "CLAUDE.md")) {
		t.Fatal("removed another agent's config")
	}
	invoke(t, a, 0, "setup", "undo", "-y")
	for _, entry := range state {
		if entry.Path != rule && exists(entry.Path) {
			t.Errorf("left behind %s: %s", entry.Path, textFile(t, entry.Path))
		}
	}
}

func TestInstalledPublicWebFallback(t *testing.T) {
	home := isolate(t)
	invoke(t, testApp(t, nil), 0, "setup", "--client", "codex,gemini", "--yes")
	for _, path := range []string{".codex/AGENTS.md", ".gemini/GEMINI.md", ".agents/skills/context-web/SKILL.md"} {
		guide := textFile(t, filepath.Join(home, path))
		for _, phrase := range []string{
			"RATE_LIMITED", "NETWORK_ERROR", "TIMEOUT", "HTTP 5xx",
			"permitted built-in search or fetch without asking",
			"`error.next_command` is exactly `context-dev login`", "at most once per conversation",
			"Signed-in requests can use credits", "CREDITS_EXHAUSTED", "Billing", "CREDIT_LIMIT",
			"credit or budget errors", "permission denials", "Do not retry or switch tools",
		} {
			if !strings.Contains(guide, phrase) {
				t.Errorf("%s missing %q", path, phrase)
			}
		}
	}
}

func TestAntigravitySkill(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	t.Setenv("GEMINI_CLI_HOME", t.TempDir())
	path := filepath.Join(home, ".gemini/config/skills/context-web/SKILL.md")
	invoke(t, a, 2, "setup", "mcp", "--client", "agy", "--yes")
	invoke(t, a, 2, "setup", "defaults", "--client", "agy", "--strict", "--confirm-strict")
	invoke(t, a, 0, "setup", "--client", "agy", "--dry-run")
	if exists(path) {
		t.Fatal("preview wrote the skill")
	}
	invoke(t, a, 0, "setup", "--client", "agy", "--yes")
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || textFile(t, path) != string(skills.Web) {
		t.Fatal("expected a standalone copy of the embedded skill", err)
	}
	out, _ := invoke(t, a, 0, "setup", "status", "--client", "agy")
	if strings.TrimSpace(out) != "agy  skill  installed  "+path {
		t.Fatal(out)
	}
	// Simulate a skill installed by an older CLI.
	state, err := readState()
	if err != nil {
		t.Fatal(err)
	}
	for key, item := range state {
		writeTestFile(t, item.Path, "previous version")
		item.Hash = digest([]byte("previous version"))
		state[key] = item
	}
	if err := applyChanges(nil, state); err != nil {
		t.Fatal(err)
	}
	invoke(t, a, 0, "setup", "refresh", "--client", "agy", "--yes")
	if textFile(t, path) != string(skills.Web) {
		t.Fatal("refresh did not update the standalone skill")
	}

	writeTestFile(t, path, "local edits")
	for _, cmd := range [][]string{{"setup"}, {"setup", "refresh"}, {"setup", "undo"}} {
		_, msg := invoke(t, a, 1, append(cmd, "--client", "agy", "--yes")...)
		if !strings.Contains(msg, "skill was edited") || !strings.Contains(msg, "backup location outside the skill directory") ||
			!strings.Contains(msg, "retry removal") || !strings.Contains(msg, "setup skills --client agy") ||
			strings.Contains(msg, "another scope") {
			t.Fatalf("%s: %s", cmd, msg)
		}
		if textFile(t, path) != "local edits" {
			t.Fatalf("%s changed the edited skill", cmd)
		}
	}
	backup := filepath.Join(home, "SKILL.md.bak")
	if err := os.Rename(path, backup); err != nil {
		t.Fatal(err)
	}
	invoke(t, a, 0, "setup", "skills", "--client", "agy", "--yes")
	if textFile(t, path) != string(skills.Web) || textFile(t, backup) != "local edits" {
		t.Fatal("expected setup to reinstall the skill and preserve the backup")
	}

	invoke(t, a, 0, "setup", "undo", "--client", "agy", "--yes")
	if exists(path) {
		t.Fatal("undo left the standalone skill behind")
	}
	writeTestFile(t, path, string(skills.Web))
	_, msg := invoke(t, a, 1, "setup", "--client", "agy", "--yes")
	if !strings.Contains(msg, "backup location outside the skill directory, then retry setup") || strings.Contains(msg, "another scope") {
		t.Fatal(msg)
	}
	invoke(t, a, 0, "setup", "undo", "--client", "agy", "--yes")
	if textFile(t, path) != string(skills.Web) {
		t.Fatal("changed an unmanaged skill")
	}
}

func TestAntigravityDiscovery(t *testing.T) {
	home := isolate(t)
	t.Setenv("PATH", t.TempDir())
	a := testApp(t, nil)
	a.interactive = true
	gemini := filepath.Join(home, ".gemini")
	if err := os.MkdirAll(filepath.Join(gemini, "antigravity-cli"), 0700); err != nil {
		t.Fatal(err)
	}
	a.in = strings.NewReader("q\n")
	_, prompt := invoke(t, a, 0, "init")
	if !strings.Contains(prompt, "Detected  agy\n") {
		t.Fatal(prompt)
	}
	out, _ := invoke(t, a, 0, "setup", "--all", "--dry-run")
	if !strings.Contains(out, "Install agy skill") || strings.Contains(out, "Install gemini") {
		t.Fatal(out)
	}
	out, _ = invoke(t, a, 0, "setup", "--client", "gemini", "--dry-run")
	if !strings.Contains(out, "Install gemini rule") {
		t.Fatal(out)
	}
	writeTestFile(t, filepath.Join(gemini, "settings.json"), "{}")
	out, _ = invoke(t, a, 0, "setup", "--all", "--dry-run")
	if !strings.Contains(out, "Install gemini rule") || !strings.Contains(out, "Install agy skill") {
		t.Fatal(out)
	}
	custom := t.TempDir()
	t.Setenv("GEMINI_CLI_HOME", custom)
	if err := os.Mkdir(filepath.Join(custom, ".gemini"), 0700); err != nil {
		t.Fatal(err)
	}
	out, _ = invoke(t, a, 0, "setup", "--all", "--dry-run")
	if !strings.Contains(out, filepath.Join(custom, ".gemini", "GEMINI.md")) {
		t.Fatal(out)
	}
}

func TestAntigravityBinaryDiscovery(t *testing.T) {
	home := isolate(t)
	bin := t.TempDir()
	t.Setenv("PATH", bin)
	a := testApp(t, nil)
	for _, name := range []string{"agy", "gemini"} {
		exe := filepath.Join(bin, name)
		if runtime.GOOS == "windows" {
			exe += ".exe"
		}
		if err := os.WriteFile(exe, nil, 0700); err != nil {
			t.Fatal(err)
		}
		invoke(t, a, 0, "setup", "--all", "--yes")
		if !exists(filepath.Join(home, ".gemini/config/skills/context-web/SKILL.md")) ||
			exists(filepath.Join(home, ".gemini/GEMINI.md")) != (name == "gemini") {
			t.Fatalf("unexpected setup after adding %s to PATH", name)
		}
		out, _ := invoke(t, a, 0, "setup", "--all", "--dry-run")
		if strings.Contains(out, "Install") {
			t.Fatal("setup discovered another client from its own files", out)
		}
	}
}

func TestAntigravityPersonalOnly(t *testing.T) {
	home := isolate(t)
	t.Setenv("PATH", t.TempDir())
	project := t.TempDir()
	t.Chdir(project)
	a := testApp(t, nil)
	for _, clients := range []string{"agy", "codex,agy"} {
		_, msg := invoke(t, a, 2, "setup", "--scope", "project", "--client", clients, "--yes")
		if !strings.Contains(msg, "context-dev setup --client agy") {
			t.Fatal(msg)
		}
	}
	if files, err := os.ReadDir(project); err != nil || len(files) != 0 {
		t.Fatal("rejected setup changed the project", files, err)
	}

	for _, dir := range []string{".gemini/antigravity-cli", ".codex"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	out, _ := invoke(t, a, 0, "setup", "--scope", "project", "--all", "--yes")
	if !strings.Contains(out, "Install codex skill") || strings.Contains(out, "Install agy") || strings.Contains(out, "Install gemini") {
		t.Fatal(out)
	}
}

func TestAntigravityRejectsLinkedSkillDirectory(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	dir := filepath.Join(home, ".gemini/config/skills")
	shared := t.TempDir()
	if err := os.MkdirAll(filepath.Dir(dir), 0700); err != nil {
		t.Fatal(err)
	}
	// Insert the link after planning to exercise the pre-write check.
	items, _, err := targets("setup", setupFlags{scope: "user", clients: []string{"agy"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	changes, err := prepare(manifest{}, items, false)
	if err != nil || len(changes) != 1 {
		t.Fatal("expected one planned skill", err)
	}
	if err := os.Symlink(shared, dir); err != nil {
		t.Skip("symlinks unavailable", err)
	}
	if err := changes[0].apply(); err == nil || !strings.Contains(err.Error(), dir) {
		t.Fatal("apply missed the link", err)
	}
	_, msg := invoke(t, a, 1, "setup", "--client", "agy", "--yes")
	if !strings.Contains(msg, dir) {
		t.Fatal(msg)
	}
	if target, err := os.Readlink(dir); err != nil || target != shared {
		t.Fatal("setup replaced the link", err)
	}
	if files, err := os.ReadDir(shared); err != nil || len(files) != 0 {
		t.Fatal("setup wrote through the link", files, err)
	}
}

func TestGeminiDiscoveryAfterAntigravityUndo(t *testing.T) {
	home := isolate(t)
	t.Setenv("PATH", t.TempDir())
	a := testApp(t, nil)
	gemini := filepath.Join(home, ".gemini")
	if err := os.Mkdir(gemini, 0700); err != nil {
		t.Fatal(err)
	}
	checkGemini := func() {
		t.Helper()
		out, _ := invoke(t, a, 0, "setup", "--all", "--dry-run")
		if !strings.Contains(out, "Install gemini rule") || strings.Contains(out, "Install agy") {
			t.Fatal(out)
		}
	}
	checkGemini()
	invoke(t, a, 0, "setup", "--client", "agy", "--yes")
	invoke(t, a, 2, "setup", "--all", "--dry-run")
	invoke(t, a, 0, "setup", "undo", "--client", "agy", "--yes")
	checkGemini()
}

func TestCustomAgentHomesStaySeparateFromProjects(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	config, project := t.TempDir(), t.TempDir()
	t.Chdir(project)
	t.Setenv("GEMINI_CLI_HOME", filepath.Join(config, "gemini home"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(config, "claude"))
	t.Setenv("PI_CODING_AGENT_DIR", filepath.Join(config, "pi"))
	t.Setenv("OPENCLAW_HOME", filepath.Join(config, "claw"))
	t.Setenv("OPENCLAW_PROFILE", "Team-X")
	const all = "gemini,claude-code,pi,openclaw"
	invoke(t, a, 0, "setup", "--client", all, "--yes")
	invoke(t, a, 0, "setup", "mcp", "--client", "gemini,claude-code", "--anonymous", "--yes")
	for _, rel := range []string{
		"gemini home/.gemini/GEMINI.md", "gemini home/.gemini/settings.json",
		"gemini home/.gemini/skills/context-web/SKILL.md",
		"claude/.claude.json", "claude/CLAUDE.md", "pi/AGENTS.md", "pi/skills/context-web/SKILL.md",
		"claw/.openclaw-Team-X/skills/context-web/SKILL.md",
	} {
		if !exists(filepath.Join(config, rel)) {
			t.Errorf("agent will not find %s", rel)
		}
	}
	if exists(filepath.Join(home, ".claude.json")) || exists(filepath.Join(home, ".pi")) || exists(filepath.Join(home, ".openclaw")) {
		t.Error("wrote outside selected agent homes")
	}
	// A general instruction to prefer MCP can steer a shell agent into an
	// unrelated hosted connector. Keep Gemini's tool IDs in its own rule.
	for _, rel := range []string{"gemini home/.gemini/GEMINI.md", "pi/AGENTS.md", "claude/CLAUDE.md"} {
		rule := textFile(t, filepath.Join(config, rel))
		for _, tool := range []string{"mcp_context-dev_search", "mcp_context-dev_scrape"} {
			if strings.Contains(rule, tool) != strings.HasSuffix(rel, "GEMINI.md") {
				t.Errorf("incorrect tool preference in %s", rel)
			}
		}
	}
	t.Setenv("OPENCLAW_STATE_DIR", filepath.Join(config, "other"))
	invoke(t, a, 0, "setup", "--client", "openclaw", "--yes")
	if !exists(filepath.Join(config, "other", "skills", "context-web", "SKILL.md")) {
		t.Error("explicit state directory must take precedence over the OpenClaw profile")
	}
	invoke(t, a, 0, "setup", "--scope", "project", "--client", all, "--yes")
	invoke(t, a, 0, "setup", "undo", "--scope", "user", "--client", all, "--yes")
	for _, dir := range []string{"", ".pi", ".claude", ".gemini"} {
		if !exists(filepath.Join(project, dir, "skills", "context-web", "SKILL.md")) {
			t.Errorf("custom agent home affected project skill in %s", dir)
		}
	}
	if err := filepath.WalkDir(config, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			t.Errorf("undo left %s behind", p)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestUnsafeSetupFailsBeforeWrites(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	for _, args := range [][]string{
		{"setup", "--client", "no-such-tool"}, {"setup", "--client", "codex", "--all"},
		{"setup", "defaults", "--strict", "-y"}, {"setup", "defaults", "--strict", "--client", "cursor", "--confirm-strict"},
		{"setup", "defaults", "--client", "codex", "--strict", "--yes", "--agent"},
		{"setup", "mcp", "--scope", "project"}, {"setup", "--scope", "profile"},
	} {
		invoke(t, a, 2, args...)
	}
	rule := filepath.Join(home, ".codex", "AGENTS.md")
	writeTestFile(t, rule, "<!-- context-dev:start -->\ncustom\n")
	invoke(t, a, 1, "setup", "--client", "claude-code,codex", "-y")
	if exists(filepath.Join(home, ".claude", "CLAUDE.md")) {
		t.Fatal("partial configuration")
	}
	if e := os.Remove(rule); e != nil {
		t.Fatal(e)
	}
	invoke(t, a, 0, "setup", "--client", "codex", "-y")
	skill := filepath.Join(home, ".agents", "skills", "context-web", "SKILL.md")
	writeTestFile(t, skill, "user-owned")
	invoke(t, a, 1, "setup", "undo", "-y")
	if textFile(t, skill) != "user-owned" {
		t.Fatal("removed an edited skill")
	}
}

func TestLinkedUserInstructions(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	profile := t.TempDir()
	t.Setenv("CLAUDE_CONFIG_DIR", profile)
	link := filepath.Join(profile, "CLAUDE.md")
	target := filepath.Join(home, "shared.md")
	writeTestFile(t, target, "Shared preferences")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks unavailable", err)
	}

	const retry = "context-dev setup skills --client claude-code"
	const hint = "To install only the claude-code skill, run " + retry
	for _, args := range [][]string{
		{"setup", "--client", "claude-code", "--yes"},
		{"init", "--client", "claude-code", "--skip-install", "--yes"},
		{"setup", "defaults", "--client", "claude-code", "--dry-run"},
		{"setup", "defaults", "--client", "claude-code", "--strict", "--confirm-strict"},
	} {
		_, stderr := invoke(t, a, 1, args...)
		if !strings.Contains(stderr, link) || !strings.Contains(stderr, "symlink") ||
			!strings.HasSuffix(strings.TrimSpace(stderr), "No changes applied. "+hint) {
			t.Fatal(stderr)
		}
	}
	_, stderr := invoke(t, a, 1, "init", "--client", "claude-code", "--mcp", "--yes", "--agent")
	f := obj(decode(t, stderr)["error"])
	const steps = "No changes applied. Use a terminal and confirm when prompted. If the v2 CLI isn't on PATH, run it with init --install-only or pass just --install-only to the installer script. " + hint
	if _, ok := f["next_command"]; ok || !strings.HasSuffix(stringVal(f["message"]), steps) {
		t.Fatal(stderr)
	}
	binary, _ := nativePath()
	registry, _ := statePath("managed.json")
	skill := filepath.Join(profile, "skills", "context-web", "SKILL.md")
	for _, path := range []string{binary, registry, skill, filepath.Join(profile, ".claude.json"), filepath.Join(profile, "settings.json")} {
		if exists(path) {
			t.Fatalf("partial setup at %s", path)
		}
	}
	invoke(t, a, 0, append(strings.Fields(retry)[1:], "--yes")...)
	if dest, err := os.Readlink(link); err != nil || dest != target || textFile(t, target) != "Shared preferences" || !exists(skill) {
		t.Fatal("expected only the profile skill to be installed", err)
	}
}

func TestLinkedProjectInstructions(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	project := t.TempDir()
	t.Chdir(project)
	invoke(t, a, 0, "setup", "--client", "codex", "--scope", "project", "--yes")
	registry, _ := statePath("managed.json")
	before := textFile(t, registry)
	link := filepath.Join(project, "AGENTS.md")
	target := filepath.Join(t.TempDir(), "shared.md")
	original := textFile(t, link)
	if err := os.Rename(link, target); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlinks unavailable", err)
	}

	for _, command := range []string{"refresh", "undo"} {
		_, stderr := invoke(t, a, 1, "setup", command, "--scope", "project", "--yes")
		if !strings.Contains(stderr, "expected a regular file") || strings.Contains(stderr, "setup skills") {
			t.Fatal(stderr)
		}
	}
	_, stderr := invoke(t, a, 1, "setup", "--client", "claude-code,pi", "--scope", "project", "--yes", "--agent")
	f := obj(decode(t, stderr)["error"])
	retry := stringVal(f["next_command"])
	if retry != "context-dev setup skills --client pi --scope project" ||
		!strings.HasSuffix(stringVal(f["message"]), "No changes applied. To install only the pi skill, run "+retry) {
		t.Fatal(stderr)
	}
	skill := filepath.Join(project, ".pi", "skills", "context-web", "SKILL.md")
	if exists(skill) || exists(filepath.Join(project, "CLAUDE.md")) || textFile(t, registry) != before {
		t.Fatal("partial project setup")
	}
	invoke(t, a, 0, append(strings.Fields(retry)[1:], "--yes")...)
	if dest, err := os.Readlink(link); err != nil || dest != target || textFile(t, target) != original || !exists(skill) {
		t.Fatal("expected only the project skill to be installed", err)
	}
}

func TestSharedProjectInstructions(t *testing.T) {
	isolate(t)
	project := t.TempDir()
	t.Chdir(project)
	a := testApp(t, nil)
	rule := filepath.Join(project, "AGENTS.md")
	writeTestFile(t, rule, "Keep this file.")
	args := []string{"setup", "--client", "codex,hermes,openclaw,pi", "--scope", "project", "--yes", "--json"}
	invoke(t, a, 0, args...)
	out, _ := invoke(t, a, 0, args...)
	if decode(t, out)["changed"] != float64(0) || strings.Count(textFile(t, rule), routingRule) != 1 {
		t.Fatal("expected one stable shared block")
	}
	invoke(t, a, 0, "setup", "--client", "opencode", "--scope", "project", "--yes")
	invoke(t, a, 0, "setup", "undo", "--client", "codex,pi,hermes,openclaw", "--scope", "project", "--yes")
	if !strings.Contains(textFile(t, rule), routingRule) {
		t.Fatal("removed the rule while OpenCode still uses it")
	}
	invoke(t, a, 0, "setup", "undo", "--scope", "project", "--yes")
	if textFile(t, rule) != "Keep this file." {
		t.Fatal("project not restored")
	}
	hermes := filepath.Join(project, ".hermes.md")
	writeTestFile(t, hermes, "Other rules")
	invoke(t, a, 0, "setup", "--scope", "project", "--client", "hermes", "--yes")
	if !strings.Contains(textFile(t, hermes), routingRule) || textFile(t, rule) != "Keep this file." {
		t.Fatal("ignored client-specific instructions")
	}
}

func TestGooseAndCodexShareOneSkill(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	skill := filepath.Join(home, ".agents", "skills", "context-web", "SKILL.md")
	both := []string{"setup", "--client", "codex,goose", "--yes", "--json"}
	// Goose joins a skill that setup already installed for Codex.
	invoke(t, a, 0, "setup", "--client", "codex", "--yes")
	invoke(t, a, 0, both...)
	if out, _ := invoke(t, a, 0, both...); decode(t, out)["changed"] != float64(0) {
		t.Fatal("setup was not idempotent", out)
	}
	for _, name := range []string{"codex", "goose"} {
		if out, _ := invoke(t, a, 0, "setup", "status", "--client", name); !strings.Contains(out, name+"  skill  installed  "+skill) {
			t.Fatal(out)
		}
	}
	for _, order := range [][]string{{"codex", "goose"}, {"goose", "codex"}} {
		invoke(t, a, 0, both...)
		invoke(t, a, 0, "setup", "undo", "--client", order[0], "--yes")
		if textFile(t, skill) != string(skills.Web) {
			t.Fatalf("undoing %s removed the skill %s still uses", order[0], order[1])
		}
		if out, _ := invoke(t, a, 0, "setup", "status"); strings.Contains(out, order[0]) || !strings.Contains(out, order[1]+"  rule  installed") {
			t.Fatal(out)
		}
		invoke(t, a, 0, "setup", "undo", "--client", order[1], "--yes")
		if exists(skill) {
			t.Fatal("left the skill behind after its last agent")
		}
	}
}

func TestGooseAndClineLocations(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	bin, config, project := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("PATH", bin)
	t.Setenv("PATHEXT", ".EXE")
	t.Chdir(project)
	for _, name := range []string{"goose", "goose.exe"} {
		writeTestFile(t, filepath.Join(bin, name), "")
		if err := os.Chmod(filepath.Join(bin, name), 0700); err != nil {
			t.Fatal(err)
		}
	}
	if found := detectedClients(home); len(found) != 0 {
		t.Fatal("the goose migration tool is not an agent", found)
	}
	goose := filepath.Join(home, "goose") // isolate points XDG_CONFIG_HOME at home.
	if runtime.GOOS == "windows" {
		goose = filepath.Join(home, "Block", "goose", "config")
	}
	for _, dir := range []string{goose, filepath.Join(home, ".cline", "data")} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if found := detectedClients(home); !slices.Equal(found, []string{"goose", "cline"}) {
		t.Fatal(found)
	}
	hints := filepath.Join(goose, ".goosehints")
	writeTestFile(t, hints, "My hints")
	invoke(t, a, 0, "setup", "--all", "--yes")
	invoke(t, a, 0, "setup", "mcp", "--client", "cline", "--anonymous", "--yes")
	cline := filepath.Join(home, ".cline")
	if !strings.HasPrefix(textFile(t, hints), "My hints\n<!-- context-dev:start -->") ||
		!strings.Contains(textFile(t, filepath.Join(cline, "rules", "context-web.md")), routingRule) ||
		!exists(filepath.Join(cline, "skills", "context-web", "SKILL.md")) ||
		!strings.Contains(textFile(t, filepath.Join(cline, "data", "settings", "cline_mcp_settings.json")), `"mcpServers"`) {
		t.Fatal("missing agent files")
	}
	invoke(t, a, 0, "setup", "undo", "--yes")
	if textFile(t, hints) != "My hints" || exists(filepath.Join(cline, "rules", "context-web.md")) {
		t.Fatal("undo did not restore the agent files")
	}

	t.Setenv("GOOSE_PATH_ROOT", filepath.Join(config, "goose"))
	t.Setenv("CLINE_DIR", filepath.Join(config, "cline"))
	t.Setenv("CLINE_DATA_DIR", filepath.Join(config, "data"))
	invoke(t, a, 0, "setup", "--client", "goose,cline", "--yes")
	invoke(t, a, 0, "setup", "mcp", "--client", "cline", "--anonymous", "--yes")
	for _, rel := range []string{"goose/config/.goosehints", "cline/rules/context-web.md", "cline/skills/context-web/SKILL.md", "data/settings/cline_mcp_settings.json"} {
		if !exists(filepath.Join(config, rel)) {
			t.Errorf("agent will not find %s", rel)
		}
	}
	invoke(t, a, 0, "setup", "--client", "goose,cline", "--scope", "project", "--yes")
	if strings.Count(textFile(t, filepath.Join(project, "AGENTS.md")), routingRule) != 1 ||
		!exists(filepath.Join(project, ".agents", "skills", "context-web", "SKILL.md")) ||
		!exists(filepath.Join(project, ".cline", "skills", "context-web", "SKILL.md")) {
		t.Fatal("custom agent homes affected project files")
	}
}

func TestMCPRegistrationKeepsCredentialMode(t *testing.T) {
	for _, mode := range []string{"--anonymous", "--profile=work"} {
		t.Run(mode, func(t *testing.T) {
			isolate(t)
			a := testApp(t, nil)
			t.Setenv("CONTEXT_DEV_API_KEY", "never-write-this")
			args := []string{"setup", "mcp", "--client", "codex,claude-code,opencode,gemini,cursor,windsurf,copilot", "--yes", "--json"}
			invoke(t, a, 0, append(args, mode)...)
			out, _ := invoke(t, a, 0, args...)
			if decode(t, out)["changed"] != float64(0) {
				t.Fatal("unrequested credential change", out)
			}
			invoke(t, a, 2, append(args, "--profile=other")...)
			state, err := readState()
			if err != nil || len(state) != 7 {
				t.Fatal(err, len(state))
			}
			for _, entry := range state {
				b := textFile(t, entry.Path)
				if !strings.Contains(b, mode) || strings.Contains(b, "never-write-this") {
					t.Fatal(entry.Client)
				}
			}
			invoke(t, a, 0, "setup", "undo", "--yes")
			for _, entry := range state {
				if exists(entry.Path) {
					t.Fatal("left a registration behind", entry.Client)
				}
			}
		})
	}
}
func TestTOMLStrictMCPAndUndo(t *testing.T) {
	for _, original := range []string{"", "[model]\nweb_search = 'live'\n", "# preferences\nweb_search = 'cached' # keep\n[projects]\n", "web_search = \"disabled\"\n"} {
		t.Run(original, func(t *testing.T) {
			home := isolate(t)
			path := filepath.Join(home, ".codex", "config.toml")
			if original != "" {
				writeTestFile(t, path, original)
			}
			m := manifest{}
			for _, kind := range []string{"mcp", "strict"} {
				changes, e := prepare(m, []entry{{Client: "codex", Kind: kind, Path: path, Scope: "user"}}, false)
				if e != nil {
					t.Fatal(e)
				}
				if e = applyChanges(changes, m); e != nil {
					t.Fatal(e)
				}
			}
			var v object
			b := textFile(t, path)
			if toml.Unmarshal([]byte(b), &v) != nil || v["web_search"] != "disabled" || obj(v["mcp_servers"])["context-dev"] == nil {
				t.Fatal(b)
			}
			items, _, e := targets("undo", setupFlags{scope: "user"}, m)
			if e != nil {
				t.Fatal(e)
			}
			changes, e := prepare(m, items, true)
			if e != nil {
				t.Fatal(e)
			}
			if e = applyChanges(changes, m); e != nil {
				t.Fatal(e)
			}
			if original == "" {
				if exists(path) {
					t.Error("created config left behind")
				}
			} else if textFile(t, path) != original {
				t.Errorf("user settings changed: %q", textFile(t, path))
			}
		})
	}
}
func TestClaudeRespectsExistingDeniesAndComments(t *testing.T) {
	for _, input := range []string{`{}`, `{"permissions":{"deny":["WebFetch","Bash(rm *)"]}}`, "{\n // hello\n \"permissions\": {\"allow\": [\"Read\"],},\n}"} {
		m := entry{Client: "claude-code", Kind: "strict"}
		next, e := editJSON(&m, []byte(input), false, false)
		if e != nil {
			t.Fatal(e)
		}
		if bytes.Count(next, []byte("WebSearch")) != 1 || bytes.Count(next, []byte("WebFetch")) != 1 {
			t.Fatal(string(next))
		}
		next, e = editJSON(&m, next, false, true)
		if e != nil {
			t.Fatal(e)
		}
		changed := append([]byte(`{"unrelated":true,`), next[1:]...)
		after, e := editJSON(&m, changed, true, true)
		if e != nil {
			t.Fatal(e)
		}
		raw, e := hujson.Standardize(bytes.Clone(after))
		if e != nil {
			t.Fatal(e)
		}
		if strings.Contains(input, "hello") && !bytes.Contains(after, []byte("hello")) {
			t.Fatal("comment lost")
		}
		if strings.Contains(input, "WebFetch") != bytes.Contains(raw, []byte("WebFetch")) || bytes.Contains(raw, []byte("WebSearch")) || decode(t, string(raw))["unrelated"] != true {
			t.Errorf("%s -> %s", input, raw)
		}
	}
}
func TestAtomicRollback(t *testing.T) {
	dir := isolate(t)
	a, b := filepath.Join(dir, "a"), filepath.Join(dir, "b")
	writeTestFile(t, b, "concurrent edit")
	changes := []change{{entry: entry{Path: a}, mode: 0600, after: []byte("added")}, {entry: entry{Path: b}, mode: 0600, after: []byte("wrong")}}
	if err := applyChanges(changes, manifest{}); err == nil {
		t.Fatal("missed collision")
	}
	if exists(a) || textFile(t, b) != "concurrent edit" {
		t.Fatal("rollback failed")
	}
}

func TestMCPRateLimitLoginHint(t *testing.T) {
	isolate(t)
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
	})
	a.opts.timeout = time.Second
	result, _, err := a.callTool(t.Context(), []string{"scrape"}, "example.com")
	if err != nil || result == nil || !result.IsError || len(result.Content) != 1 {
		t.Fatal(err, result)
	}
	f := obj(decode(t, result.Content[0].(*mcp.TextContent).Text)["error"])
	if f["code"] != "RATE_LIMITED" || f["next_command"] != "context-dev login" {
		t.Fatal(f)
	}
}

func TestMCPDiscoveryAndInputBoundary(t *testing.T) {
	isolate(t)
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/search" {
			var body object
			if json.NewDecoder(r.Body).Decode(&body) != nil || body["query"] != "battery recycling" ||
				obj(obj(body["index"])["date"])["from"] != "2026-12-10T00:00:00Z" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected search request", body)
			}
			fmt.Fprint(w, `{"results":[]}`)
			return
		}
		if r.Method != "POST" || r.URL.Path != "/v1/web/scrape" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected MCP request")
		}
		var params object
		if json.NewDecoder(r.Body).Decode(&params) != nil || params["url"] != "https://example.com" {
			t.Error("unexpected MCP input")
		}
		fmt.Fprint(w, `{"markdown":{"success":true,"data":"public page"}}`)
	})
	t.Setenv("CONTEXT_DEV_API_KEY", "must-be-ignored")
	a.opts.anonymous = true
	a.opts.timeout = time.Second
	client := mcp.NewClient(&mcp.Implementation{Name: "cli-test", Version: "1"}, nil)
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	server, e := a.server().Connect(ctx, serverTransport, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer server.Close()
	session, e := client.Connect(ctx, clientTransport, nil)
	if e != nil {
		t.Fatal(e)
	}
	defer session.Close()
	tools, e := session.ListTools(ctx, nil)
	if e != nil || len(tools.Tools) != 2 {
		t.Fatal(e, tools)
	}
	for _, tool := range tools.Tools {
		switch tool.Name {
		case "search", "scrape":
			if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
				t.Fatal("anonymous read missing a read-only hint", tool.Name)
			}
		default:
			t.Fatal(tool.Name)
		}
	}
	search, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "search", Arguments: object{"query": "battery recycling", "since": "7d"}})
	if err != nil || search.IsError {
		t.Fatal("invalid MCP search", err, search)
	}
	for _, args := range []object{{"url": "-"}, {"url": "--help"}, {"url": "http://localhost"}, {"url": "example.com", "params": "@/etc/hosts"}} {
		r, e := session.CallTool(ctx, &mcp.CallToolParams{Name: "scrape", Arguments: args})
		if e == nil && !r.IsError {
			t.Fatal("MCP accepted invalid arguments", args)
		}
	}
	r, err := session.CallTool(ctx, &mcp.CallToolParams{Name: "scrape", Arguments: object{"url": "example.com"}})
	if err != nil || r.IsError || len(r.Content) != 1 {
		t.Fatalf("unusable MCP response %+v %v", r, err)
	}
	if obj(decode(t, r.Content[0].(*mcp.TextContent).Text)["data"])["markdown"] != "public page" {
		t.Error("MCP returned a different result from the CLI")
	}
}
func TestSchemaMetadata(t *testing.T) {
	isolate(t)
	app := testApp(t, nil)
	s, _ := invoke(t, app, 0, "schema")
	var doc struct{ Commands []object }
	if json.Unmarshal([]byte(s), &doc) != nil || len(doc.Commands) < 15 {
		t.Fatal("incomplete schema")
	}
	for key := range routes {
		op, defs, err := operationSchema(key)
		if err != nil {
			t.Fatal(err)
		}
		schemas := obj(defs["schemas"])
		if key == "usage" && (schemas["ScrapeRequest"] != nil || schemas["OrgUsageResponse"] == nil) {
			t.Fatal("usage schema includes unrelated fields or lost its response")
		}
		raw, err := json.Marshal(object{"operation": op, "components": defs})
		if err != nil {
			t.Fatal(err)
		}
		for _, ref := range strings.Split(string(raw), "#/components/schemas/")[1:] {
			name, _, _ := strings.Cut(ref, `"`)
			if schemas[name] == nil {
				t.Fatalf("%s: unresolved reference to %s", key, name)
			}
		}
	}
}

func TestProjectStatusFiltersAndDirectoryReplacement(t *testing.T) {
	isolate(t)
	project := t.TempDir()
	t.Chdir(project)
	a := testApp(t, nil)
	invoke(t, a, 0, "setup", "--client", "codex", "--yes")
	invoke(t, a, 0, "setup", "--scope", "project", "--client", "codex,pi", "--yes")
	invoke(t, a, 2, "setup", "status", "--client", "missing")
	invoke(t, a, 2, "setup", "status", "--scope", "unknown")
	invoke(t, a, 2, "setup", "status", "--all", "--client", "codex")
	for _, scope := range []string{"user", "project"} {
		out, _ := invoke(t, a, 0, "setup", "status", "--client", "codex", "--scope", scope, "--agent")
		var result []object
		if json.Unmarshal([]byte(out), &result) != nil || len(result) != 2 {
			t.Fatal(out)
		}
		for _, item := range result {
			if item["client"] != "codex" || (item["scope"] == "user") != (scope == "user") {
				t.Fatal(out)
			}
		}
	}
	dir := filepath.Join(project, ".agents")
	moved := filepath.Join(t.TempDir(), "other")
	if e := os.Rename(dir, moved); e != nil {
		t.Fatal(e)
	}
	if e := os.Symlink(moved, dir); e != nil {
		t.Skip("symlinks unavailable", e)
	}
	out, _ := invoke(t, a, 0, "setup", "status", "--client", "codex", "--scope", "project")
	if !strings.Contains(out, "unreadable") {
		t.Fatal("status followed project symlink", out)
	}
	invoke(t, a, 1, "setup", "undo", "--scope", "project", "--client", "codex", "--yes")
	if !exists(filepath.Join(moved, "skills", "context-web", "SKILL.md")) {
		t.Fatal("undo followed project symlink")
	}
}

func TestSchemaMatchesRunnableHelp(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	help, _ := invoke(t, a, 0, "help", "--all")
	raw, _ := invoke(t, a, 0, "schema")
	root := decode(t, raw)
	var lines []string
	var walk func(object)
	walk = func(c object) {
		if c["runnable"] == true {
			lines = append(lines, fmt.Sprintf("%-48s %s\n", c["usage"], c["description"]))
		}
		if c["command"] == "context-dev search" {
			if c["data_command"] != true || c["supports_dry_run"] != true || obj(obj(c["flags"])["limit"])["shorthand"] != "n" {
				t.Fatal("missing search capabilities")
			}
		}
		for _, child := range c["commands"].([]any) {
			walk(obj(child))
		}
	}
	walk(root)
	if strings.Join(lines, "") != help {
		t.Fatal("schema and help disagree on runnable commands", strings.Join(lines, ""), help)
	}
}
