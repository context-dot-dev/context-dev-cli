package cli

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode/utf8"
)

// Keep pagination and credit information even when --select trims the data.
func (a *application) render(w io.Writer, name string, params, v object, urls bool) (bool, error) {
	meta := object{"request_id": v["request_id"], "credits_used": obj(v["key_metadata"])["credits_consumed"], "credits_remaining": obj(v["key_metadata"])["credits_remaining"], "next_cursor": v["next_cursor"], "truncated": false}
	partial := v["isPartial"] == true || v["partial"] == true
	var data any
	var list []any
	var single string
	var problems = object{}
	swarm := obj(v["swarm"])
	acknowledged := name == "scrape" && swarm["status"] == "already_scraped"
	if swarm != nil && (name == "search" || name == "scrape") {
		meta["swarm"] = swarm
	}
	switch name {
	case "search", "history", "map", "crawl", "batches", "batchResults", "monitors", "allChanges", "monitorChanges", "allRuns", "monitorRuns", "monitorUsage", "profiles", "logs", "webhooks", "webhookAttempts":
		key := "data"
		switch name {
		case "search", "crawl":
			key = "results"
		case "map":
			key = "urls"
		}
		for _, field := range []string{"has_more", "page", "limit", "total_credits", "domain", "batch_status"} {
			if val, ok := v[field]; ok {
				meta[field] = val
			}
		}
		if name == "crawl" {
			meta["crawl"] = v["metadata"]
		}
		if name == "history" {
			for _, k := range []string{"from", "to", "interval", "total_credits_used", "total_request_count"} {
				meta[k] = v[k]
			}
		}
		var ok bool
		list, ok = v[key].([]any)
		if !ok {
			return false, badResponse(key)
		}
		for _, r := range list {
			entry := obj(r)
			if entry == nil {
				return false, badResponse(key)
			}
			switch name {
			case "crawl":
				details := obj(entry["metadata"])
				if stringVal(details["url"]) == "" {
					return false, badResponse("metadata.url")
				}
				entry["url"] = details["url"]
				if details["success"] == false {
					partial = true
				}
			case "map":
				if stringVal(entry["url"]) == "" {
					return false, badResponse("url")
				}
			case "monitors":
				hideWebhook(entry)
			case "webhooks", "webhookAttempts":
				hideDestination(entry)
			case "batchResults":
				if entry["status"] == "error" || obj(entry["result"])["isPartial"] == true {
					partial = true
				}
			case "logs":
				delete(entry, "input")
				delete(entry, "response")
			}
		}
		data = list
	case "answer":
		sources, ok := v["sources"].([]any)
		if obj(v["json_content"]) == nil || !ok {
			return false, badResponse("json_content or sources")
		}
		data = object{"answer": v["json_content"], "sources": sources}
	case "brand":
		if obj(v["brand"]) == nil {
			return false, badResponse("brand")
		}
		data = v["brand"]
	case "logGet":
		entry := obj(v["data"])
		if entry == nil {
			return false, badResponse("data")
		}
		if !a.opts.includeBody {
			delete(entry, "input")
			delete(entry, "response")
			delete(entry, "user_agent")
			data = entry
		} else {
			data = redact(entry)
		}
	case "batchSubmit", "batchGet", "batchCancel", "batchDelete", "monitorCreate", "monitorGet", "monitorUpdate", "monitorDelete", "monitorRun", "monitorRunGet", "monitorChange", "monitorRotate", "monitorLimits", "webhookGet", "webhookRetry", "feedback":
		field := "id"
		switch name {
		case "feedback":
			field = "feedback_id"
		case "monitorRun":
			field = "run_id"
		case "monitorLimits":
			field = "monitors_used"
		case "webhookGet":
			hideDestination(v)
			hideDestination(obj(v["last_attempt"]))
		case "monitorGet", "monitorCreate", "monitorUpdate", "monitorRotate":
			hideWebhook(v)
		case "batchSubmit":
			delete(v, "webhook_secret")
			if invalid, _ := v["invalid_urls"].([]any); len(invalid) > 0 {
				partial = true
			}
			if id := stringVal(v["id"]); resourceID.MatchString(id) {
				meta["next_command"] = a.collectBatch(id)
			}
		case "batchGet":
			// The links grant temporary access to private batch results. The
			// CLI has a paginated results reader, so omit bearer URLs.
			files, _ := obj(v["results"])["files"].([]any)
			for _, file := range files {
				delete(obj(file), "url")
			}
		}
		if v[field] == nil {
			return false, badResponse(field)
		}
		delete(v, "key_metadata")
		data = v
	case "scrape":
		record := object{"url": params["url"]}
		if acknowledged {
			record["swarm"] = swarm
			data = record
			break
		}
		if s := stringVal(v["url"]); s != "" {
			record["url"] = s
		}
		if info := obj(v["metadata"]); info != nil && !a.opts.agent {
			record["metadata"] = info
		}
		for k, enabled := range obj(params["formats"]) {
			if enabled != true {
				continue
			}
			if single == "" {
				single = k
			} else {
				single = "multiple"
			}
			field := k
			if k == "parse" {
				field = "parsed"
			}
			wrapper := obj(v[field])
			if k == "json" && wrapper["isTruncated"] == true {
				// The server read only part of the input. The CLI text
				// budget is applied independently to the returned fields.
				meta["extraction_truncated"] = true
			}
			if wrapper["success"] != true || wrapper["data"] == nil {
				problems[k] = object{"code": wrapper["error_code"], "message": wrapper["message"]}
				partial = true
				continue
			}
			record[k] = wrapper["data"]
		}
		if single == "" {
			return false, badResponse("formats")
		}
		if len(problems) > 0 {
			meta["errors"] = problems
		}
		if steps, ok := v["actionsApplied"].([]any); ok {
			meta["actions"] = steps
		}
		data = record
	case "parse":
		markdown, ok := v["markdown"].(string)
		if !ok {
			return false, badResponse("markdown")
		}
		record := object{"type": v["type"], "markdown": markdown}
		if a.opts.upload != nil {
			record["file"] = a.opts.upload.name
		}
		data = record
	case "enrich":
		if v["match"] == nil {
			return false, badResponse("match")
		}
		data = v["match"]
	case "usage":
		if v["credits_remaining"] == nil {
			return false, badResponse("credits_remaining")
		}
		data = v
	default:
		return false, invalid("Unknown output type")
	}
	meta["partial"] = partial
	if urls {
		for _, item := range list {
			s := stringVal(obj(item)["url"])
			if s == "" || strings.ContainsAny(s, "\r\n") {
				return false, badResponse("url")
			}
			if _, e := fmt.Fprintln(w, clean(s)); e != nil {
				return false, e
			}
		}
		return partial, nil
	}
	if a.opts.selectFields != "" {
		selectRecord := func(item any) object {
			record := object{}
			for _, key := range strings.Split(a.opts.selectFields, ",") {
				key = strings.TrimSpace(key)
				v := item
				for _, segment := range strings.Split(key, ".") {
					v = obj(v)[segment]
				}
				record[key] = v
			}
			return record
		}
		if list != nil {
			for i, item := range list {
				list[i] = selectRecord(item)
			}
		} else {
			data = selectRecord(data)
		}
	}
	if a.opts.max > 0 && !acknowledged {
		bound := func(value any) {
			budget := a.opts.max
			if trimText(value, &budget) {
				meta["truncated"] = true
			}
		}
		if list != nil {
			for _, r := range list {
				bound(r)
			}
		} else {
			bound(data)
		}
	}
	if a.opts.json {
		return partial, json.NewEncoder(w).Encode(object{"version": 1, "data": data, "meta": meta})
	}
	if a.opts.lines {
		enc := json.NewEncoder(w)
		if list == nil {
			list = []any{data}
		}
		for _, r := range list {
			if err := enc.Encode(r); err != nil {
				return false, err
			}
		}
		if partial || meta["truncated"] == true || meta["extraction_truncated"] == true || (meta["has_more"] == true && !a.opts.follow && !a.opts.all) {
			if e := json.NewEncoder(a.stderr).Encode(object{"meta": meta}); e != nil {
				return false, e
			}
		}
		return partial, nil
	}
	if len(problems) > 0 {
		for k, issue := range problems {
			fmt.Fprintln(a.stderr, clean(k+" failed: "+stringVal(obj(issue)["message"])))
		}
	}
	steps, _ := meta["actions"].([]any)
	for i, item := range steps {
		if step := obj(item); step["status"] != "applied" {
			fmt.Fprintln(a.stderr, clean(fmt.Sprintf("Action %d %v: %v", i+1, step["status"], step["instruction"])))
		}
	}
	if next := stringVal(meta["next_command"]); next != "" {
		fmt.Fprintln(a.stderr, "Next step", next)
	}
	if meta["truncated"] == true {
		fmt.Fprintln(a.stderr, "Text truncated by --max-chars.")
	}
	if meta["extraction_truncated"] == true {
		fmt.Fprintln(a.stderr, "JSON extraction read only part of the page. Some values may be missing.")
	}
	if a.opts.selectFields != "" {
		return partial, pretty(w, data)
	}
	switch name {
	case "map", "crawl", "batches", "logs", "monitors", "monitorRuns", "allRuns", "monitorChanges", "allChanges", "monitorUsage", "profiles", "webhooks", "webhookAttempts", "batchResults":
		return partial, a.printList(w, name, list, meta)
	case "answer":
		return partial, printAnswer(w, obj(data))
	case "brand":
		return partial, printBrand(w, obj(data))
	case "search":
		for i, item := range list {
			r := obj(item)
			if i > 0 {
				if _, err := fmt.Fprintln(w); err != nil {
					return false, err
				}
			}
			if _, err := fmt.Fprintf(w, "%d. %s\n   %s\n", i+1, clean(stringVal(r["title"])), clean(stringVal(r["url"]))); err != nil {
				return false, err
			}
			if desc := stringVal(r["description"]); desc != "" {
				if _, err := fmt.Fprintln(w, "  ", clean(desc)); err != nil {
					return false, err
				}
			}
			if passages, ok := r["highlights"].([]any); ok {
				for _, line := range passages {
					if _, err := fmt.Fprintln(w, "  ", clean(stringVal(line))); err != nil {
						return false, err
					}
				}
			}
		}
		if len(list) == 0 && a.terminal {
			fmt.Fprintln(a.stderr, "No matching results.")
		}
		return partial, nil
	case "scrape":
		if acknowledged {
			_, err := fmt.Fprintln(a.stderr, "Already scraped by this swarm.")
			return false, err
		}
		if single == "multiple" {
			return partial, pretty(w, data)
		}
		value := obj(data)[single]
		if value == nil {
			return partial, nil
		}
		switch single {
		case "bytes", "screenshot":
			b64 := stringVal(obj(value)["base64"])
			if single == "screenshot" {
				var found bool
				_, b64, found = strings.Cut(stringVal(value), ";base64,")
				if !found {
					return false, badResponse(single)
				}
			}
			decoded, err := base64.StdEncoding.DecodeString(b64)
			if err != nil {
				return false, badResponse(single)
			}
			_, err = w.Write(decoded)
			return partial, err
		case "markdown", "html":
			s, ok := value.(string)
			if !ok {
				return false, badResponse(single)
			}
			return partial, a.printText(w, s)
		default:
			return partial, pretty(w, value)
		}
	case "parse":
		return partial, a.printText(w, stringVal(obj(data)["markdown"]))
	case "usage":
		return partial, printUsage(w, v)
	case "history":
		var b strings.Builder
		fmt.Fprintf(&b, "%v requests · %v credits\n", v["total_request_count"], v["total_credits_used"])
		for _, item := range list {
			r := obj(item)
			fmt.Fprintf(&b, "%v   %v requests   %v credits\n", r["start"], r["request_count"], r["credits_used"])
			groups, _ := r["groups"].([]any)
			for _, g := range groups {
				m := obj(g)
				fmt.Fprintf(&b, "  %-28v %v requests   %v credits\n", m["value"], m["request_count"], m["credits_used"])
			}
		}
		_, err := io.WriteString(w, clean(b.String()))
		return partial, err
	}
	return partial, pretty(w, data)
}

