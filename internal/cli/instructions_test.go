package cli

import (
	"regexp"
	"strings"
	"testing"
)

func TestInstructionsOffline(t *testing.T) {
	calls := 0
	a := noticeApp(t, "2.0.0", "v2.1.0", &calls)
	a.auth, a.in, a.openBrowser = nil, nil, nil
	plain, stderr := invoke(t, a, 0, "instructions")
	if len(plain) >= 8000 || stderr != "" || strings.Contains(plain, "{{") {
		t.Fatalf("unexpected guide: %d bytes, stderr %q", len(plain), stderr)
	}
	for _, phrase := range []string{"# Context.dev", "init --client codex --yes --offline --no-input", "A preview does not reserve credits", "Never ask for a key in chat"} {
		if !strings.Contains(plain, phrase) {
			t.Errorf("missing guidance: %s", phrase)
		}
	}
	for _, flag := range []string{"--json", "--agent", "--jsonl"} {
		out, stderr := invoke(t, a, 0, "instructions", flag)
		v := decode(t, out)
		if stderr != "" || v["version"] != float64(1) || v["instructions"] != strings.TrimSpace(plain) {
			t.Errorf("unexpected output for %s: %s %s", flag, out, stderr)
		}
	}
	invoke(t, a, 2, "instructions", "extra")
	if calls != 0 {
		t.Fatal("instructions made an HTTP request")
	}
}

func TestInstructionsSignIn(t *testing.T) {
	plain, _ := invoke(t, testApp(t, nil), 0, "instructions")
	for _, phrase := range []string{
		"only asked for a search or a page read", "declined an account",
		"reports the credential source", "unless the service rejects them",
		"For API-key-only operations, ask the user to replace the key",
		"Keep passing `--profile default` on subsequent requests",
		"Confirm the organization and scopes with the user", "Plain login resets extra grants",
		"context-dev login --usage --profile default", "same approved options",
		"their browser will open so they can sign up or sign in and approve",
		"Never enter credentials or approve for them",
		"select and verify the approved organization and permissions in the browser",
		"Cancel rather than approve", "Extra-access flags can retain previous grants",
		"granted scopes differ from the approved set",
		"Run `context-dev login` yourself, without `--agent` or `--json`",
		"one sign-in at a time", "up to about five minutes",
		"Browser denial is not a launch failure", "Ask for fresh approval before any fallback",
		"cancel the first attempt", "wait for it to end", "context-dev login --no-open",
		"share the full sign-in link from live stderr immediately", "same computer",
		"cannot stream stderr", "local terminal",
		"After approval, check `context-dev whoami`", "context-dev whoami --profile default --json",
		"Profile not found", "proceed with authorized sign-in", "Account changed",
		"Never infer a missing profile from `AUTH_REQUIRED` alone",
		"OAUTH_REJECTED", "an approved scope change", "same profile only with explicit approval",
		"exact profile used for login", "context-dev whoami --profile work --json",
		"verify the saved organization and granted scopes before any retry",
		"For remote machines and apps, use an API key", "https://www.context.dev/auth.md",
	} {
		if !strings.Contains(plain, phrase) {
			t.Errorf("missing sign-in guidance: %s", phrase)
		}
	}
}

func TestInstructionsReferences(t *testing.T) {
	a := testApp(t, nil)
	help, _ := invoke(t, a, 0, "--help")
	if !strings.Contains(help, "For agents") || !strings.Contains(help, "context-dev instructions") {
		t.Fatal("missing instructions in root help")
	}
	text, _ := invoke(t, a, 0, "instructions")
	for _, match := range regexp.MustCompile("`([^`]+)`").FindAllStringSubmatch(text, -1) {
		fields := strings.Fields(match[1])
		root := a.root()
		switch {
		case fields[0] == "context-dev":
			root.InitDefaultHelpCmd()
			cmd, rest, err := root.Find(fields[1:])
			if err != nil || !cmd.Runnable() {
				t.Errorf("unknown command %q: %v", match[1], err)
				continue
			}
			cmd.InitDefaultHelpFlag()
			if err := cmd.ParseFlags(rest); err != nil {
				t.Errorf("%q: %v", match[1], err)
			}
		case strings.HasPrefix(fields[0], "--"):
			if root.PersistentFlags().Lookup(strings.TrimPrefix(fields[0], "--")) == nil {
				t.Errorf("unknown global flag %s", fields[0])
			}
		}
	}
}
