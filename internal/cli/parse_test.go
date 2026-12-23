package cli

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestParseRejectsBadInputLocally(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	a := testApp(t, nil)
	file := func(name, body string) string {
		path := filepath.Join(dir, name)
		writeTestFile(t, path, body)
		return path
	}
	pdf, csv := file("a.pdf", "x"), file("a.csv", "x")
	for _, args := range [][]string{
		{file(".env", "SECRET=1")}, {file("notes", "x")}, {file("archive.zip", "x")}, {file("empty.pdf", "")}, {dir + "/missing.pdf"},
		{"https://example.com/a.pdf"}, {"-"}, {csv, "--pages", "1"}, {pdf, "--pages", "0"}, {pdf, "--pages", "5-2"},
		{pdf, "--pages", "-3"}, {pdf, "--pages", "1-2-3"}, {pdf, "--type", "exe"}, {pdf, "--params", `{"unknown":1}`},
		{pdf, "--params", `{"pdf":{"start":0}}`},
	} {
		invoke(t, a, 2, append([]string{"parse"}, args...)...)
	}
	// A folder named like a document is still a folder.
	invoke(t, a, 2, "parse", filepath.Dir(file("folder.pdf/x", "x")))
	_, err := invoke(t, a, 3, "parse", pdf, "--anonymous", "--agent")
	if !strings.Contains(err, "AUTH_REQUIRED") {
		t.Fatal(err)
	}
}

func TestParsePreviewAndBudget(t *testing.T) {
	dir := isolate(t)
	a := testApp(t, nil)
	pdf, png := filepath.Join(dir, "Private Report.PDF"), filepath.Join(dir, "a.png")
	writeTestFile(t, pdf, "never shown")
	writeTestFile(t, png, "x")
	for _, tc := range []struct {
		args    string
		credits any
	}{
		{"", 1.0}, {"--pages 2-5", 1.0}, {"--ocr --pages 2-5", 5.0}, {"--force-ocr --pages 3", 2.0},
		{"--ocr --describe-figures --pages 1-2", 5.0}, {"--ocr", nil}, {"--describe-figures", nil}, {"--ocr --pages 2-", nil},
	} {
		out, _ := invoke(t, a, 0, append([]string{"parse", pdf, "--dry-run", "--max-credits", "100"}, strings.Fields(tc.args)...)...)
		p := decode(t, out)
		if p["estimated_credits"] != tc.credits || p["within_budget"] != (tc.credits != nil) || p["anonymous_allowed"] != false {
			t.Errorf("%s: %s", tc.args, out)
		}
		if f := obj(p["file"]); f["name"] != "Private Report.PDF" || f["bytes"] != 11.0 || strings.Contains(out, "never shown") || strings.Contains(out, dir) {
			t.Error("wrong file preview", out)
		}
	}
	out, _ := invoke(t, a, 0, "parse", png, "--ocr", "--dry-run")
	if decode(t, out)["estimated_credits"] != 2.0 {
		t.Fatal(out)
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	_, err := invoke(t, a, 4, "parse", pdf, "--ocr", "--max-credits", "50")
	if !strings.Contains(err, "UNBOUNDED_COST") || !strings.Contains(err, "--pages") {
		t.Fatal(err)
	}
}

type unreadable struct{ t *testing.T }

func (r unreadable) Read([]byte) (int, error) {
	r.t.Error("read the input of a refused request")
	return 0, io.EOF
}

type endless struct{ started chan struct{} }

func (r endless) Read([]byte) (int, error) {
	close(r.started)
	select {}
}

func TestParseChecksBeforeReading(t *testing.T) {
	isolate(t)
	a := testApp(t, nil)
	a.in = unreadable{t}
	invoke(t, a, 3, "parse", "-", "--type", "pdf")
	if out, _ := invoke(t, a, 0, "parse", "-", "--type", "pdf", "--dry-run"); obj(decode(t, out)["file"])["bytes"] != nil {
		t.Fatal("guessed the size of an unread input", out)
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	invoke(t, a, 4, "parse", "-", "--type", "pdf", "--ocr", "--max-credits", "50")
	invoke(t, a, 2, "parse", "-", "--type", "pdf", "--params", `{"unknown":1}`)
	ctx, cancel := context.WithCancel(t.Context())
	started := make(chan struct{})
	a.in, a.out, a.stderr = endless{started}, io.Discard, io.Discard
	go func() { <-started; cancel() }()
	if code := a.execute(ctx, []string{"parse", "-", "--type", "pdf"}); code != 130 {
		t.Fatal("interrupt did not end the wait", code)
	}
}

func TestParseOutputAndErrors(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	doc := filepath.Join(dir, "scan.warc.gz")
	writeTestFile(t, doc, "x")
	var status atomic.Int32
	status.Store(200)
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("extension") != "warc.gz" {
			t.Error(r.URL)
		}
		switch status.Load() {
		case 200:
			fmt.Fprint(w, `{"success":true,"markdown":"# Title\u001b[31m","type":"warc","key_metadata":{"credits_consumed":1,"credits_remaining":9}}`)
		case 400:
			w.WriteHeader(400)
			fmt.Fprint(w, `{"error_code":"PDF_IMAGES_ONLY","message":"retry with ocr=true"}`)
		case 503:
			w.Header().Set("Retry-After", "7")
			w.WriteHeader(503)
			fmt.Fprint(w, `{"message":"busy"}`)
		}
	})
	if out, _ := invoke(t, a, 0, "parse", doc); out != "# Title\x1b[31m\n" {
		t.Fatalf("%q", out)
	}
	a.terminal = true
	if out, _ := invoke(t, a, 0, "parse", doc); out != "# Title[31m\n" {
		t.Fatalf("control sequence reached the terminal: %q", out)
	}
	saved := filepath.Join(dir, "out.md")
	invoke(t, a, 0, "parse", doc, "-o", saved)
	if textFile(t, saved) != "# Title\x1b[31m\n" {
		t.Fatal("saved file was changed")
	}
	out, _ := invoke(t, a, 0, "parse", doc, "--agent", "--max-chars", "19")
	if d := decode(t, out); obj(d["data"])["file"] != "scan.warc.gz" || obj(d["data"])["markdown"] != "# Titl" && obj(d["meta"])["truncated"] != true {
		t.Fatal(out)
	}
	a.in = strings.NewReader("piped")
	invoke(t, a, 0, "parse", "-", "--type", ".WARC.GZ")
	status.Store(400)
	_, err := invoke(t, a, 2, "parse", doc, "--agent")
	if f := obj(decode(t, err)["error"]); f["code"] != "OCR_REQUIRED" || !strings.Contains(err, "--ocr") {
		t.Fatal(err)
	}
	status.Store(503)
	_, err = invoke(t, a, 1, "parse", doc, "--agent")
	if f := obj(decode(t, err)["error"]); f["retryable"] != true || f["retry_after"] != "7" {
		t.Fatal(err)
	}
}