// Documents can contain terminal control sequences. Files keep every byte.
func (a *application) printText(w io.Writer, s string) error {
	if a.terminal && (a.opts.output == "" || a.opts.output == "-") {
		s = clean(s)
	}
	if !strings.HasSuffix(s, "\n") {
		s += "\n"
	}
	_, err := io.WriteString(w, s)
	return err
}
func badResponse(field string) error {
	return problem(1, "INVALID_RESPONSE", "Missing or invalid "+field+" in the API response.")
}
func pretty(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(value)
}
func printUsage(w io.Writer, v object) error {
	var b strings.Builder
	if plan := obj(v["plan"]); plan != nil {
		limit := func(key string) string {
			value, ok := plan[key]
			if !ok {
				return "unknown"
			}
			if value == nil {
				return "unlimited"
			}
			return fmt.Sprint(value)
		}
		fmt.Fprintf(&b, "%v plan · %s requests/min · %s concurrent\n", plan["name"], limit("requests_per_minute"), limit("concurrent_requests"))
	}
	fmt.Fprintf(&b, "%v credits remaining\n", v["credits_remaining"])
	if p := obj(v["period"]); p != nil {
		fmt.Fprintf(&b, "%v credits used since %v\n", p["credits_used"], p["start"])
	}
	if r := obj(v["next_refill"]); r != nil {
		fmt.Fprintf(&b, "Next refill  %v credits on %v\n", r["credits"], r["at"])
	}
	if t := obj(v["auto_topup"]); t != nil {
		if t["enabled"] != true {
			fmt.Fprintln(&b, "Automatic top-up off")
		} else if budget := t["monthly_budget_credits"]; budget != nil {
			fmt.Fprintf(&b, "Automatic top-up on · monthly budget %v credits\n", budget)
		} else {
			fmt.Fprintln(&b, "Automatic top-up on · no monthly budget set")
		}
	}
	if url := stringVal(v["plans_url"]); url != "" {
		fmt.Fprintln(&b, url)
	}
	_, err := io.WriteString(w, clean(b.String()))
	return err
}

