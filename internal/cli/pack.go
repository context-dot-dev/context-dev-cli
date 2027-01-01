package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/spf13/cobra"
)

const (
	packPages   = 10
	packReaders = 3
)

type packFlags struct {
	urls, sites      []string
	stdin, main      bool
	online           bool
	limit, maxTokens int
	question         string
	explicit         bool
}

func (a *application) pack() *cobra.Command {
	var o packFlags
	c := command("pack QUESTION", "Collect cited passages that fit a token budget", 1, 1, func(c *cobra.Command, args []string) error {
		if c.Flags().Changed("max-chars") || a.opts.selectFields != "" {
			return invalid("pack sizes its own output. Use --max-tokens instead of --max-chars or --select")
		}
		if o.maxTokens < 200 || o.maxTokens > 100000 {
			return invalid("--max-tokens must be between 200 and 100000")
		}
		if o.limit < 1 || o.limit > packPages {
			return invalid("--limit must be between 1 and %d", packPages)
		}
		if o.stdin && (args[0] == "-" || len(o.urls) > 0) {
			return invalid("--stdin reads URLs, so pass the question as an argument and omit --url")
		}
		o.explicit = o.stdin || len(o.urls) > 0
		if o.explicit {
			for _, name := range []string{"site", "limit", "online"} {
				if c.Flags().Changed(name) {
					return invalid("--%s applies to a search. Omit it when you provide URLs", name)
				}
			}
		} else if !o.online && !a.opts.dryRun && legacySearch() {
			return invalid("An older CLI used search for private local data. Pass --online to send this question to Context.dev or provide pages with --url.")
		}
		var err error
		if o.question, err = a.input(args[0]); err != nil {
			return err
		}
		if utf8.RuneCountInString(o.question) > 500 {
			return invalid("Keep the question under 500 characters")
		}
		if len(queryTerms(o.question)) == 0 {
			return invalid("The question needs at least one word")
		}
		targets := o.urls
		if o.stdin {
			if targets, err = readURLs(a.in, packPages, 1<<20); err != nil {
				return err
			}
		}
		if targets, err = uniqueURLs(targets); err != nil {
			return err
		}
		if len(targets) > packPages {
			return invalid("pack reads up to %d pages", packPages)
		}
		return a.runPack(c.Context(), o, targets)
	})
	c.Long = c.Short + `.
Searches the web or reads the pages you name, then keeps only the passages that
match the question. Ranking runs on this machine without a model, and passages
are copied from the page word for word. With --url or --stdin the question is
never sent. Works without an account.`
	c.Example = "  context-dev pack \"How does Stripe retry webhooks?\" --site docs.stripe.com\n  context-dev pack \"retry schedule\" --url docs.stripe.com/webhooks --max-tokens 1000\n  context-dev pack \"rate limits\" -n 5 --agent\n  context-dev map docs.stripe.com --search webhooks -n 5 --urls | context-dev pack \"retry schedule\" --stdin -o context.md"
	f := c.Flags()
	f.IntVar(&o.maxTokens, "max-tokens", 4000, "Largest result in estimated tokens (200–100000)")
	f.IntVarP(&o.limit, "limit", "n", 3, "Search results to read (1–10)")
	f.StringSliceVar(&o.sites, "site", nil, "Search only these domains")
	f.StringArrayVar(&o.urls, "url", nil, "Read this page instead of searching (repeatable up to 10)")
	f.BoolVar(&o.stdin, "stdin", false, "Read up to 10 public URLs, one per line, instead of searching")
	f.BoolVar(&o.main, "main-only", true, "Skip menus and footers. Use --main-only=false if a page loses content")
	f.BoolVar(&o.online, "online", false, "Confirm web search on a machine with a legacy local search install")
	c.Annotations = map[string]string{"data": "yes", "preview": "yes"}
	return c
}

func uniqueURLs(raw []string) ([]string, error) {
	var out []string
	for _, value := range raw {
		target, err := publicURL(value)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(out, target) {
			out = append(out, target)
		}
	}
	return out, nil
}

func (o packFlags) search() object {
	index := object{"id": "web"}
	if len(o.sites) > 0 {
		index["includeDomains"] = o.sites
	}
	return object{"query": o.question, "index": index, "limit": o.limit}
}

func (o packFlags) scrape(target string) object {
	p := object{"url": target, "formats": object{"markdown": true}}
	if o.main {
		p["sharedParams"] = object{"mainContentOnly": true}
	}
	return p
}

