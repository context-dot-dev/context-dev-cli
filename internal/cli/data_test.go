package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestSwarmRequestsAndRepeats(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		var p object
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		s := obj(p["swarm"])
		if s["id"] != "run-1" {
			t.Errorf("unexpected swarm %v", s)
		}
		if r.URL.Path == "/v1/search" {
			fmt.Fprint(w, `{"results":[],"swarm":{"id":"run-1","duplicates_skipped":2,"exhausted":true}}`)
			return
		}
		w.Header().Set("X-Context-Swarm-Reused", "true")
		w.Header().Set("X-Context-Swarm-Credits-Saved", "1")
		if s["once"] == true {
			w.WriteHeader(http.StatusAlreadyReported)
			fmt.Fprint(w, `{"request_id":"8e62b990-fc19-49fa-ab55-c99772a11e6d","cache_metadata":{"status":"hit","age_ms":100},"swarm":{"id":"run-1","status":"already_scraped","reused":true,"credits_saved":1}}`)
			return
		}
		fmt.Fprint(w, `{"markdown":{"success":true,"data":"Page"}}`)
	})
	out, _ := invoke(t, a, 0, "search", "robots", "--swarm", " run-1 ", "--agent")
	if obj(obj(decode(t, out)["meta"])["swarm"])["exhausted"] != true {
		t.Fatal(out)
	}
	out, _ = invoke(t, a, 0, "scrape", "example.com", "--swarm", "run-1", "--json")
	result := decode(t, out)
	if obj(result["data"])["markdown"] != "Page" || obj(obj(result["meta"])["swarm"])["credits_saved"] != float64(1) {
		t.Fatal(out)
	}
	out, _ = invoke(t, a, 0, "scrape", "example.com", "--swarm", "run-1", "--once", "--agent", "--max-chars", "2")
	result = decode(t, out)
	if obj(obj(result["data"])["swarm"])["status"] != "already_scraped" || obj(obj(result["meta"])["swarm"])["id"] != "run-1" {
		t.Fatal(out)
	}
	out, _ = invoke(t, a, 0, "scrape", "example.com", "--swarm", "run-1", "--once", "--max-chars", "2")
	if out != "" {
		t.Fatal(out)
	}
	invoke(t, a, 2, "scrape", "example.com", "--once", "--dry-run")
	invoke(t, a, 2, "search", "robots", "--swarm", "  ", "--dry-run")
	invoke(t, a, 2, "search", "robots", "--swarm", strings.Repeat("a", 129), "--dry-run")
}

func isolate(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, agent := range agentMarkers {
		for _, key := range agent.keys {
			t.Setenv(key, "")
		}
	}
	t.Setenv("CONTEXT_DEV_NO_TELEMETRY", "")
	t.Setenv("DO_NOT_TRACK", "")
	for _, k := range []string{"HOME", "USERPROFILE", "APPDATA", "XDG_CONFIG_HOME"} {
		t.Setenv(k, dir)
	}
	for _, k := range []string{
		"CONTEXT_DEV_API_KEY", "CONTEXT_DEV_BASE_URL", "CONTEXT_DEV_OAUTH_CLIENT_ID",
		"CODEX_HOME", "CLAUDE_CONFIG_DIR", "HERMES_HOME", "GEMINI_CLI_HOME", "PI_CODING_AGENT_DIR",
		"OPENCLAW_HOME", "OPENCLAW_STATE_DIR", "OPENCLAW_PROFILE", "GOOSE_PATH_ROOT", "CLINE_DIR", "CLINE_DATA_DIR",
		"SHELL", "ZDOTDIR", "CI", "CONTEXT_DEV_NO_UPDATE_NOTIFIER",
	} {
		t.Setenv(k, "")
	}
	return dir
}
func testApp(t *testing.T, handler http.HandlerFunc) *application {
	t.Helper()
	a := newApp("2.0.0-test", "ctxt_app_test")
	if handler == nil {
		handler = func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
			http.Error(w, "unexpected", 500)
		}
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	a.api, a.issuer = server.URL+"/v1", server.URL
	a.interactive = false
	a.terminal = false
	a.now = func() time.Time { return time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC) }
	a.in = strings.NewReader("")
	a.foreground = func() bool { return true }
	return a
}
func invoke(t *testing.T, a *application, expected int, args ...string) (string, string) {
	t.Helper()
	var out, stderr bytes.Buffer
	child := *a
	child.out, child.stderr = &out, &stderr
	code := child.execute(context.Background(), args)
	if code != expected {
		t.Fatalf("%s: expected exit %d, got %d: %.450s %.300s", args, expected, code, stderr.String(), out.String())
	}
	return out.String(), stderr.String()
}
func decode(t *testing.T, raw string) object {
	t.Helper()
	var v object
	if e := json.Unmarshal([]byte(raw), &v); e != nil {
		t.Fatalf("invalid JSON %.180s: %v", raw, e)
	}
	return v
}
func dry(t *testing.T, a *application, args ...string) object {
	t.Helper()
	out, _ := invoke(t, a, 0, append(args, "--dry-run")...)
	return obj(decode(t, out)["params"])
}