func TestScrapeActions(t *testing.T) {
	isolate(t)
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Case") == "" && strings.Contains(r.Header.Get("Authorization"), "free") {
			w.WriteHeader(403)
			fmt.Fprint(w, `{"error_code":"PAID_PLAN_REQUIRED","message":"Actions need a plan."}`)
			return
		}
		fmt.Fprint(w, `{"markdown":{"success":false,"data":null,"error_code":"ACTION_FAILED","message":"Action 2 failed"},"actionsApplied":[{"instruction":"Click A, then B","status":"applied"},{"instruction":"wait","status":"failed"}]}`)
	})
	args := []string{"scrape", "example.com", "--action", "Click A, then B", "--action", `{"type":"waitFor","selector":".x"}`}
	shared := obj(dry(t, a, args...)["sharedParams"])
	steps := shared["actions"].([]any)
	if len(steps) != 2 || obj(steps[0])["type"] != "perform" || obj(steps[0])["action"] != "Click A, then B" || obj(steps[1])["selector"] != ".x" {
		t.Fatal(steps)
	}
	out, _ := invoke(t, a, 0, append(args, "--dry-run")...)
	if p := decode(t, out); p["estimated_credits"] != 2.0 || p["anonymous_allowed"] != false {
		t.Fatal(out)
	}
	for _, bad := range [][]string{
		{"--action", "a", "--swarm", "team"}, {"--action", " "}, {"--action", `{"type":"unknown"}`}, {"--action", "{broken"}, {"--action", strings.Repeat("é", 501)},
		{"--action", "a", "--action", "b", "--action", "c", "--action", "d", "--action", "e", "--action", "f"},
		{"--action", "a", "--params", `{"sharedParams":{"actions":[{"type":"wait","milliseconds":1}]}}`},
	} {
		invoke(t, a, 2, append([]string{"scrape", "example.com", "--dry-run"}, bad...)...)
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	out, _ = invoke(t, a, 5, append(args, "--agent")...)
	if applied := obj(decode(t, out)["meta"])["actions"].([]any); len(applied) != 2 {
		t.Fatal(out)
	}
	_, err := invoke(t, a, 5, args...)
	if !strings.Contains(err, "Action 2 failed: wait") || strings.Contains(err, "Action 1") {
		t.Fatal(err)
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "free")
	_, err = invoke(t, a, 3, append(args, "--agent")...)
	if f := obj(decode(t, err)["error"]); f["code"] != "PAID_PLAN_REQUIRED" || f["next_command"] != "context-dev usage" {
		t.Fatal(err)
	}
}