func (a *application) runPack(ctx context.Context, o packFlags, targets []string) error {
	// Check every known input and the whole cost before the first request.
	cost := price{}
	pages := len(targets)
	if !o.explicit {
		if err := validate("search", o.search()); err != nil {
			return err
		}
		cost, pages = estimate("search", o.search()), o.limit
	}
	for _, target := range targets {
		if err := validate("scrape", o.scrape(target)); err != nil {
			return err
		}
	}
	cost.credits += scrapePrice(o.scrape(""), pages).credits
	if a.opts.anonymous {
		cost = price{}
	}
	if a.opts.dryRun {
		steps := []any{}
		read := o.scrape("")
		if o.explicit {
			delete(read, "url")
			read["urls"] = targets
		} else {
			read["url"] = "each search result"
			steps = append(steps, object{"method": "POST", "path": routes["search"].Path, "requests": 1, "params": o.search()})
		}
		steps = append(steps, object{"method": "POST", "path": routes["scrape"].Path, "requests": pages, "params": read})
		out := object{"steps": steps, "max_tokens": o.maxTokens, "anonymous_allowed": true}
		cost.preview(out, a.opts)
		return json.NewEncoder(a.out).Encode(out)
	}
	if a.opts.budgetSet && !a.opts.anonymous {
		// Resolve implicit keyless mode once, as scrape --stdin does.
		cred, err := a.credential(ctx, false, "")
		if err != nil {
			return err
		}
		if cred.Token == "" {
			a.opts.anonymous = true
			cost = price{}
		}
	}
	if a.opts.budgetSet {
		if err := cost.check(a.opts.maxCredits); err != nil {
			return err
		}
	}
	return a.withOutput(func(w io.Writer) error {
		usage := &packUsage{}
		titles := map[string]string{}
		if !o.explicit {
			result, err := a.request(ctx, "search", o.search())
			if err != nil {
				return err
			}
			usage.add(result)
			rows, ok := result["results"].([]any)
			if !ok {
				return badResponse("results")
			}
			for _, row := range rows {
				target, err := publicURL(stringVal(obj(row)["url"]))
				if err != nil {
					continue // Never follow a result to a private or signed address.
				}
				if !slices.Contains(targets, target) && len(targets) < o.limit {
					targets = append(targets, target)
					titles[target] = stringVal(obj(row)["title"])
				}
			}
		}
		sources, failures, err := a.readPages(ctx, o, targets, titles, usage)
		if err != nil {
			return err
		}
		err = a.writePack(w, o, sources, failures, usage)
		if ctx.Err() != nil {
			return ctx.Err() // Finished pages are saved, and the exit code still says interrupted.
		}
		return err
	})
}

type packUsage struct {
	used      float64
	known     bool
	remaining any
}

func (u *packUsage) add(result object) {
	info := obj(result["key_metadata"])
	if n, ok := info["credits_consumed"].(float64); ok {
		u.used += n
		u.known = true
	}
	if n, ok := info["credits_remaining"].(float64); ok {
		// Pages finish in any order. The lowest balance is the latest.
		if last, seen := u.remaining.(float64); !seen || n < last {
			u.remaining = n
		}
	}
}

