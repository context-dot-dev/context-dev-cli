package cli

import (
	"fmt"
	"net/http"
	"runtime"
	"testing"
)

func TestAgentAttribution(t *testing.T) {
	for _, tc := range []struct{ key, value, want string }{
		{"CODEX_THREAD_ID", "private-thread-id", "codex"},
		{"CLAUDE_CODE_ENTRYPOINT", "cli", "claude-code"},
		{"CURSOR_AGENT", "1", "cursor"},
		{"OPENCODE", "1", "opencode"},
		{"GEMINI_CLI", "true", "gemini-cli"},
		{"GOOSE_TERMINAL", "yes", "goose"},
		{"CLINE_ACTIVE", "1", "cline"},
		{"CLAUDECODE", " False ", ""},
		{"CODEX_SANDBOX", "0", ""},
		{"CODEX_HOME", "/private/path", ""},
	} {
		t.Run(tc.key, func(t *testing.T) {
			isolate(t)
			t.Setenv(tc.key, tc.value)
			header := http.Header{}
			newApp("2.0.0", "").setClientHeaders(header, true)
			if got := header.Get("X-Context-Agent"); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAttributionOnWire(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fake")
	t.Setenv("CLAUDECODE", "1")
	t.Setenv("CODEX_THREAD_ID", "never-forward-this")
	const client = "ContextDev/CLI 2.0.0-test"
	for _, tc := range []struct{ flag, optOut, agent, ua string }{
		{"--json", "", "codex", client + " (" + runtime.GOOS + "; " + runtime.GOARCH + ")"},
		{"--anonymous", "", "", client},
		{"--agent", "CONTEXT_DEV_NO_TELEMETRY", "", "ContextDev"},
		{"--agent", "DO_NOT_TRACK", "", "ContextDev"},
	} {
		t.Run(tc.flag+tc.optOut, func(t *testing.T) {
			if tc.optOut != "" {
				t.Setenv(tc.optOut, "1")
			}
			a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("X-Context-Agent") != tc.agent || r.UserAgent() != tc.ua {
					t.Errorf("unexpected attribution %q %q", r.Header.Get("X-Context-Agent"), r.UserAgent())
				}
				fmt.Fprint(w, `{"results":[],"request_id":"test"}`)
			})
			invoke(t, a, 0, "search", "example", tc.flag)
		})
	}
}
