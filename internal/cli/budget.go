package cli

import (
	"fmt"
	"strings"
)

// This is a preflight based on the public credit schedule. It is not a
// reservation. Variable or ongoing charges must fail closed with a budget.
type price struct {
	credits   int
	unbounded string
}

func (p price) preview(out object, o options) {
	out["estimated_credits"] = p.credits
	if p.unbounded != "" {
		out["estimated_credits"] = nil
		out["cost_note"] = p.unbounded
		if p.credits > 0 {
			out["base_credits"] = p.credits
		}
	}
	if o.budgetSet {
		out["max_credits"] = o.maxCredits
		out["within_budget"] = p.unbounded == "" && p.credits <= o.maxCredits
	}
}

func (p price) check(cap int) error {
	if p.unbounded != "" {
		return problem(4, "UNBOUNDED_COST", "Cannot enforce --max-credits. "+p.unbounded)
	}
	if p.credits > cap {
		return problem(4, "CREDIT_LIMIT", fmt.Sprintf("Estimated maximum of %d credits exceeds --max-credits %d. No request was sent.", p.credits, cap))
	}
	return nil
}

func intField(o object, k string, fallback int) int {
	switch v := o[k].(type) {
	case int:
		return v
	case float64:
		return int(v)
	}
	return fallback
}

func estimate(name string, p object) price {
	var cost price
	switch name {
	case "search":
		idx := obj(p["index"])
		units := (intField(p, "limit", 5) + 9) / 10
		per := 1
		switch idx["id"] {
		case "people":
			per = 10
			if idx["mode"] == "ultra" {
				per = 50
			}
		case "companies":
			per = 2
			if idx["mode"] == "ultra" {
				per = 10
			}
		case "web", "news", "scholar":
		default:
			return price{unbounded: "Unknown search index."}
		}
		if idx["highlights"] != nil {
			per++
		}
		cost.credits = units * per
	case "brand":
		cost.credits = 10
	case "answer":
		cost.credits = 100
		if p["mode"] == "fast" {
			cost.credits = 10
		}
	case "map":
		cost.credits = 1
		if p["search"] != nil {
			cost.credits++
		}
	case "crawl":
		cost.credits = intField(p, "maxPages", 100)
	case "parse":
		return parsePrice(p)
	case "enrich":
		cost.credits = 20
	case "scrape":
		return scrapePrice(p, 1)
	case "batchSubmit":
		input := obj(p["input"])
		data := obj(input["data"])
		switch input["mode"] {
		case "scrape":
			urls, _ := data["urls"].([]any)
			if len(urls) > 0 {
				return scrapePrice(data, len(urls))
			}
		case "crawl":
			return scrapePrice(data, intField(obj(obj(data["source"])["controls"]), "maxUrls", 100))
		}
		return price{unbounded: "Batch size is unknown."}
	case "monitorCreate", "monitorUpdate":
		target := obj(p["target"])
		switch target["type"] {
		case "page", "sitemap":
			cost.credits = 1
			if target["actions"] != nil {
				cost.credits = 2
			}
		case "search":
			cost.credits = 2
		case "extract":
			cost.credits = 10
		}
		cost.unbounded = "A monitor can run repeatedly. Base credits are per successful check, including the initial baseline."
	case "monitorRun":
		cost.credits = 10 // The target is server-side. Extract has the highest per-check rate.
	case "usage", "history", "profiles", "logs", "logGet", "feedback", "batches", "batchGet", "batchResults", "batchCancel", "batchDelete",
		"monitors", "monitorGet", "monitorDelete", "monitorRuns", "monitorRunGet", "allRuns", "monitorChanges", "allChanges", "monitorChange", "monitorUsage", "monitorLimits", "monitorRotate",
		"webhooks", "webhookGet", "webhookAttempts", "webhookRetry":
	default:
		cost.unbounded = "No local credit estimate is available for this operation."
	}
	return cost
}

// A file costs 1 credit. Reading or describing a page adds 1 each, and the
// page count is only known in advance for one image or a closed PDF range.
func parsePrice(p object) price {
	perPage := 0
	if p["ocr"] == true || p["forceOcr"] == true {
		perPage++
	}
	if p["describeFigures"] == true {
		perPage++
	}
	if perPage == 0 {
		return price{credits: 1}
	}
	pages := 0
	switch p["extension"] {
	case "pdf":
		selected := obj(p["pdf"])
		if end := intField(selected, "end", 0); end > 0 {
			pages = max(0, end-intField(selected, "start", 1)+1)
		}
	case "jpg", "jpeg", "jpe", "png", "bmp", "webp":
		pages = 1
	}
	if pages == 0 {
		return price{credits: 1, unbounded: "OCR and figure descriptions add up to 1 credit each per page. For a PDF, limit them with --pages, such as --pages 1-5."}
	}
	return price{credits: 1 + pages*perPage}
}

func scrapePrice(p object, n int) price {
	shared, formats := obj(p["sharedParams"]), obj(p["formats"])
	per := 1
	if shared["actions"] != nil {
		per++
	}
	for k, on := range formats {
		if on != true {
			continue
		}
		switch k {
		case "highlights", "product", "network":
			per++
		case "json":
			per += 4
		case "bytes", "changes", "html", "images", "markdown", "parse", "screenshot", "transcript":
		default:
			return price{unbounded: "Unknown scrape format."}
		}
	}
	cost := price{credits: n * per}
	pdf := obj(obj(shared["parsers"])["pdf"])
	if pdf["ocr"] != nil && pdf["ocr"] != "off" {
		cost.unbounded = "OCR charges depend on recovered PDF pages."
	}
	return cost
}

func needsConfirmation(name string) bool {
	return strings.HasPrefix(routes[name].Path, "/batch/") && routes[name].Method != "GET" ||
		strings.HasPrefix(routes[name].Path, "/monitors") && routes[name].Method != "GET" ||
		name == "feedback" || name == "webhookRetry"
}
func confirmation(name string, p object, cost price, ids []string) string {
	action := schemaCommand(name)
	if len(ids) > 0 {
		action += " " + strings.Join(ids, " ")
	}
	detail := ""
	if cost.credits > 0 {
		detail = fmt.Sprintf(" (up to %d credits)", cost.credits)
	}
	if cost.unbounded != "" {
		detail = " " + cost.unbounded
	}
	if name == "feedback" {
		detail = " " + clean(stringVal(p["note"]))
	}
	if name == "webhookRetry" {
		detail = " (may repeat actions at the receiver)"
	}
	return "Confirm " + action + detail + "?"
}
