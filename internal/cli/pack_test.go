package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
)

const retryGuide = `[Home](https://example.com/) [Docs](https://example.com/docs) [Webhook retries](https://example.com/r)

# Webhooks

Receive events over HTTPS.

## Delivery

### Automatic retries

Failed deliveries are retried for three days with exponential backoff.

## Billing

Invoices are issued monthly.
`

func packServer(t *testing.T, pages map[string]string) (*application, func() []string) {
	t.Helper()
	isolate(t)
	var mu sync.Mutex
	var calls []string
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		var p object
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			t.Error(err)
		}
		target := stringVal(p["url"])
		mu.Lock()
		calls = append(calls, strings.TrimSpace(r.URL.Path+" "+target))
		mu.Unlock()
		if r.URL.Path == "/v1/search" {
			fmt.Fprint(w, `{"results":[{"url":"https://a.example.com/x","title":"Guide A"},{"url":"http://127.0.0.1/admin","title":"Local"},{"url":"https://a.example.com/x#again","title":"Copy"},{"url":"https://b.example.com/y","title":"Guide B"}],"key_metadata":{"credits_consumed":1,"credits_remaining":99}}`)
			return
		}
		body, ok := pages[target]
		switch {
		case !ok:
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"message":"down"}`)
		case body == "429":
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{}`)
		default:
			_ = json.NewEncoder(w).Encode(object{"markdown": object{"success": true, "data": body}, "metadata": object{"title": "Webhooks"}, "key_metadata": object{"credits_consumed": 1, "credits_remaining": 97}})
		}
	})
	return a, func() []string {
		mu.Lock()
		defer mu.Unlock()
		return slices.Sorted(slices.Values(calls))
	}
}

func TestPackSearchesAndCites(t *testing.T) {
	a, calls := packServer(t, map[string]string{"https://a.example.com/x": retryGuide, "https://b.example.com/y": "# B\n\nNothing relevant here."})
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	out, _ := invoke(t, a, 0, "pack", "How are failed webhooks retried?", "--agent")
	if got := calls(); !slices.Equal(got, []string{"/v1/search", "/v1/web/scrape https://a.example.com/x", "/v1/web/scrape https://b.example.com/y"}) {
		t.Fatal("private or duplicate results were read", got)
	}
	v := decode(t, out)
	sources := obj(v["data"])["sources"].([]any)
	first := obj(sources[0])
	if len(sources) != 1 || first["url"] != "https://a.example.com/x" || first["title"] != "Guide A" || first["id"] != 1.0 {
		t.Fatal(out)
	}
	if !strings.Contains(out, "retried for three days") || !strings.Contains(out, "Delivery \\u003e Automatic retries") || strings.Contains(out, "Invoices") {
		t.Fatal(out)
	}
	meta := obj(v["meta"])
	if meta["credits_used"] != 3.0 || meta["credits_remaining"] != 97.0 || meta["pages_read"] != 2.0 || meta["partial"] != false ||
		!slices.Equal(meta["unused_sources"].([]any), []any{"https://b.example.com/y"}) {
		t.Fatal(out)
	}
}

func TestPackKeepsQuestionLocalForKnownPages(t *testing.T) {
	a, calls := packServer(t, map[string]string{"https://a.example.com/x": retryGuide})
	file := filepath.Join(t.TempDir(), "context.md")
	invoke(t, a, 0, "pack", "retries", "--url", "a.example.com/x", "--url", "https://a.example.com/x", "-o", file)
	if got := calls(); !slices.Equal(got, []string{"/v1/web/scrape https://a.example.com/x"}) {
		t.Fatal(got)
	}
	text := textFile(t, file)
	if !strings.Contains(text, "## [1] Webhooks\nhttps://a.example.com/x\n") || !strings.Contains(text, "**Delivery > Automatic retries**") || !strings.Contains(text, packNotice) {
		t.Fatal(text)
	}
	a.in = strings.NewReader("a.example.com/x\n")
	out, _ := invoke(t, a, 0, "pack", "retries", "--stdin", "--jsonl")
	if decode(t, out)["url"] != "https://a.example.com/x" {
		t.Fatal(out)
	}
	out, stderr := invoke(t, a, 0, "pack", "zebra", "--url", "a.example.com/x")
	if out != "" || !strings.Contains(stderr, "No matching passages") {
		t.Fatal(out, stderr)
	}
}

