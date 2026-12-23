package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	testDelivery = "whd_aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	testRequest  = "3f1c2a6e-8b4d-4c1e-9f0a-2d7b5e6c8a91"
	testProfile  = "prof_bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
)

// Keep the entire route table reachable through the curated public grammar.
// The expected HTTP method, target and response shape are independent of the
// projector. A changed server contract must break this test before release.
func TestWorkflowRoutes(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	key, report := filepath.Join(dir, "rotate.key"), filepath.Join(dir, "report.pdf")
	writeTestFile(t, report, "%PDF raw bytes")
	const page = `{"data":[{"id":"row_1"}],"has_more":false}`
	const single = `{"id":"row_1"}`
	seen := map[string]bool{}
	for _, tc := range []struct{ name, command, endpoint, response string }{
		{"search", "search fixture", "POST /search", `{"results":[]}`},
		{"scrape", "scrape example.com", "POST /web/scrape", `{"markdown":{"success":true,"data":"page"}}`},
		{"enrich", "enrich jane@example.com", "POST /people/enrich", `{"match":{"name":"Jane"}}`},
		{"usage", "usage", "GET /org/usage", `{"credits_remaining":0}`},
		{"history", "usage history", "GET /org/usage/history", page},
		{"map", "map example.com --search docs --limit 3 --subdomains --tag one,two", "GET /web/urls", `{"urls":[{"url":"https://example.com/a"}]}`},
		{"answer", "answer question --site example.com", "POST /web/answers", `{"json_content":{"result":"Here"},"sources":["https://example.com"]}`},
		{"brand", "brand ACME --by ticker", "POST /brand", `{"brand":{"name":"ACME"}}`},
		{"crawl", "crawl example.com --max-depth 0", "POST /web/crawl", `{"results":[{"markdown":"hello","metadata":{"url":"https://example.com","success":true}}]}`},
		{"parse", "parse FILE --pages 2-3 --ocr --tag one,two", "POST /parse", `{"success":true,"markdown":"text","type":"pdf"}`},
		{"batches", "batches --status running --tag one,two", "GET /batch/list", page},
		{"batchGet", "batches get batch_1", "GET /batch/batch_1", single},
		{"batchResults", "batches results batch_1", "GET /batch/batch_1/results", page},
		{"batchSubmit", "batches submit - --yes --idempotency-key once", "POST /batch/submit", single},
		{"batchCancel", "batches cancel batch_1 --yes", "POST /batch/batch_1/cancel", single},
		{"batchDelete", "batches delete batch_1 --yes", "DELETE /batch/batch_1", single},
		{"monitors", "monitors --status active", "GET /monitors", page},
		{"monitorGet", "monitors get mon_1", "GET /monitors/mon_1", single},
		{"monitorCreate", "monitors create example.com --every 6h --yes", "POST /monitors", single},
		{"monitorUpdate", "monitors update mon_1 --status paused --yes", "PATCH /monitors/mon_1", single},
		{"monitorDelete", "monitors delete mon_1 --yes", "DELETE /monitors/mon_1", single},
		{"monitorRun", "monitors run mon_1 --yes", "POST /monitors/mon_1/run", `{"run_id":"run_1","queued":true}`},
		{"allRuns", "monitors runs --status failed", "GET /monitors/runs", page},
		{"monitorRuns", "monitors runs mon_1", "GET /monitors/mon_1/runs", page},
		{"monitorRunGet", "monitors runs mon_1 run_1", "GET /monitors/mon_1/runs/run_1", single},
		{"allChanges", "monitors changes --since 7d --type page", "GET /monitors/changes", page},
		{"monitorChanges", "monitors changes mon_1 --since 24h", "GET /monitors/mon_1/changes", page},
		{"monitorChange", "monitors change chg_1", "GET /monitors/changes/chg_1", single},
		{"monitorUsage", "monitors usage --since 7d", "GET /monitors/credit-usage", page},
		{"monitorLimits", "monitors limits", "GET /monitors/limits", `{"monitors_used":0}`},
		{"monitorRotate", "monitors rotate-secret mon_1 --yes -o KEY", "POST /monitors/mon_1/webhook/rotate-secret", `{"id":"mon_1","webhook":{"url":"https://example.org/hidden","secret":"hidden"}}`},
		{"logs", "logs --errors --path /web/scrape --since 1h --tag one,two", "GET /org/logs", page},
		{"logGet", "logs get " + testRequest, "GET /org/logs/" + testRequest, `{"data":{"path":"/search","input":{"token":"hidden"},"response":"hidden"}}`},
		{"webhooks", "webhooks --batch batch_1 --status failed", "POST /webhooks/deliveries", page},
		{"webhookGet", "webhooks get " + testDelivery, "GET /webhooks/deliveries/" + testDelivery, `{"id":"delivery","url":"https://example.com/hidden","last_attempt":{"url":"https://example.com/hidden"}}`},
		{"webhookAttempts", "webhooks attempts " + testDelivery, "GET /webhooks/deliveries/" + testDelivery + "/attempts", page},
		{"webhookRetry", "webhooks retry " + testDelivery + " --force --idempotency-key once --yes", "POST /webhooks/deliveries/" + testDelivery + "/retry", single},
		{"profiles", "browser profiles", "GET /org/browser/profiles", page},
		{"feedback", "feedback issue --category bug --request-id " + testRequest + " --yes", "POST /feedback", `{"feedback_id":"fb_1"}`},
	} {
		if seen[tc.name] {
			t.Fatal("duplicate route", tc.name)
		}
		seen[tc.name] = true
		t.Run(tc.name, func(t *testing.T) {
			var calls atomic.Int32
			a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if got := r.Method + " " + strings.TrimPrefix(r.URL.Path, "/v1"); got != tc.endpoint || r.Header.Get("Authorization") != "Bearer fixture" {
					t.Errorf("unexpected request %s", got)
				}
				if (r.Header.Get("Idempotency-Key") == "once") != strings.Contains(tc.command, "--idempotency-key") {
					t.Error("wrong idempotency header")
				}
				b, _ := io.ReadAll(r.Body)
				var body object
				if tc.name == "parse" {
					q := r.URL.Query()
					if string(b) != "%PDF raw bytes" || r.Header.Get("Content-Type") != "application/octet-stream" ||
						q.Get("extension") != "pdf" || q.Get("ocr") != "true" || q.Get("pdf[start]") != "2" || q.Get("pdf[end]") != "3" {
						t.Errorf("wrong upload %q %v", b, q)
					}
				} else if len(b) > 0 && (r.Method == "GET" || r.Method == "DELETE" || json.Unmarshal(b, &body) != nil) {
					t.Errorf("unexpected body %q", b)
				}
				q := r.URL.Query()
				if strings.Contains(tc.command, "one,two") && q.Get("tags") != "one,two" {
					t.Error(q)
				}
				switch tc.name {
				case "map":
					if q.Get("domain") != "example.com" || q.Get("maxLinks") != "3" || q.Get("includeSubdomains") != "true" || q.Get("search") != "docs" {
						t.Error(q)
					}
				case "logs":
					if q.Get("from") != "2026-12-16T23:00:00Z" || q.Get("errors_only") != "true" || q.Get("path") != "/web/scrape" {
						t.Error(q)
					}
				case "answer":
					if body["mode"] != "fast" || body["task"] != "question" || obj(body["controls"])["sources"] == nil {
						t.Error(body)
					}
				case "crawl":
					if body["maxPages"] != float64(10) || body["maxDepth"] != float64(0) {
						t.Error(body)
					}
				case "webhooks":
					if body["type"] != "batch" || body["batch_id"] != "batch_1" {
						t.Error(body)
					}
				case "monitorCreate":
					if obj(body["schedule"])["frequency"] != float64(6) || obj(body["target"])["url"] != "https://example.com" {
						t.Error(body)
					}
					w.WriteHeader(201)
				case "webhookRetry":
					if body["force"] != true {
						t.Error(body)
					}
					w.WriteHeader(202)
				}
				fmt.Fprint(w, tc.response)
			})
			a.in = strings.NewReader("example.com\nexample.org\n")
			args := strings.Fields(tc.command)
			for i, s := range args {
				switch s {
				case "KEY":
					args[i] = key
				case "FILE":
					args[i] = report
				}
			}
			out, err := invoke(t, a, 0, append(args, "--agent")...)
			if calls.Load() != 1 || strings.Contains(out+err, "hidden") || decode(t, out)["data"] == nil {
				t.Fatal(calls.Load(), out, err)
			}
		})
	}
	for name := range routes {
		if !seen[name] {
			t.Error("untested route", name)
		}
	}
	b, e := os.ReadFile(key)
	if e != nil || string(b) != "hidden\n" {
		t.Fatal("missing signing secret", e)
	}
}
func TestWorkflowMCP(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v1/search" || r.URL.Path == "/v1/web/scrape" {
			var p object
			if json.NewDecoder(r.Body).Decode(&p) != nil || obj(p["swarm"])["id"] != "team" {
				t.Error("missing swarm", p)
			}
			if r.URL.Path == "/v1/search" {
				fmt.Fprint(w, `{"results":[],"swarm":{"id":"team","exhausted":true}}`)
				return
			}
			if obj(p["swarm"])["once"] != true {
				t.Error("missing once", p)
			}
			w.WriteHeader(http.StatusAlreadyReported)
			fmt.Fprint(w, `{"swarm":{"id":"team","status":"already_scraped","reused":true,"credits_saved":1}}`)
			return
		}
		if r.URL.Path != "/v1/web/urls" || r.URL.Query().Get("domain") != "example.com" {
			t.Error(r.URL)
		}
		fmt.Fprint(w, `{"urls":[{"url":"https://example.com/support"}]}`)
	})
	a.opts = options{timeout: time.Second, budgetSet: true, maxCredits: 1}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	c, s := mcp.NewInMemoryTransports()
	server, err := a.server().Connect(ctx, s, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()
	client, err := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "1"}, nil).Connect(ctx, c, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer client.Close()
	tools, err := client.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, tool := range tools.Tools {
		got = append(got, tool.Name)
	}
	slices.Sort(got)
	if strings.Join(got, " ") != "answer brand crawl enrich map scrape search" {
		t.Fatal(got)
	}
	guide, err := client.ReadResource(ctx, &mcp.ReadResourceParams{URI: "context-dev://guide"})
	if err != nil || len(guide.Contents) != 1 || !strings.Contains(guide.Contents[0].Text, "context-dev search") {
		t.Fatal("guide unavailable", err)
	}
	for _, tc := range []struct {
		name string
		args object
		want string
	}{
		{"search", object{"query": "robots", "swarm": object{"id": "team"}}, "exhausted"},
		{"scrape", object{"url": "example.com", "swarm": object{"id": "team", "once": true}}, "already_scraped"},
	} {
		r, err := client.CallTool(ctx, &mcp.CallToolParams{Name: tc.name, Arguments: tc.args})
		if err != nil || r.IsError || !strings.Contains(r.Content[0].(*mcp.TextContent).Text, tc.want) {
			t.Fatal(tc.name, r, err)
		}
	}
	r, err := client.CallTool(ctx, &mcp.CallToolParams{Name: "map", Arguments: object{"domain": "example.com"}})
	if err != nil || r.IsError || !strings.Contains(r.Content[0].(*mcp.TextContent).Text, "/support") {
		t.Fatal(r, err)
	}
	r, err = client.CallTool(ctx, &mcp.CallToolParams{Name: "crawl", Arguments: object{"url": "example.com"}})
	if err != nil || !r.IsError || !strings.Contains(r.Content[0].(*mcp.TextContent).Text, "CREDIT_LIMIT") {
		t.Fatal(r, err)
	}
}