func TestLocalPreviewsAndUsageParams(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	for _, tc := range []struct {
		command []string
		keyless bool
	}{
		{[]string{"search", "a query"}, true},
		{[]string{"search", "a query", "--index", "scholar"}, false},
		{[]string{"scrape", "example.com"}, true},
		{[]string{"scrape", "example.com", "--format", "markdown,screenshot"}, true},
		{[]string{"scrape", "example.com", "--format", "screenshot"}, false},
		{[]string{"enrich", "jane@example.com"}, false},
		{[]string{"usage", "--params", "{}"}, false},
	} {
		out, _ := invoke(t, a, 0, append(tc.command, "--profile", "missing", "--agent", "--dry-run")...)
		if decode(t, out)["anonymous_allowed"] != tc.keyless {
			t.Fatal(out)
		}
	}
	byPath := `{"group_by":"path"}`
	if dry(t, a, "usage", "history", "--params", byPath)["group_by"] != "path" {
		t.Fatal("missing usage filter")
	}
	invoke(t, a, 2, "usage", "--params", byPath, "--dry-run")
	invoke(t, a, 2, "usage", "history", "--by", "key", "--params", byPath, "--dry-run")
}

func TestOnlyApprovedOperations(t *testing.T) {
	isolate(t)
	api := obj(decode(t, string(contract))["operations"])
	expected := map[string]string{
		"search":          "POST /search",
		"scrape":          "POST /web/scrape",
		"enrich":          "POST /people/enrich",
		"usage":           "GET /org/usage",
		"history":         "GET /org/usage/history",
		"map":             "GET /web/urls",
		"crawl":           "POST /web/crawl",
		"answer":          "POST /web/answers",
		"brand":           "POST /brand",
		"batches":         "GET /batch/list",
		"batchSubmit":     "POST /batch/submit",
		"batchGet":        "GET /batch/{batch_id}",
		"batchResults":    "GET /batch/{batch_id}/results",
		"batchCancel":     "POST /batch/{batch_id}/cancel",
		"batchDelete":     "DELETE /batch/{batch_id}",
		"monitors":        "GET /monitors",
		"monitorCreate":   "POST /monitors",
		"monitorGet":      "GET /monitors/{monitor_id}",
		"monitorUpdate":   "PATCH /monitors/{monitor_id}",
		"monitorDelete":   "DELETE /monitors/{monitor_id}",
		"monitorRun":      "POST /monitors/{monitor_id}/run",
		"allRuns":         "GET /monitors/runs",
		"monitorRuns":     "GET /monitors/{monitor_id}/runs",
		"monitorRunGet":   "GET /monitors/{monitor_id}/runs/{run_id}",
		"allChanges":      "GET /monitors/changes",
		"monitorChanges":  "GET /monitors/{monitor_id}/changes",
		"monitorChange":   "GET /monitors/changes/{change_id}",
		"monitorUsage":    "GET /monitors/credit-usage",
		"monitorLimits":   "GET /monitors/limits",
		"monitorRotate":   "POST /monitors/{monitor_id}/webhook/rotate-secret",
		"logs":            "GET /org/logs",
		"logGet":          "GET /org/logs/{request_id}",
		"webhooks":        "POST /webhooks/deliveries",
		"webhookGet":      "GET /webhooks/deliveries/{delivery_id}",
		"webhookAttempts": "GET /webhooks/deliveries/{delivery_id}/attempts",
		"webhookRetry":    "POST /webhooks/deliveries/{delivery_id}/retry",
		"parse":           "POST /parse",
		"profiles":        "GET /org/browser/profiles",
		"feedback":        "POST /feedback",
	}
	if len(api) != len(expected) || len(routes) != len(expected) {
		t.Fatal("unexpected operation count")
	}
	for name, want := range expected {
		r := routes[name]
		op := obj(api[name])
		if r.Method+" "+r.Path != want || op["path"] != r.Path || op["method"] != r.Method {
			t.Fatalf("unexpected %s route", name)
		}
	}
	a := testApp(t, nil)
	for _, cmd := range []string{"web", "news", "scholar", "people", "company", "extract", "curl", "api", "batch", "access-policies", "prefetch"} {
		invoke(t, a, 2, cmd, "sample", "--agent")
	}
}
func TestSearchFlags(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	for _, tt := range []struct {
		index, key string
		args       []string
	}{
		{"web", "includeDomains", []string{"--site", "docs.example.com", "--language", "en", "--exclude-site", "old.example.com"}},
		{"news", "countries", []string{"--country", "us,gb", "--since", "7d"}},
		{"people", "mode", []string{"--mode", "fast", "--cursor", "abc"}},
		{"scholar", "sort", []string{"--sort", "date_desc", "--since", "2026-12-01"}},
		{"companies", "mode", []string{"--mode", "ultra"}},
	} {
		t.Run(tt.index, func(t *testing.T) {
			p := dry(t, a, append([]string{"search", "new research", "--index", tt.index}, tt.args...)...)
			idx := obj(p["index"])
			if idx["id"] != tt.index || idx[tt.key] == nil || p["limit"] != float64(5) {
				t.Fatal(p)
			}
		})
	}
	a.in = strings.NewReader("two words\n")
	p := dry(t, a, "search", "-", "--limit", "10", "--params", `{"index":{"highlights":{"maxCharacters":450}}}`)
	if obj(obj(p["index"])["highlights"])["maxCharacters"] != float64(450) {
		t.Fatal(p)
	}
}
func TestScrapeAndEnrich(t *testing.T) {
	dir := isolate(t)
	a := testApp(t, nil)
	file := filepath.Join(dir, "price schema.json")
	if e := os.WriteFile(file, []byte(`{"type":"object","properties":{"price":{"type":"number"}}}`), 0600); e != nil {
		t.Fatal(e)
	}
	p := dry(t, a, "scrape", "example.com", "--format", "markdown,images", "--schema", "@"+file, "--full-page", "--focus", "prices", "--network-url", "https://example.com/api/*", "--max-age", "0", "--main-only=false", "--wait-for", "0")
	if p["url"] != "https://example.com" || p["maxAgeMs"] != float64(0) || obj(p["sharedParams"])["mainContentOnly"] != false {
		t.Fatal(p)
	}
	for _, kind := range []string{"markdown", "images", "json", "screenshot", "highlights", "network"} {
		if obj(p["formats"])[kind] != true {
			t.Errorf("missing %s", kind)
		}
	}
	for _, kind := range []string{"html", "product", "bytes", "changes"} {
		dry(t, a, "scrape", "example.com", "--format", kind)
	}
	dry(t, a, "scrape", "example.com", "--parser", "google-maps")
	dry(t, a, "enrich", "--profile-url", "linkedin.com/in/example")
	p = dry(t, a, "enrich", "--name", "Jane van Doe", "--company", "Test", "--education", "University", "--location", "Paris")
	if obj(p["name"])["last"] != "van Doe" || obj(p["company"])["name"] != "Test" {
		t.Fatal(p)
	}
}
func TestRejectBeforeTransport(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	for _, args := range [][]string{
		{"search", "x", "--site", "a.com", "--index", "people"}, {"search", "x", "--cursor", "1"},
		{"search", "x", "--index", "internal"}, {"search", "x", "--limit", "101"}, {"search", "x", "--since", "-8d"},
		{"search", "x", "--params", `{"query":"another"}`}, {"search", "x", "--params", `{"index":{"unknown":true}}`},
		{"search", "x", "--urls"}, {"search", "x", "--json", "--jsonl"}, {"search", "x", "--timeout", "0s"},
		{"scrape", "localhost:3000"}, {"scrape", "http://127.0.0.1/a"}, {"scrape", "http://[::1]/"}, {"scrape", "https://169.254.169.254"},
		{"scrape", "http://0x7f.0.0.1"}, {"scrape", "http://0x7f.0.0.0x1"}, {"scrape", "http://printer.home.arpa"},
		{"scrape", "http://１２７。０。０。１"}, {"scrape", "https://host。internal"}, {"scrape", "http://example.com/?refresh_token=test"},
		{"scrape", "file:///etc/passwd"}, {"scrape", "a.com\nb.com"}, {"scrape", "https://user:pass@example.com"},
		{"scrape", "https://example.com/?X-Amz-Signature=private"}, {"scrape", "http://dev.internal"},
		{"scrape", "example.com", "--format", "invalid"}, {"scrape", "example.com", "--format", "json"},
		{"scrape", "example.com", "--format", "parse"}, {"scrape", "example.com", "--format", "network"},
		{"scrape", "example.com", "--params", `{"url":"https://another.com"}`}, {"scrape", "example.com", "--params", `{"sharedParams":{"profile":"prof_secret"}}`},
		{"enrich", "not-email"}, {"enrich", "--name", "Jane Doe"}, {"enrich", "--name", "Jane", "--company", "Acme"},
		{"usage", "history", "--since", "8d", "--interval", "hour"}, {"usage", "history", "--since", "367d"},
		{"usage", "history", "--from", "2026-09-01", "--since", "7d"}, {"usage", "history", "--by", "secret"},
		{"usage", "--profile", "../oops"}, {"login", "--dry-run"}, {"status", "--anonymous", "--profile", "foo"},
	} {
		out, err := invoke(t, a, 2, append(args, "--agent")...)
		if out != "" || obj(decode(t, err)["error"])["code"] != "INVALID_INPUT" {
			t.Fatal(args, err)
		}
	}
	for _, args := range [][]string{{"enrich", "jane@example.com"}, {"usage"}, {"search", "news", "--index", "news"}, {"search", "query", "--limit", "11"}, {"scrape", "example.com", "--format", "images"}} {
		invoke(t, a, 3, args...)
	}
}
func TestWireTargetsAndRendering(t *testing.T) {
	isolate(t)
	var count atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		wantClient := "ContextDev/CLI 2.0.0-test"
		if r.Header.Get("Authorization") != "" {
			wantClient += " (" + runtime.GOOS + "; " + runtime.GOARCH + ")"
		}
		if r.Header.Get("User-Agent") != wantClient {
			t.Error("missing agent identifier")
		}
		if r.URL.Path == "/v1/search" {
			if r.Header.Get("Authorization") != "" {
				t.Error("unwanted credential")
			}
			var p object
			if e := json.NewDecoder(r.Body).Decode(&p); e != nil || obj(p["index"])["id"] != "web" || p["query"] != "query" {
				t.Error("unexpected body", p)
			}
			fmt.Fprint(w, `{"results":[{"url":"https://example.com/","title":"An example","description":"été日本語"}],"request_id":"req-1","next_cursor":"cursor1","key_metadata":{"credits_consumed":2,"credits_remaining":10}}`)
			return
		}
		if r.Header.Get("Authorization") != "Bearer fake" {
			t.Error("missing credential")
		}
		switch r.Method + " " + r.URL.Path {
		case "POST /v1/web/scrape":
			fmt.Fprint(w, `{"url":"https://example.com/","markdown":{"requested":true,"success":true,"data":"# Heading"},"images":{"requested":true,"success":false,"error_code":"TIMEOUT","message":"Late"},"isPartial":false,"request_id":"req-2"}`)
		case "POST /v1/people/enrich":
			fmt.Fprint(w, `{"match":{"status":"not_found","person":null},"partial":false}`)
		case "GET /v1/org/usage":
			fmt.Fprint(w, `{"credits_remaining":350,"period":null,"plan":{"name":"Free","concurrent_requests":2,"requests_per_minute":60},"next_refill":null,"auto_topup":{"enabled":false}}`)
		case "GET /v1/org/usage/history":
			q := r.URL.Query()
			if q.Get("from") != "2026-12-10T00:00:00Z" || q.Get("group_by") != "path" || q.Get("interval") != "day" {
				t.Error(q)
			}
			fmt.Fprint(w, `{"total_request_count":20,"total_credits_used":45,"data":[{"start":"Dec 10","credits_used":45,"request_count":20,"groups":[{"value":"/search","credits_used":45,"request_count":20}]}]}`)
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
		}
	})
	t.Setenv("CONTEXT_DEV_API_KEY", "fake")
	raw, _ := invoke(t, a, 0, "search", "query", "--anonymous", "--agent", "--max-chars", "4")
	response := decode(t, raw)
	meta := obj(response["meta"])
	if meta["credits_used"] != float64(2) || meta["truncated"] != true || meta["next_cursor"] != "cursor1" || !strings.Contains(raw, "été日") || !strings.Contains(raw, "https://example.com/") {
		t.Error(raw)
	}
	raw, _ = invoke(t, a, 0, "search", "query", "--anonymous", "--jsonl", "--select", "title")
	if strings.TrimSpace(raw) != `{"title":"An example"}` {
		t.Error(raw)
	}
	raw, _ = invoke(t, a, 0, "search", "query", "--anonymous", "--urls")
	if raw != "https://example.com/\n" {
		t.Error(raw)
	}
	raw, _ = invoke(t, a, 0, "scrape", "example.com")
	if raw != "# Heading\n" {
		t.Error(raw)
	}
	raw, stderr := invoke(t, a, 5, "scrape", "example.com", "--format", "markdown,images", "--agent")
	if !strings.Contains(raw, "# Heading") || !strings.Contains(raw, "TIMEOUT") || !strings.Contains(stderr, "PARTIAL_RESULT") {
		t.Error(raw, stderr)
	}
	raw, _ = invoke(t, a, 0, "enrich", "jane@example.com", "--json")
	if obj(decode(t, raw)["data"])["status"] != "not_found" {
		t.Error(raw)
	}
	raw, _ = invoke(t, a, 0, "usage")
	if !strings.Contains(raw, "350 credits remaining") || strings.Contains(raw, "<nil>") {
		t.Error(raw)
	}
	raw, _ = invoke(t, a, 0, "usage", "history", "--by", "endpoint")
	if !strings.Contains(raw, "/search") || !strings.Contains(raw, "45 credits") {
		t.Error(raw)
	}
	if count.Load() != 8 {
		t.Error("duplicated request")
	}
}