func TestPackFailures(t *testing.T) {
	a, _ := packServer(t, map[string]string{"https://a.example.com/x": retryGuide, "https://limit.example.com": "429"})
	out, _ := invoke(t, a, 5, "pack", "retries", "--agent")
	meta := obj(decode(t, out)["meta"])
	failed := meta["errors"].([]any)
	if meta["partial"] != true || len(failed) != 1 || obj(failed[0])["url"] != "https://b.example.com/y" || !strings.Contains(out, "three days") {
		t.Fatal(out)
	}
	// With nothing to show, the quota error and its exit code win.
	_, stderr := invoke(t, a, 4, "pack", "retries", "--url", "down.example.com", "--url", "limit.example.com", "--agent")
	if f := obj(decode(t, stderr)["error"]); f["code"] != "RATE_LIMITED" || f["retry_after"] != "30" {
		t.Fatal(stderr)
	}
}

func TestPackStopsAfterQuotaError(t *testing.T) {
	pages := map[string]string{}
	args := []string{"pack", "retries", "--anonymous"}
	for i := range packPages {
		target := fmt.Sprintf("https://p%d.example.com", i)
		pages[target] = "429"
		args = append(args, "--url", target)
	}
	a, calls := packServer(t, pages)
	invoke(t, a, 4, args...)
	if n := len(calls()); n > 2*packReaders {
		t.Fatalf("sent %d requests after the quota ran out", n)
	}
}

func TestPackPreviewBudgetAndValidation(t *testing.T) {
	dir := isolate(t)
	a := testApp(t, nil)
	for _, tc := range []struct {
		args    string
		credits float64
	}{{"", 4}, {"-n 10", 11}, {"--url example.com --url example.org", 2}, {"--anonymous", 0}} {
		out, _ := invoke(t, a, 0, append([]string{"pack", "retries", "--dry-run", "--max-credits", "4"}, strings.Fields(tc.args)...)...)
		if v := decode(t, out); v["estimated_credits"] != tc.credits || v["within_budget"] != (tc.credits <= 4) {
			t.Error(tc.args, out)
		}
	}
	for _, args := range []string{
		"retries --max-tokens 199", "retries -n 0", "retries -n 11", "retries --max-chars 50", "retries --select url", "???", "- --stdin",
		"retries --url example.com --site example.org", "retries --url example.com -n 2", "retries --url localhost", "retries --url https://example.com/?token=x",
		"retries --stdin", "retries --stdin --url example.com", strings.Repeat("a", 501),
	} {
		invoke(t, a, 2, append([]string{"pack"}, strings.Fields(args)...)...)
	}
	t.Setenv("CONTEXT_DEV_API_KEY", "fixture")
	_, stderr := invoke(t, a, 4, "pack", "retries", "--max-credits", "3")
	if !strings.Contains(stderr, "CREDIT_LIMIT") {
		t.Fatal(stderr)
	}
	// A question meant for the old local search must not leave the machine.
	writeTestFile(t, filepath.Join(dir, ".config", "context-dev", "config.json"), "{}")
	invoke(t, a, 2, "pack", "private question")
	invoke(t, a, 0, "schema", "pack")
}

func TestPackBudgetHolds(t *testing.T) {
	var page strings.Builder
	for i := range 60 {
		fmt.Fprintf(&page, "## Retry part %d\n\nRetry webhook number %d. %s\n\n", i, i, strings.Repeat("再送は三日間続きます。 backoff applies here. ", i%9))
		fmt.Fprintf(&page, "```go\n%s```\n\n", strings.Repeat(fmt.Sprintf("retry(%d)\n", i), i))
	}
	sources := []source{{title: "One", url: "https://example.com/1", markdown: page.String()}, {title: "Two", url: "https://example.com/2", markdown: strings.Repeat("retry ", 5000)}}
	for _, budget := range []int{200, 333, 1000, 4000, 100000} {
		chosen, omitted := selectPassages("webhook retry 再送", sources, budget)
		text := renderPack("webhook retry 再送", sources, chosen)
		if used := tokens(quarters(text)); used > budget || len(chosen) == 0 {
			t.Errorf("budget %d: used %d with %d passages", budget, used, len(chosen))
		}
		if omitted != (budget < 100000) {
			t.Errorf("budget %d: omitted %v", budget, omitted)
		}
		if strings.Count(text, "```")%2 != 0 {
			t.Errorf("budget %d: broken code fence", budget)
		}
	}
}

