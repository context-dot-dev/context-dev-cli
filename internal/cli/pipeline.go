package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
)

func useBrowserProfile(p object, id string) error {
	shared := obj(p["sharedParams"])
	if shared == nil {
		if _, found := p["sharedParams"]; found {
			return invalid("Expected sharedParams to be an object")
		}
		shared = object{}
		p["sharedParams"] = shared
	}
	if !strings.HasPrefix(stringVal(p["url"]), "https://") {
		return invalid("Saved website sessions require HTTPS")
	}
	if p["zdr"] == "enabled" || shared["headers"] != nil || obj(p["formats"])["bytes"] == true || shared["includeFrames"] == true || shared["dismissPopups"] == true {
		return invalid("A saved session cannot use ZDR, custom headers, raw bytes, forced iframe capture or popup dismissal")
	}
	if parser := obj(p["parseParams"]); parser["type"] == "prebuilt" && !slices.Contains([]string{"emails", "phone-numbers", "links"}, stringVal(parser["parser"])) {
		return invalid("This parser does not support saved website sessions")
	}
	shared["profile"] = object{"type": "existing", "profileId": id}
	return nil
}

func readURLs(r io.Reader, limit int, size int64) ([]string, error) {
	input, e := readBounded(r, size)
	if e != nil {
		return nil, invalid("Cannot read URLs: %v", e)
	}
	scanner := bufio.NewScanner(bytes.NewReader(input))
	var urls []string
	for line := 1; scanner.Scan(); line++ {
		value := strings.TrimSpace(scanner.Text())
		if value == "" {
			continue
		}
		if len(urls) >= limit {
			return nil, invalid("Input exceeds the limit of %d URLs", limit)
		}
		raw, e := publicURL(value)
		if e != nil {
			return nil, invalid("Line %d: %s", line, e)
		}
		urls = append(urls, raw)
	}
	if e := scanner.Err(); e != nil {
		return nil, invalid("Cannot read URLs: %v", e)
	}
	if len(urls) == 0 {
		return nil, invalid("Expected at least one public URL")
	}
	return urls, nil
}

func (a *application) scrapeLines(ctx context.Context, p object) error {
	urls, err := readURLs(a.in, 500, 4<<20)
	if err != nil {
		return err
	}
	// Check every input before spending the first credit.
	for _, target := range urls {
		p["url"] = target
		if err = validate("scrape", p); err != nil {
			return err
		}
	}
	cost := scrapePrice(p, len(urls))
	if a.opts.anonymous && keyless("scrape", p) {
		cost = price{}
	}
	if a.opts.dryRun {
		delete(p, "url")
		p["urls"] = urls
		out := object{"method": "POST", "path": routes["scrape"].Path, "requests": len(urls), "params": redact(p)}
		delete(p, "urls")
		p["url"] = urls[0]
		out["anonymous_allowed"] = keyless("scrape", p)
		cost.preview(out, a.opts)
		return json.NewEncoder(a.out).Encode(out)
	}
	if a.opts.budgetSet {
		// A local preview never opens the credential store. On a real run
		// resolve implicit keyless mode once and keep it for the whole list,
		// even if another process signs in between two URLs.
		if !a.opts.anonymous && keyless("scrape", p) {
			cred, e := a.credential(ctx, false, "")
			if e != nil {
				return e
			}
			if cred.Token == "" {
				a.opts.anonymous = true
				cost = price{}
			}
		}
		if err = cost.check(a.opts.maxCredits); err != nil {
			return err
		}
	}
	return a.withOutput(func(w io.Writer) (err error) {
		enc := json.NewEncoder(w)
		anyPartial := false
		written := 0
		// Flush each successful URL immediately. A late rate limit, timeout
		// or cancellation must not discard work that was already billed.
		defer func() {
			if !a.opts.json || written == 0 {
				return
			}
			if _, e := fmt.Fprintf(w, `],"meta":{"partial":%t,"requests":%d}}`+"\n", anyPartial || err != nil, written); err == nil {
				err = e
			}
		}()
		for i, target := range urls {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			p["url"] = target
			result, e := a.request(ctx, "scrape", p)
			var row object
			if e != nil {
				var problem *failure
				if !errors.As(e, &problem) || problem.Status == 3 || problem.Status == 4 || problem.Code == "NETWORK_ERROR" || problem.Code == "TIMEOUT" {
					return e
				}
				row = object{"url": target, "error": problem}
				anyPartial = true
			} else {
				var buf bytes.Buffer
				child := *a
				child.opts.lines = false
				child.opts.json = true
				partial, e := child.render(&buf, "scrape", p, result, false)
				if e != nil {
					return e
				}
				if e = json.Unmarshal(buf.Bytes(), &row); e != nil {
					return e
				}
				row["url"] = target
				anyPartial = anyPartial || partial
			}
			if a.opts.json {
				sep := ","
				if written == 0 {
					sep = `{"version":1,"data":[`
				}
				if _, e := io.WriteString(w, sep); e != nil {
					return e
				}
			}
			if e := enc.Encode(row); e != nil {
				return fmt.Errorf("writing result %d: %w", i+1, e)
			}
			written++
		}
		if anyPartial {
			return partialFailure(nil)
		}
		return nil
	})
}