// readPages keeps every page that loads. It fails only when none do, because
// those pages may already be billed.
func (a *application) readPages(ctx context.Context, o packFlags, targets []string, titles map[string]string, usage *packUsage) ([]source, []any, error) {
	type page struct {
		result object
		err    error
	}
	pages := make([]page, len(targets))
	next := make(chan int)
	var stop sync.Once
	halted := make(chan struct{})
	var readers sync.WaitGroup
	for range min(packReaders, len(targets)) {
		readers.Go(func() {
			for i := range next {
				result, err := a.request(ctx, "scrape", o.scrape(targets[i]))
				pages[i] = page{result, err}
				var f *failure
				if errors.As(err, &f) && (f.Status == 3 || f.Status == 4) {
					// Access, quota and credit errors apply to the remaining pages too.
					stop.Do(func() { close(halted) })
				}
			}
		})
	}
send:
	for i := range targets {
		select {
		case <-halted:
			break send
		default:
		}
		select {
		case next <- i:
		case <-halted:
			break send
		case <-ctx.Done():
			break send
		}
	}
	close(next)
	readers.Wait()
	interrupted := ctx.Err()
	var sources []source
	var failures []any
	var worst *failure
	for i, target := range targets {
		f := (*failure)(nil)
		switch p := pages[i]; {
		case interrupted != nil && p.result == nil:
			f = problem(130, "INTERRUPTED", "Not read because the command was interrupted.")
		case p.err != nil:
			if !errors.As(p.err, &f) {
				f = problem(1, "ERROR", p.err.Error())
			}
		case p.result == nil:
			f = problem(1, "SKIPPED", "Not read because an earlier page failed.")
		default:
			usage.add(p.result)
			wrapper := obj(p.result["markdown"])
			markdown, ok := wrapper["data"].(string)
			if wrapper["success"] == true && ok {
				s := source{title: titles[target], url: target, markdown: markdown}
				if s.title == "" {
					s.title = stringVal(obj(p.result["metadata"])["title"])
				}
				if s.title = oneLine(s.title, 200); s.title == "" {
					s.title = target
				}
				sources = append(sources, s)
				continue
			}
			code := stringVal(wrapper["error_code"])
			if code == "" {
				code = "READ_FAILED"
			}
			f = problem(1, code, strings.TrimSpace("The page could not be read. "+clean(stringVal(wrapper["message"]))))
		}
		if worst == nil || worst.Status != 3 && worst.Status != 4 && (f.Status == 3 || f.Status == 4) {
			worst = f
		}
		failures = append(failures, object{"url": target, "error": f})
	}
	if len(sources) == 0 && interrupted != nil {
		return nil, nil, interrupted
	}
	if len(sources) == 0 && worst != nil {
		return nil, nil, worst
	}
	return sources, failures, nil
}

func (a *application) writePack(w io.Writer, o packFlags, sources []source, failures []any, usage *packUsage) error {
	chosen, omitted := selectPassages(o.question, sources, o.maxTokens)
	text := renderPack(o.question, sources, chosen)
	read := 0
	for _, s := range sources {
		read += quarters(s.markdown)
	}
	// IDs match the Markdown, so they can skip a page without a match.
	rows, unmatched := []any{}, []any{}
	for i, s := range sources {
		passages := []any{}
		for _, p := range chosen {
			if p.source == i {
				passages = append(passages, object{"heading": p.heading(s), "text": p.text})
			}
		}
		if len(passages) == 0 {
			unmatched = append(unmatched, s.url)
			continue
		}
		rows = append(rows, object{"id": i + 1, "title": s.title, "url": s.url, "passages": passages})
	}
	meta := object{"estimated_tokens": tokens(quarters(text)), "max_tokens": o.maxTokens, "source_tokens": tokens(read), "pages_read": len(sources),
		"truncated": omitted, "partial": len(failures) > 0, "credits_used": nil, "credits_remaining": usage.remaining}
	if usage.known {
		meta["credits_used"] = usage.used
	}
	if len(unmatched) > 0 {
		meta["unused_sources"] = unmatched
	}
	if len(failures) > 0 {
		meta["errors"] = failures
	}
	var err error
	switch {
	case a.opts.json:
		err = json.NewEncoder(w).Encode(object{"version": 1, "data": object{"question": o.question, "sources": rows}, "meta": meta})
	case a.opts.lines:
		enc := json.NewEncoder(w)
		for _, row := range rows {
			if err = enc.Encode(row); err != nil {
				return err
			}
		}
		if omitted || len(failures) > 0 || len(rows) == 0 {
			err = json.NewEncoder(a.stderr).Encode(object{"meta": meta})
		}
	default:
		for _, item := range failures {
			fmt.Fprintln(a.stderr, clean(fmt.Sprintf("Could not read %v: %v", obj(item)["url"], obj(item)["error"])))
		}
		if len(rows) == 0 {
			fmt.Fprintf(a.stderr, "No matching passages in %d pages. Try different words or a larger --max-tokens.\n", len(sources))
			break
		}
		if err = a.printText(w, text); err == nil {
			fmt.Fprintf(a.stderr, "Kept about %v of %v tokens from %d of %d pages.\n", meta["estimated_tokens"], meta["source_tokens"], len(rows), len(sources))
			if omitted {
				fmt.Fprintln(a.stderr, "More passages matched. Raise --max-tokens to include them.")
			}
		}
	}
	if err != nil {
		return err
	}
	if len(failures) > 0 {
		return partialFailure(nil)
	}
	return nil
}