func TestBatchWaitAndCollect(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	var calls atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		switch calls.Add(1) {
		case 1:
			fmt.Fprint(w, `{"id":"batch_1","status":"running"}`)
		case 2:
			fmt.Fprint(w, `{"id":"batch_1","status":"completed"}`)
		case 3:
			fmt.Fprint(w, `{"data":[{"url":"https://example.com","status":"ok"}],"has_more":true,"next_cursor":"1:25"}`)
		case 4:
			if !strings.HasSuffix(r.URL.Path, "/results") || r.URL.Query().Get("cursor") != "1:25" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"data":[{"url":"https://example.org","status":"error"}],"has_more":false}`)
		default:
			t.Error("request repeated")
		}
	})
	a.pollInterval = time.Millisecond
	out, err := invoke(t, a, 5, "batches", "results", "batch_1", "--wait", "--all", "--agent")
	if calls.Load() != 4 || bytes.Count([]byte(out), []byte("\n")) != 2 || !strings.Contains(err, "PARTIAL_RESULT") {
		t.Fatal(calls.Load(), out, err)
	}
}

func TestWorkflowGuardrails(t *testing.T) {
	dir := isolate(t)
	a := testApp(t, nil)
	for _, cmd := range []string{
		"batches delete batch_1", "batches cancel batch_1", "batches submit -", "monitors create example.com --every 6h", "monitors delete mon_1",
		"monitors run mon_1", "monitors update mon_1 --status paused", "feedback test --url example.com", "webhooks retry " + testDelivery + " --force",
	} {
		a.in = strings.NewReader("example.com\n")
		_, err := invoke(t, a, 2, append(strings.Fields(cmd), "--agent")...)
		if !strings.Contains(err, "--yes") {
			t.Errorf("%s: %s", cmd, err)
		}
	}
	for _, cmd := range []string{
		"batches get ../submit", "batches get list", "monitors runs mon_1 ../changes", "monitors get limits", "monitors runs mon_1 r --limit 1", "monitors create example.com",
		"monitors create example.com --every 9m", "monitors create example.com --every 366d", "monitors create example.com --every 1000000000000000h",
		"monitors create example.com --every 1d --type extract", "monitors create example.com --every 2h --detect semantic", "monitors update mon_1",
		"monitors changes mon_1 --type page", "monitors changes --follow --cursor x", "logs --follow --page 2", "logs --follow --json", "logs get a",
		"webhooks", "webhooks --batch batch_1 --type monitor", "webhooks attempts not-a-delivery", "webhooks retry " + testDelivery + " --idempotency-key=",
		"feedback test", "feedback test --url http://localhost", "browser profiles --limit 0", "map http://localhost", "map example.org --sitemap example.com",
		"crawl example.com --max-pages 501", "answer question --mode unknown", "scrape example.com --browser-profile abc", "scrape http://example.com --browser-profile " + testProfile,
		"scrape --stdin --browser-profile " + testProfile, "scrape example.com --browser-profile " + testProfile + " --zdr",
		"scrape example.com --params {\"sharedParams\":{\"profile\":{\"type\":\"new\"}}}", "brand test --by unsupported", "crawl example.com --max-credits -1",
	} {
		invoke(t, a, 2, append(strings.Fields(cmd), "--dry-run")...)
	}
	for _, tc := range []struct {
		cmd     string
		credits int
	}{
		{"answer q", 10}, {"answer q --mode ultra", 100}, {"crawl example.com", 10}, {"crawl example.com --max-pages 3", 3}, {"brand example.com", 10},
		{"map example.com", 1}, {"map example.com --search webhooks", 2}, {"search x --index people --limit 11", 20},
		{"scrape --stdin", 2}, {"batches submit -", 2}, {"batches submit - --format markdown,product", 4}, {"monitors run mon_1", 10},
	} {
		args := append(strings.Fields(tc.cmd), "--max-credits", "0", "--agent")
		a.in = strings.NewReader("example.com\nexample.org\n")
		raw, _ := invoke(t, a, 0, append(args, "--dry-run")...)
		p := decode(t, raw)
		if p["estimated_credits"] != float64(tc.credits) || p["within_budget"] != false {
			t.Error(tc.cmd, raw)
		}
		t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
		a.in = strings.NewReader("example.com\nexample.org\n")
		_, err := invoke(t, a, 4, args...)
		if !strings.Contains(err, "CREDIT_LIMIT") {
			t.Error(tc.cmd, err)
		}
	}
	for _, cmd := range []string{"monitors create example.com --every 1h", "scrape example.com --params {\"sharedParams\":{\"parsers\":{\"pdf\":{\"ocr\":\"auto\"}}}}"} {
		_, err := invoke(t, a, 4, append(strings.Fields(cmd), "--max-credits", "100", "--agent")...)
		if !strings.Contains(err, "UNBOUNDED_COST") {
			t.Fatal(err)
		}
	}
	a.in = strings.NewReader("example.com\n127.0.0.1\n")
	invoke(t, a, 2, "scrape", "--stdin", "--agent")
	key := filepath.Join(dir, "key")
	writeTestFile(t, key, "keep")
	invoke(t, a, 1, "monitors", "rotate-secret", "mon_1", "--yes", "-o", key)
	invoke(t, a, 2, "monitors", "rotate-secret", "mon_1", "--yes")
	if textFile(t, key) != "keep" {
		t.Fatal("overwrote existing key")
	}
}

func TestWorkflowPermissions(t *testing.T) {
	isolate(t)
	const existing = "data:execute profile logs:read batches:write monitors:read"
	if s := (requestedAccess{monitors: "write"}).scopes(existing); s != "data:execute profile logs:read batches:write monitors:write" {
		t.Error(s)
	}
	if s := (requestedAccess{batches: "read"}).scopes(existing); s != "data:execute profile logs:read batches:read monitors:read" {
		t.Error(s)
	}
	if s := (requestedAccess{}).scopes(existing); s != "data:execute profile" {
		t.Error(s)
	}
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/batch/list":
			fmt.Fprint(w, `{"data":[]}`)
		case "/v1/webhooks/deliveries/" + testDelivery + "/retry":
			w.WriteHeader(403)
			fmt.Fprint(w, `{"required_permission":"monitors:write","request_id":"req-1"}`)
		case "/v1/web/scrape":
			var p object
			if json.NewDecoder(r.Body).Decode(&p) != nil || r.Header.Get("Authorization") != "Bearer fixture" || obj(obj(p["sharedParams"])["profile"])["profileId"] != testProfile {
				t.Error("wrong session")
			}
			fmt.Fprint(w, `{"markdown":{"success":true,"data":"hello"}}`)
		default:
			t.Error(r.URL)
		}
	})
	a.auth = &fakeVault{}
	a.auth.save("work", session{Source: "oauth", ClientID: a.clientID, Scope: existing, Token: "login", Expires: a.now().Add(time.Hour)})
	marker, _ := statePath("profiles", "work")
	writeTestFile(t, marker, "")
	invoke(t, a, 0, "batches", "--profile", "work")
	for _, tc := range []struct{ cmd, next string }{
		{"batches", "context-dev login --batches read"}, {"monitors run mon_1 --yes --profile work", "context-dev login --monitors write --profile work"},
		{"webhooks retry " + testDelivery + " --yes --profile work", "context-dev login --monitors write --profile work"},
		{"webhooks --type monitor", "context-dev login --monitors read"}, {"logs", "context-dev login --usage"},
		{"browser profiles --profile work", "context-dev whoami"}, {"scrape example.com --browser-profile " + testProfile, "context-dev whoami"},
	} {
		_, err := invoke(t, a, 3, append(strings.Fields(tc.cmd), "--agent")...)
		f := obj(decode(t, err)["error"])
		if f["next_command"] != tc.next || f["retryable"] != false {
			t.Error(tc.cmd, err)
		}
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	invoke(t, a, 0, "scrape", "example.com", "--browser-profile", testProfile)
	invoke(t, a, 2, "login", "--monitors", "admin")
}

func TestInterruptedPipelinesKeepCompletedItems(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	for _, flag := range []string{"--json", "--agent", "--jsonl"} {
		var calls atomic.Int32
		a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
			if calls.Add(1) == 1 {
				fmt.Fprint(w, `{"markdown":{"success":true,"data":"kept"}}`)
				return
			}
			w.Header().Set("Retry-After", "20")
			w.WriteHeader(429)
		})
		a.in = strings.NewReader("example.org\nexample.com\nexample.net\n")
		out, stderr := invoke(t, a, 4, "scrape", "--stdin", flag)
		v := decode(t, out)
		if flag != "--jsonl" && obj(v["meta"])["partial"] != true {
			t.Fatal(out)
		}
		if calls.Load() != 2 || !strings.Contains(out, "kept") || obj(decode(t, stderr)["error"])["retryable"] != true {
			t.Fatal(out, stderr)
		}
	}
}

func TestBatchResumeAndCursorSafety(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/results") {
			w.WriteHeader(409)
			fmt.Fprint(w, `{"error_code":"BATCH_NOT_COMPLETED","request_id":"id"}`)
			return
		}
		fmt.Fprint(w, `{"status":"running"}`)
	})
	for _, flags := range [][]string{{}, {"--wait", "--timeout", "30ms"}} {
		_, err := invoke(t, a, 1, append([]string{"batches", "results", "b_1", "--cursor", "2:5", "--all", "--agent"}, flags...)...)
		f := obj(decode(t, err)["error"])
		if f["next_command"] != "context-dev batches results b_1 --wait --cursor 2:5 --all --jsonl" || f["retryable"] != true {
			t.Fatal(err)
		}
	}
	var calls atomic.Int32
	a = testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if calls.Add(1) > 2 {
			w.WriteHeader(500)
			return
		}
		fmt.Fprint(w, `{"data":[],"has_more":true,"next_cursor":"0:12"}`)
	})
	_, err := invoke(t, a, 1, "batches", "results", "b_1", "--all", "--agent")
	if calls.Load() != 2 || !strings.Contains(err, "next_cursor") {
		t.Fatal(err)
	}
}

func TestFollowOverlappingPages(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	for _, cmd := range []string{"logs --errors", "monitors changes", "monitors changes mon_1"} {
		t.Run(cmd, func(t *testing.T) {
			from, to, key, stamp := "since", "until", "id", "detected_at"
			if strings.HasPrefix(cmd, "logs") {
				from, to, key, stamp = "from", "to", "request_id", "timestamp"
			}
			var calls atomic.Int32
			a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()
				if q.Get(from) == "" || q.Get(to) == "" {
					t.Errorf("missing frozen dates %v", q)
				}
				row := func(id string) object { return object{key: id, stamp: "2026-12-16T23:59:59Z"} }
				switch calls.Add(1) {
				case 1:
					json.NewEncoder(w).Encode(object{"data": []object{row("a")}})
				case 2:
					json.NewEncoder(w).Encode(object{"data": []object{row("b"), row("a")}, "has_more": true, "next_cursor": "opaque"})
				case 3:
					if q.Get("page") != "2" && q.Get("cursor") != "opaque" {
						t.Errorf("lost pagination %v", q)
					}
					json.NewEncoder(w).Encode(object{"data": []object{row("c")}})
				default:
					w.WriteHeader(429)
				}
			})
			a.pollInterval = time.Millisecond
			out, _ := invoke(t, a, 4, append(strings.Fields(cmd), "--follow", "--since", "1h", "--agent")...)
			if len(strings.Split(strings.TrimSpace(out), "\n")) != 3 || calls.Load() != 4 {
				t.Fatal(out)
			}
		})
	}
}

func TestPrivateWorkflowOutput(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/batch/submit":
			fmt.Fprint(w, `{"id":"batch_1","webhook_secret":"hidden"}`)
		case "/v1/batch/batch_1":
			fmt.Fprint(w, `{"id":"batch_1","results":{"files":[{"url":"https://example.com/hidden","bytes":18}]}}`)
		case "/v1/org/logs/" + testRequest:
			fmt.Fprint(w, `{"data":{"input":{"q":"kept","headers":{"x-key":"hidden"},"customProxy":{"password":"hidden"},"webhook":{"url":"https://example.com/hidden"}},"response":{"apiKey":"hidden","refreshToken":"hidden","webhook_secret":"hidden"}}}`)
		default:
			t.Error(r.URL)
		}
	})
	secret := filepath.Join(dir, "signing.key")
	for _, args := range [][]string{
		{"batches", "submit", "-", "--webhook", "https://example.com/hidden", "--dry-run"},
		{"batches", "submit", "-", "--webhook", "https://example.com/hidden", "--secret-output", secret, "--yes"},
		{"batches", "get", "batch_1"}, {"logs", "get", testRequest, "--include-body"},
	} {
		a.in = strings.NewReader("example.org\n")
		out, err := invoke(t, a, 0, append(args, "--agent")...)
		if strings.Contains(out+err, "hidden") || args[0] == "logs" && !strings.Contains(out, "kept") {
			t.Fatal(out, err)
		}
	}
	if textFile(t, secret) != "hidden\n" {
		t.Fatal("secret not saved")
	}
}

func TestSetupRefreshOnlyUpdatesManagedFiles(t *testing.T) {
	home := isolate(t)
	a := testApp(t, nil)
	rule := filepath.Join(home, ".codex", "AGENTS.md")
	writeTestFile(t, rule, "Personal instructions\n")
	invoke(t, a, 0, "setup", "--client", "codex,claude-code", "--yes")
	m, err := readState()
	if err != nil {
		t.Fatal(err)
	}
	for k, e := range m {
		if e.Client != "codex" {
			continue
		}
		if e.Kind == "skill" {
			writeTestFile(t, e.Path, "older skill")
			e.Hash = digest([]byte("older skill"))
		} else if e.Kind == "rule" {
			e.Block = "older block\n"
			writeTestFile(t, e.Path, "Personal instructions\n"+e.Block)
		}
		m[k] = e
	}
	if err = applyChanges(nil, m); err != nil {
		t.Fatal(err)
	}
	deleted := filepath.Join(home, ".claude", "skills", "context-web", "SKILL.md")
	if err = os.Remove(deleted); err != nil {
		t.Fatal(err)
	}
	invoke(t, a, 0, "setup", "refresh", "--dry-run")
	if !strings.Contains(textFile(t, rule), "older block") {
		t.Fatal("dry run changed instructions")
	}
	out, _ := invoke(t, a, 0, "setup", "refresh", "--yes", "--agent")
	if decode(t, out)["changed"] != float64(2) || !strings.Contains(textFile(t, rule), "context-dev map") || exists(deleted) {
		t.Fatal(out, textFile(t, rule))
	}
	out, _ = invoke(t, a, 0, "setup", "refresh", "--yes", "--agent")
	if decode(t, out)["changed"] != float64(0) {
		t.Fatal(out)
	}
	writeTestFile(t, rule, "hand-edited")
	invoke(t, a, 1, "setup", "refresh", "--yes")
	if textFile(t, rule) != "hand-edited" {
		t.Fatal("lost custom instructions")
	}
}

func TestResearchAndAccountRendering(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v1/web/answers":
			fmt.Fprint(w, `{"json_content":{"result":"Answer text"},"sources":["https://example.org/a"]}`)
		case "/v1/brand":
			fmt.Fprint(w, `{"brand":{"name":"Example","domain":"example.org","logo":{"light":{"url":"https://example.org/logo"}},"colors":{"primary":"#aabbcc"},"fonts":[{"family":"Example Sans"}]}}`)
		case "/v1/web/urls":
			fmt.Fprint(w, `{"urls":[{"url":"https://example.org/a"}]}`)
		case "/v1/web/crawl":
			fmt.Fprint(w, `{"results":[{"markdown":"OK","metadata":{"url":"https://example.org/a","success":true}},{"metadata":{"success":false,"url":"https://example.org/b","error_code":"TIMEOUT"}}]}`)
		case "/v1/monitors/credit-usage":
			fmt.Fprint(w, `{"data":[{"monitor_id":"mon_1","name":"Pricing","runs":2,"credits":5}],"total_credits":5}`)
		default:
			t.Error(r.URL)
		}
	})
	for _, tc := range []struct {
		cmd      string
		status   int
		contains string
	}{
		{"answer question", 0, "Answer text|https://example.org/a|Sources"},
		{"answer question --max-chars 2 --agent", 0, `"result":"An"|https://example.org/a|"truncated":true`},
		{"brand example.org", 0, "Example Sans|#aabbcc|https://example.org/logo"},
		{"crawl example.org", 5, "https://example.org/a|OK|TIMEOUT"},
		{"map example.org --urls", 0, "https://example.org/a\n"},
		{"monitors usage", 0, "mon_1|Pricing"},
	} {
		out, _ := invoke(t, a, tc.status, strings.Fields(tc.cmd)...)
		for _, need := range strings.Split(tc.contains, "|") {
			if !strings.Contains(out, need) {
				t.Errorf("%s: expected %q in %s", tc.cmd, need, out)
			}
		}
	}
	for _, input := range []string{"brand example.com", "brand Example --by name --country us", "brand jane@example.com --by email", "brand AAPL --by ticker", "brand https://example.com --by url", "brand EXAMPLE --by transaction", "monitors create example.com --type extract --instructions price --every 1d", "monitors create example.com --type sitemap --every 30m", "monitors create query --type search --every 10m"} {
		dry(t, a, strings.Fields(input)...)
	}
	for _, name := range []string{"batches results", "monitors changes", "monitors runs", "logs get", "webhooks retry", "browser profiles"} {
		out, _ := invoke(t, a, 0, append([]string{"schema"}, strings.Fields(name)...)...)
		meta := decode(t, out)
		if obj(meta["operation"])["method"] == nil || name == "monitors runs" && len(obj(meta["variants"])) != 2 {
			t.Fatal(name, "missing schema")
		}
	}
}