func TestRateLimitLoginHint(t *testing.T) {
	isolate(t)
	var calls atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		code := "RATE_LIMITED"
		if r.URL.Path == "/v1/web/scrape" && r.Header.Get("Authorization") == "" {
			code = "KEYLESS_LIMIT_REACHED"
		}
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprintf(w, `{"error_code":%q,"message":"Window full.","request_id":"req-test"}`, code)
	})
	check := func(want string, args ...string) {
		t.Helper()
		before := calls.Load()
		out, stderr := invoke(t, a, 4, append(args, "--agent")...)
		f := obj(decode(t, stderr)["error"])
		if out != "" || calls.Load() != before+1 {
			t.Error(args, out, calls.Load()-before)
		}
		if f["code"] != "RATE_LIMITED" || stringVal(f["next_command"]) != want ||
			f["retry_after"] != "30" || f["request_id"] != "req-test" {
			t.Error(args, stderr)
		}
		if args[0] == "scrape" && (want != "" || slices.Contains(args, "--anonymous")) {
			details := obj(f["error_data"])
			if f["retryable"] != false || f["api_error_code"] != "KEYLESS_LIMIT_REACHED" || details["should_retry"] != false ||
				details["retry_after_seconds"] != float64(30) || details["shared_across"] == nil || !strings.Contains(stringVal(f["message"]), "00:00 UTC") {
				t.Error(args, stderr)
			}
		} else if f["retryable"] != true || !strings.Contains(stringVal(f["message"]), "Window full.") {
			t.Error(args, stderr)
		}
	}
	check("context-dev login", "search", "query")
	check("context-dev login", "scrape", "example.com")
	check("", "scrape", "example.com", "--anonymous")
	check("", "search", "query", "--anonymous")
	clientID := a.clientID
	a.clientID = ""
	check("", "search", "query")
	a.clientID = clientID
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	check("", "search", "query")
	t.Setenv("CONTEXT_DEV_API_KEY", "")
	a.auth = &fakeVault{}
	a.auth.save("default", session{Source: "oauth", Token: "fixture", Scope: "data:execute", Expires: a.now().Add(time.Hour)})
	marker, _ := statePath("profiles", "default")
	writeTestFile(t, marker, "")
	check("", "scrape", "example.com")
}