func TestSplitPassages(t *testing.T) {
	doc := "# A\n\nIntro\n\n## B [link](https://x.y) ##\n\n```sh\n# not a heading\n\necho\n```\n\n# C\n\n~~~\nopen"
	got := splitPassages(doc, 1200)
	if len(got) != 3 || strings.Join(got[1].headings, ">") != "A>B link" || got[1].text != "```sh\n# not a heading\n\necho\n```" ||
		strings.Join(got[2].headings, ">") != "C" || got[2].text != "~~~\nopen\n~~~" {
		t.Fatalf("%+v", got)
	}
	table := "| Code | Meaning |\n|---|---|\n" + strings.Repeat("| 500 | Server error |\n", 40)
	pieces := splitPassages(table, 400)
	rows := 0
	for _, p := range pieces {
		if !strings.HasPrefix(p.text, "| Code | Meaning |\n|---|---|\n| 500") || quarters(p.text) > 400 {
			t.Errorf("bad table piece %q", p.text)
		}
		rows += strings.Count(p.text, "| 500 |")
	}
	if len(pieces) < 2 || rows != 40 {
		t.Fatal(len(pieces), rows)
	}
	// Long prose is cut between words and loses nothing.
	prose := strings.TrimSpace(strings.Repeat("One short sentence. ", 100))
	var joined []string
	for _, p := range splitPassages(prose, 300) {
		joined = append(joined, p.text)
	}
	if strings.Join(strings.Fields(strings.Join(joined, " ")), " ") != prose {
		t.Fatal("text changed")
	}
}

func TestRankingWords(t *testing.T) {
	for _, group := range []string{"retry retries retried retrying", "webhook webhooks", "cache caches cached caching", "run running runs", "install installed installing"} {
		forms := words(group)
		for _, w := range forms {
			if w != forms[0] {
				t.Errorf("%s: %v", group, forms)
			}
		}
	}
	if got := queryTerms("How do the API_KEY limits work?"); !slices.Equal(got, []string{"api_key", "api", "key", "limit", "work"}) {
		t.Error(got)
	}
	if got := words("TaskGroup"); !slices.Equal(got, []string{"task", "group", "taskgroup"}) {
		t.Error(got)
	}
	if got := queryTerms("who are you"); len(got) != 3 {
		t.Error("a question made of common words lost its terms", got)
	}
	if !slices.Contains(words("自動再送は三日間"), "再送") {
		t.Error(words("自動再送は三日間"))
	}
	menu := "[Retry](https://a.b/(x)) [Retry webhooks](https://a.b/2) [Retries](https://a.b/3)"
	ranked := rankPassages("retry webhooks", []passage{{text: menu}, {text: "Webhooks retry for three days."}})
	if len(ranked) != 2 || ranked[0].text == menu {
		t.Error("menu outranked prose")
	}
}

func TestPackDropsOnlyExactCopies(t *testing.T) {
	policy := "Failed webhook deliveries are retried automatically with exponential backoff while your endpoint stays enabled. Retries last %s days in live mode and %s days in test mode, and they are %s by default."
	page := func(name, text string) source {
		return source{title: name, url: "https://" + name + ".example.com", markdown: text}
	}
	first := fmt.Sprintf(policy, "3", "5", "enabled")
	for name, tc := range map[string]struct {
		other string
		kept  int
	}{
		"same text, new line breaks": {strings.ReplaceAll(first, ". ", ".\n"), 1},
		"swapped values":             {fmt.Sprintf(policy, "5", "3", "enabled"), 2},
		"opposite setting":           {fmt.Sprintf(policy, "3", "5", "disabled"), 2},
		"extra detail":               {first + " Contact support to change this.", 2},
	} {
		if chosen, _ := selectPassages("webhook retries", []source{page("a", first), page("b", tc.other)}, 4000); len(chosen) != tc.kept {
			t.Errorf("%s: kept %d", name, len(chosen))
		}
	}
	// The same words under another heading describe something else.
	settings := "## Live retries\n\nEnabled by default.\n\n## Test retries\n\nEnabled by default."
	if chosen, _ := selectPassages("retries", []source{page("a", settings)}, 4000); len(chosen) != 2 {
		t.Error("dropped a setting", len(chosen))
	}
}

