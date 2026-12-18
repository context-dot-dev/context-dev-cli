package cli

import (
	"fmt"
	"io"
	"net/url"
	"strings"
)

func hideWebhook(row object) {
	hook := obj(row["webhook"])
	delete(hook, "secret")
	hideDestination(hook)
}

// Webhook destinations may carry credentials even in the URL path.
func hideDestination(row object) {
	if _, ok := row["url"]; !ok {
		return
	}
	u, err := url.Parse(stringVal(row["url"]))
	row["url"] = "[redacted]"
	if err == nil && u.Host != "" {
		row["url"] = u.Scheme + "://" + u.Host + "/…"
	}
}

func printAnswer(w io.Writer, data object) error {
	answer := obj(data["answer"])
	if result, ok := answer["result"].(string); ok && len(answer) == 1 {
		if _, err := fmt.Fprintln(w, clean(result)); err != nil {
			return err
		}
	} else if err := pretty(w, answer); err != nil {
		return err
	}
	sources, _ := data["sources"].([]any)
	if len(sources) == 0 {
		return nil
	}
	if _, err := fmt.Fprintln(w, "\nSources"); err != nil {
		return err
	}
	for i, item := range sources {
		if _, err := fmt.Fprintf(w, "  %d. %s\n", i+1, clean(stringVal(item))); err != nil {
			return err
		}
	}
	return nil
}

func printBrand(w io.Writer, brand object) error {
	var b strings.Builder
	line := func(label string, v any) {
		if s := stringVal(v); s != "" {
			fmt.Fprintf(&b, "%-13s%s\n", label, s)
		}
	}
	line("Company", brand["name"])
	line("Domain", brand["domain"])
	line("Description", brand["description"])
	for _, mode := range []string{"light", "dark"} {
		line("Logo "+mode, obj(obj(brand["logo"])[mode])["url"])
	}
	for _, role := range []string{"primary", "background", "text"} {
		line(role, obj(brand["colors"])[role])
	}
	fonts, _ := brand["fonts"].([]any)
	for _, font := range fonts {
		line("Font", obj(font)["family"])
	}
	if b.Len() == 0 {
		return pretty(w, brand)
	}
	_, err := io.WriteString(w, clean(b.String()))
	return err
}

func (a *application) printList(w io.Writer, name string, rows []any, meta object) error {
	for _, item := range rows {
		r := obj(item)
		if name == "batchResults" {
			if err := pretty(w, item); err != nil {
				return err
			}
			continue
		}
		if name == "crawl" {
			s := stringVal(r["markdown"])
			if obj(r["metadata"])["success"] == false {
				s = "Failed to read page. " + stringVal(obj(r["metadata"])["error_code"])
			}
			if _, e := fmt.Fprintf(w, "# %s\n\n%s\n\n", clean(stringVal(r["url"])), clean(s)); e != nil {
				return e
			}
			continue
		}
		var keys []string
		switch name {
		case "map":
			keys = []string{"url", "title"}
		case "logs":
			keys = []string{"timestamp", "status_code", "method", "path", "error_code", "latency_ms", "credits_used", "request_id"}
		case "batches":
			keys = []string{"id", "status", "mode", "created_at"}
		case "monitors":
			keys = []string{"id", "status", "name", "next_run_at"}
		case "monitorRuns", "allRuns":
			keys = []string{"id", "monitor_id", "status", "started_at", "change_id"}
		case "monitorChanges", "allChanges":
			keys = []string{"id", "monitor_id", "detected_at", "title", "url"}
		case "monitorUsage":
			keys = []string{"monitor_id", "name", "runs", "credits"}
		case "webhooks":
			keys = []string{"id", "event", "status", "url", "created_at"}
		case "webhookAttempts":
			keys = []string{"attempt", "http_status", "started_at", "trigger"}
		case "profiles":
			keys = []string{"id", "description", "created_at"}
		}
		var columns []string
		for _, k := range keys {
			if value := r[k]; value != nil {
				columns = append(columns, strings.Join(strings.Fields(clean(fmt.Sprint(value))), " "))
			}
		}
		if _, err := fmt.Fprintln(w, strings.Join(columns, "  ")); err != nil {
			return err
		}
	}
	if !a.opts.follow && !a.opts.all {
		if len(rows) == 0 && a.terminal {
			fmt.Fprintln(a.stderr, "No results.")
		}
		if cursor := stringVal(meta["next_cursor"]); cursor != "" {
			fmt.Fprintln(a.stderr, "Next cursor", clean(cursor))
		}
		if name == "logs" && meta["has_more"] == true {
			fmt.Fprintln(a.stderr, "Next page", intField(meta, "page", 1)+1)
		}
	}
	return nil
}
