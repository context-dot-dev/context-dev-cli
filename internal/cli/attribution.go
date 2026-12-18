package cli

import (
	"net/http"
	"os"
	"runtime"
	"strings"
)

// Check process markers only. Never send their values or inspect installed tools.
// Prefer the more specific markers over Claude Code's commonly inherited ones.
var agentMarkers = []struct {
	name string
	keys []string
}{
	{"codex", []string{
		"CODEX_THREAD_ID", "CODEX_SANDBOX", "CODEX_SANDBOX_NETWORK_DISABLED",
		"CODEX_MANAGED_BY_NPM", "CODEX_MANAGED_BY_BUN", "CODEX_MANAGED_BY_PNPM", "CODEX_MANAGED_BY_VITE_PLUS",
	}},
	{"gemini-cli", []string{"GEMINI_CLI"}},
	{"opencode", []string{"OPENCODE"}},
	{"cursor", []string{"CURSOR_AGENT"}},
	{"goose", []string{"GOOSE_TERMINAL"}},
	{"cline", []string{"CLINE_ACTIVE"}},
	{"claude-code", []string{"CLAUDECODE", "CLAUDE_CODE_ENTRYPOINT"}},
}

func markerSet(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "", "0", "false", "no", "off":
		return false
	}
	return true
}

func (a *application) setClientHeaders(header http.Header, authenticated bool) {
	if markerSet("CONTEXT_DEV_NO_TELEMETRY") || markerSet("DO_NOT_TRACK") {
		header.Set("User-Agent", "ContextDev")
		return
	}
	if a.check {
		header.Set("User-Agent", "ContextDev/CLI-Check "+a.version)
		return
	}
	client := "ContextDev/CLI " + a.version
	if !authenticated {
		header.Set("User-Agent", client)
		return
	}
	header.Set("User-Agent", client+" ("+runtime.GOOS+"; "+runtime.GOARCH+")")
	for _, agent := range agentMarkers {
		for _, key := range agent.keys {
			if markerSet(key) {
				header.Set("X-Context-Agent", agent.name)
				return
			}
		}
	}
}