func TestBackgroundCrawl(t *testing.T) {
	dir := isolate(t)
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	var calls atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.URL.Path != "/v1/batch/submit" || r.Header.Get("Idempotency-Key") != "once" {
			t.Error(r.URL, r.Header)
		}
		fmt.Fprint(w, `{"id":"batch_1","status":"pending","webhook_secret":"hidden"}`)
	})
	p := dry(t, a, "crawl", "example.com", "--background", "--max-pages", "2000", "--max-depth", "0", "--include", "/docs/", "--exclude", "/old/",
		"--subdomains", "--main-only", "--images", "--ocr", "--max-age", "0s", "--format", "markdown,html", "--tag", "a")
	data := obj(obj(p["input"])["data"])
	source := obj(data["source"])
	controls := obj(source["controls"])
	if source["url"] != "https://example.com" || controls["maxUrls"] != 2000.0 || controls["maxDepth"] != 0.0 || controls["followSubdomains"] != true || data["maxAgeMs"] != 0.0 {
		t.Fatal(p)
	}
	for rule, pattern := range map[string]string{"follow": "/docs/", "scrape": "/docs/", "exclude": "/old/"} {
		if list, ok := controls[rule].([]any); !ok || obj(list[0])["pattern"] != pattern {
			t.Fatal(rule, controls)
		}
	}
	if obj(data["formats"])["html"] != true || obj(data["sharedParams"])["mainContentOnly"] != true || obj(data["markdownParams"])["includeImages"] != true ||
		obj(obj(obj(data["sharedParams"])["parsers"])["pdf"])["ocr"] != "auto" || p["tags"].([]any)[0] != "a" {
		t.Fatal(p)
	}
	secret := filepath.Join(dir, "hook.key")
	submit := []string{"crawl", "example.com", "--background", "--idempotency-key", "once"}
	out, err := invoke(t, a, 0, append(submit, "--yes", "--agent", "--webhook", "https://example.com/hook", "--secret-output", secret)...)
	next := "context-dev batches results batch_1 --wait --all --jsonl"
	if obj(decode(t, out)["meta"])["next_command"] != next || strings.Contains(out+err, "hidden") || textFile(t, secret) != "hidden\n" {
		t.Fatal(out, err)
	}
	if _, err = invoke(t, a, 0, append(submit, "--yes")...); !strings.Contains(err, "Next step "+next) {
		t.Fatal(err)
	}
	sent := calls.Load()
	invoke(t, a, 2, append(submit, "--agent")...) // Not confirmed.
	invoke(t, a, 4, append(submit, "--yes", "--max-pages", "300", "--max-credits", "299")...)
	for _, bad := range []string{
		"crawl example.com --format html", "crawl example.com --webhook https://example.com/a", "crawl example.com --idempotency-key a",
		"crawl example.com --background --zdr", "crawl example.com --background --max-pages 100001", "crawl example.com --background --max-age -1s",
		"crawl example.com --background --webhook http://localhost", "crawl example.com --background --format json", "crawl http://localhost --background",
	} {
		invoke(t, a, 2, append(strings.Fields(bad), "--dry-run")...)
	}
	if _, err = invoke(t, a, 2, "crawl", "example.com", "--max-pages", "501"); !strings.Contains(err, "--background") {
		t.Fatal(err)
	}
	invoke(t, a, 2, "crawl", "example.com", "--secret-output", filepath.Join(dir, "unused.key"))
	if exists(filepath.Join(dir, "unused.key")) || calls.Load() != sent {
		t.Fatal("rejected crawls had side effects")
	}
}