func TestAnonymousPipelineBudget(t *testing.T) {
	isolate(t)
	var calls atomic.Int32
	marker, _ := statePath("profiles", "default")
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("credential used on a keyless pipeline")
		}
		if calls.Add(1) == 1 {
			// Simulate a concurrent login. Later URLs must still be anonymous.
			if err := atomicWrite(marker, nil, 0600); err != nil {
				t.Error(err)
			}
		}
		fmt.Fprint(w, `{"markdown":{"success":true,"data":"free"}}`)
	})
	a.auth = &fakeVault{}
	const input = "example.com\nexample.org\n"
	a.in = strings.NewReader(input)
	out, _ := invoke(t, a, 0, "scrape", "--stdin", "--jsonl", "--max-credits", "0")
	if calls.Load() != 2 || strings.Count(out, "free") != 2 {
		t.Fatal(out)
	}
	a.in = strings.NewReader(input)
	invoke(t, a, 0, "scrape", "--stdin", "--dry-run", "--max-credits", "0")
	a.auth.save("default", session{Source: "oauth", ClientID: a.clientID, Token: "fixture", Scope: "data:execute", Expires: a.now().Add(time.Hour)})
	a.in = strings.NewReader(input)
	invoke(t, a, 4, "scrape", "--stdin", "--max-credits", "1")
	if calls.Load() != 2 {
		t.Fatal("exceeded the combined budget")
	}
}