// Spend the text budget in a stable order and keep source URLs intact.
func trimText(v any, budget *int) bool {
	trimmed := false
	shorten := func(x any) any {
		if s, ok := x.(string); ok {
			count := utf8.RuneCountInString(s)
			if count > *budget {
				i := 0
				for *budget > 0 {
					_, size := utf8.DecodeRuneInString(s[i:])
					i += size
					*budget--
				}
				trimmed = true
				return s[:i]
			}
			*budget -= count
		} else if trimText(x, budget) {
			trimmed = true
		}
		return x
	}
	switch x := v.(type) {
	case object:
		keys := make([]string, 0, len(x))
		for k := range x {
			// Preserve source links and short resource identifiers, not
			// arbitrary extracted documents that happen to use these names.
			switch k {
			case "url":
				if s := stringVal(x[k]); len(s) <= 8192 && (strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://")) {
					continue
				}
			case "id", "request_id", "monitor_id", "run_id", "change_id", "feedback_id":
				if resourceID.MatchString(stringVal(x[k])) {
					continue
				}
			case "sources":
				if urls, ok := x[k].([]any); ok && len(urls) <= 100 && !slices.ContainsFunc(urls, func(raw any) bool {
					s := stringVal(raw)
					return len(s) > 8192 || (!strings.HasPrefix(s, "https://") && !strings.HasPrefix(s, "http://"))
				}) {
					continue
				}
			}
			keys = append(keys, k)
		}
		slices.Sort(keys)
		for _, k := range keys {
			x[k] = shorten(x[k])
		}
	case []any:
		for i, item := range x {
			x[i] = shorten(item)
		}
	}
	return trimmed
}