func TestAPIErrorAndNoRedirect(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fake-secret")
	for status, want := range map[int]int{302: 1, 400: 2, 401: 3, 402: 4, 403: 3, 429: 4, 500: 1} {
		var runs atomic.Int32
		a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
			runs.Add(1)
			w.Header().Set("Location", "/should-not-follow")
			w.Header().Set("Retry-After", "15")
			w.WriteHeader(status)
			fmt.Fprint(w, `{"message":"contains fake-secret","request_id":"id"}`)
		})
		stdout, stderr := invoke(t, a, want, "search", "query", "--agent")
		if stdout != "" || strings.Contains(stderr, "fake-secret") || runs.Load() != 1 {
			t.Error(status, stdout, stderr, runs.Load())
		}
		f := obj(decode(t, stderr)["error"])
		if f["request_id"] != "id" || status == 429 && f["retry_after"] != "15" {
			t.Error(f)
		}
		if status == 402 && (f["code"] != "CREDITS_EXHAUSTED" || f["next_command"] != "context-dev usage") {
			t.Error(f)
		}
	}
}
func TestBinaryOutput(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fake")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"screenshot":{"success":true,"data":"data:image/png;base64,AAEC"},"bytes":{"success":true,"data":{"base64":"AAEC"}}}`)
	})
	a.terminal = true
	for _, kind := range []string{"bytes", "screenshot"} {
		f := filepath.Join(dir, kind)
		invoke(t, a, 2, "scrape", "example.com", "-f", kind, "--agent")
		invoke(t, a, 2, "scrape", "example.com", "-f", kind, "--max-chars", "1", "-o", f)
		invoke(t, a, 2, "scrape", "example.com", "-f", kind)
		invoke(t, a, 0, "scrape", "example.com", "-f", kind, "-o", f)
		invoke(t, a, 1, "scrape", "example.com", "-f", kind, "-o", f)
		b, e := os.ReadFile(f)
		if e != nil || !slices.Equal(b, []byte{0, 1, 2}) {
			t.Error(e, b)
		}
	}
}
func TestPartialFileAndPrivateParams(t *testing.T) {
	dir := isolate(t)
	a := testApp(t, nil)
	invoke(t, a, 2, "enrich", "--params", `{"social_urls":["https://example.com/?token=abc"]}`, "--dry-run")
	invoke(t, a, 3, "scrape", "example.com", "--params", `{"maxAgeMs":0}`)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a = testApp(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"screenshot":{"success":false,"message":"timeout"},"markdown":{"success":true,"data":"kept"}}`)
	})
	f := filepath.Join(dir, "result")
	invoke(t, a, 5, "scrape", "example.com", "--full-page", "-o", f)
	if exists(f) {
		t.Fatal("empty failed output left on disk")
	}
	invoke(t, a, 5, "scrape", "example.com", "-f", "markdown,screenshot", "--json", "-o", f)
	if obj(decode(t, textFile(t, f))["data"])["markdown"] != "kept" {
		t.Fatal("partial data lost")
	}
}
func TestLegacyAndDiscovery(t *testing.T) {
	dir := isolate(t)
	a := testApp(t, nil)
	legacy := filepath.Join(dir, ".config", "context-dev", "config.json")
	if e := atomicWrite(legacy, []byte("{}"), 0600); e != nil {
		t.Fatal(e)
	}
	invoke(t, a, 2, "search", "do not disclose")
	invoke(t, a, 2, "search", "do not disclose", "--data-source", "local")
	for _, name := range []string{"scrape", "search", "enrich", "usage", "usage history"} {
		raw, _ := invoke(t, a, 0, append([]string{"schema"}, strings.Fields(name)...)...)
		if obj(decode(t, raw)["operation"])["path"] == nil {
			t.Fatal(name)
		}
	}
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		raw, _ := invoke(t, a, 0, "completion", shell)
		if len(raw) < 50 {
			t.Fatal(shell)
		}
	}
	a.in = io.NopCloser(strings.NewReader("example.com\nsecond.example.com"))
	invoke(t, a, 2, "scrape", "-", "--dry-run")
}

func TestTruncatedExtractionWarning(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"json":{"requested":true,"success":true,"data":{"title":"Example"},"isTruncated":true}}`)
	})
	args := []string{"scrape", "example.com", "--schema", `{"type":"object","properties":{"title":{"type":"string"}}}`}
	for _, mode := range []string{"--agent", "--json", "--jsonl"} {
		out, stderr := invoke(t, a, 0, append(args, mode, "--select", "json.title")...)
		line := decode(t, out)
		var meta object
		if mode == "--jsonl" {
			meta = obj(decode(t, stderr)["meta"])
		} else {
			meta = obj(line["meta"])
			line = obj(line["data"])
		}
		if meta["extraction_truncated"] != true || meta["truncated"] != false || line["json.title"] != "Example" {
			t.Fatal(mode, meta, line)
		}
	}
	out, stderr := invoke(t, a, 0, args...)
	if decode(t, out)["title"] != "Example" || !strings.Contains(stderr, "values may be missing") || strings.Contains(stderr, "--max-chars") {
		t.Fatal(out, stderr)
	}
	out, _ = invoke(t, a, 0, append(args, "--agent", "--max-chars", "2")...)
	meta := obj(decode(t, out)["meta"])
	if meta["truncated"] != true || meta["extraction_truncated"] != true {
		t.Fatal(out)
	}
}