func TestBatchPageFailurePreservesCursor(t *testing.T) {
	isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	for _, tc := range []struct {
		name      string
		interrupt bool
		want      int
	}{
		{"service unavailable", false, 1}, {"interrupt", true, 130},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var calls atomic.Int32
			a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
				switch calls.Add(1) {
				case 1:
					fmt.Fprint(w, `{"data":[{"id":"done"}],"has_more":true,"next_cursor":"7:28"}`)
				case 2:
					if r.URL.Query().Get("cursor") != "7:28" {
						t.Error("unexpected cursor")
					}
					if tc.interrupt {
						cancel()
						<-r.Context().Done()
						return
					}
					w.WriteHeader(http.StatusServiceUnavailable)
					fmt.Fprint(w, `{"request_id":"req_failed"}`)
				default:
					t.Error("unexpected request")
				}
			})
			var out, stderr bytes.Buffer
			a.out = &out
			a.stderr = &stderr
			code := a.execute(ctx, []string{"batches", "results", "batch_1", "--all", "--jsonl"})
			if code != tc.want || decode(t, out.String())["id"] != "done" {
				t.Fatal(code, out.String(), stderr.String())
			}
			f := obj(decode(t, stderr.String())["error"])
			if f["resume_cursor"] != "7:28" || f["next_command"] != "context-dev batches results batch_1 --wait --cursor 7:28 --all --jsonl" {
				t.Fatal(f)
			}
			if !tc.interrupt && (f["request_id"] != "req_failed" || f["retryable"] != true) {
				t.Fatal(f)
			}
		})
	}
}