func TestPackNeverCutsCodeOrTableRows(t *testing.T) {
	code := "```json\n{\"webhook\": \"" + strings.Repeat("retry data ", 200) + "\"}\n```"
	row := "| webhook | " + strings.Repeat("retry ", 300) + "|"
	table := "| Name | Meaning |\n| --- | --- |\n" + row
	wide := "| Webhook | " + strings.Repeat("Long retry column ", 50) + "|\n| --- | --- |\n"
	rows := "| a | retry one |\n| b | retry two |"
	for _, doc := range []string{code, table} {
		sources := []source{{title: "T", url: "https://example.com", markdown: doc}}
		chosen, omitted := selectPassages("webhook retry", sources, 4000)
		if len(chosen) != 1 || chosen[0].text != doc || omitted {
			t.Errorf("altered a quote: %d passages, %.80q", len(chosen), doc)
		}
		// A unit that cannot fit is left out and reported, never cut.
		if chosen, omitted = selectPassages("webhook retry", sources, 300); len(chosen) != 0 || !omitted {
			t.Errorf("expected an omission: %d passages", len(chosen))
		}
	}
	found := 0
	for _, p := range splitPassages(wide+rows, 400) {
		if !strings.HasPrefix(p.text, wide) {
			t.Errorf("row lost its labels: %.80q", p.text)
		}
		found += strings.Count(p.text, "| retry ")
	}
	if found != 2 {
		t.Error("rows", found)
	}
}

func TestPackInterruptKeepsFinishedPages(t *testing.T) {
	isolate(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// The fourth page starts only after a reader has stored the first one.
	var waiting atomic.Int32
	a := testApp(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if strings.Contains(string(body), "fast.example.com") {
			_ = json.NewEncoder(w).Encode(object{"markdown": object{"success": true, "data": retryGuide}})
			return
		}
		if waiting.Add(1) == packReaders {
			cancel()
		}
		<-r.Context().Done()
	})
	file := filepath.Join(t.TempDir(), "context.json")
	var stderr bytes.Buffer
	a.stderr = &stderr
	status := a.execute(ctx, []string{"pack", "retries", "--json", "-o", file, "--url", "fast.example.com", "--url", "s1.example.com", "--url", "s2.example.com", "--url", "s3.example.com"})
	if status != 130 || !strings.Contains(stderr.String(), "INTERRUPTED") {
		t.Fatal(status, stderr.String())
	}
	text := textFile(t, file)
	meta := obj(decode(t, text)["meta"])
	failed, _ := meta["errors"].([]any)
	if !strings.Contains(text, "three days") || meta["partial"] != true || len(failed) != 3 || obj(obj(failed[0])["error"])["code"] != "INTERRUPTED" {
		t.Fatal(text)
	}
}

// Reference pages put a term on its own line. Keeping the term but losing its
// definition would leave evidence that looks complete and answers nothing.
func TestPackKeepsTermsWithDefinitions(t *testing.T) {
	entry := func(name, size string) string {
		return fmt.Sprintf("`%s` (`integer`) [#](https://example.com/#%s)\n\n%s The default value is %s.\n\n", name, name,
			strings.Repeat("Sets the amount of memory for an operation before it writes temporary files. ", 6), size)
	}
	page := "## Memory\n\n" + entry("shared_buffers", "128MB") + entry("work_mem", "4MB") + entry("maintenance_work_mem", "64MB") + entry("autovacuum_work_mem", "-1")
	sources := []source{{title: "Settings", url: "https://example.com", markdown: page}}
	chosen, _ := selectPassages("What is the default value of work_mem?", sources, 600)
	text := renderPack("q", sources, chosen)
	if !strings.Contains(text, "`work_mem` (`integer`)") || !strings.Contains(text, "default value is 4MB") {
		t.Fatal(text)
	}
}