func TestNullableUsageLimits(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"credits_remaining":0,"plan":{"name":"Custom","requests_per_minute":null,"concurrent_requests":null},"auto_topup":{"enabled":true,"monthly_budget_credits":null,"credits_used_this_period":0}}`)
	})
	out, _ := invoke(t, a, 0, "usage")
	for _, value := range []string{"unlimited requests/min", "unlimited concurrent", "no monthly budget set", "0 credits remaining"} {
		if !strings.Contains(out, value) || strings.Contains(out, "<nil>") {
			t.Fatalf("expected %q in %s", value, out)
		}
	}
	out, _ = invoke(t, a, 0, "usage", "--agent")
	if obj(obj(decode(t, out)["data"])["plan"])["requests_per_minute"] != nil {
		t.Fatal("lost null in machine output")
	}
}

func TestKeylessPartialScrape(t *testing.T) {
	isolate(t)
	var calls atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		var p object
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil || p["allowPartialFormats"] != true ||
			obj(p["formats"])["screenshot"] != true || r.Header.Get("Authorization") != "" {
			t.Error(p, err)
		}
		fmt.Fprint(w, `{"markdown":{"success":true,"data":"Useful page"},"screenshot":{"success":false,"error_code":"KEYLESS_OPTION_REQUIRES_KEY","message":"Sign in."},"isPartial":true}`)
	})
	for _, flags := range [][]string{{"--agent"}, {"--json", "--anonymous", "--allow-partial-formats", "--max-credits", "0"}} {
		out, stderr := invoke(t, a, 5, append([]string{"scrape", "example.com", "--format", "markdown,screenshot"}, flags...)...)
		result := decode(t, out)
		meta := obj(result["meta"])
		if obj(result["data"])["markdown"] != "Useful page" || meta["partial"] != true ||
			obj(obj(meta["errors"])["screenshot"])["code"] != "KEYLESS_OPTION_REQUIRES_KEY" || !strings.Contains(stderr, "PARTIAL_RESULT") {
			t.Error(out, stderr)
		}
	}
	invoke(t, a, 3, "scrape", "example.com", "--format", "markdown,screenshot", "--json")
	invoke(t, a, 3, "scrape", "example.com", "--format", "screenshot", "--allow-partial-formats", "--json")
	invoke(t, a, 3, "scrape", "example.com", "--format", "markdown,images", "--agent", "--allow-partial-formats=false")
	invoke(t, a, 3, "scrape", "example.com", "--format", "markdown,images", "--agent", "--params", `{"allowPartialFormats":false}`)
	invoke(t, a, 2, "scrape", "example.com", "--format", "markdown,images", "--agent", "--allow-partial-formats", "--params", `{"allowPartialFormats":false}`)
	invoke(t, a, 3, "scrape", "example.com", "--format", "markdown,images", "--agent", "--max-age", "0")
	t.Setenv("CONTEXT_DEV_API_KEY", "signed")
	invoke(t, a, 2, "scrape", "example.com", "--format", "markdown,screenshot", "--agent")
	if calls.Load() != 2 {
		t.Error(calls.Load())
	}
}
