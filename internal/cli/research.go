package cli

import (
	"net/url"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func publicDomain(raw string) (string, error) {
	target, e := publicURL(raw)
	if e != nil {
		return "", e
	}
	u, _ := url.Parse(target)
	if (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Port() != "" || strings.Contains(u.Host, ":") {
		return "", invalid("Use a domain without a port, path or query")
	}
	return u.Hostname(), nil
}

func (a *application) answer() *cobra.Command {
	var mode, template string
	var sites, exclude []string
	var x extras
	c := command("answer QUESTION", "Research a question and cite sources", 1, 1, func(c *cobra.Command, args []string) error {
		task, e := a.input(args[0])
		if e != nil {
			return e
		}
		p := object{"task": task, "mode": mode}
		controls := object{}
		if len(sites) > 0 {
			controls["sources"] = sites
		}
		if len(exclude) > 0 {
			controls["excludeSources"] = exclude
		}
		if len(controls) > 0 {
			p["controls"] = controls
		}
		if template != "" {
			shape, e := jsonObject(template)
			if e != nil {
				return e
			}
			p["json_format"] = shape
		}
		if e = x.apply(p); e != nil {
			return e
		}
		return a.runData(c.Context(), "answer", p, false)
	})
	c.Example = "  context-dev answer \"How do webhook retries work?\" --site docs.stripe.com\n  context-dev answer \"Compare payment APIs\" --template @answer.json --agent"
	f := c.Flags()
	f.StringVar(&mode, "mode", "fast", "fast (10 credits) or ultra (100 credits)")
	f.StringSliceVar(&sites, "site", nil, "Restrict sources to domains, sections or pages")
	f.StringSliceVar(&exclude, "exclude-site", nil, "Exclude sources")
	f.StringVar(&template, "template", "", "Example JSON result, inline or @file")
	x.flags(c)
	return dataCommand("answer", c)
}

func (a *application) brand() *cobra.Command {
	var by, country, exchange, language string
	var fast bool
	var age time.Duration
	var x extras
	c := command("brand DOMAIN", "Get logos, colors, fonts and company details", 1, 1, func(c *cobra.Command, args []string) error {
		value, e := a.input(args[0])
		if e != nil {
			return e
		}
		field, kind := by, by
		switch by {
		case "domain":
			value, e = publicDomain(value)
		case "url":
			field, kind = "direct_url", "direct_url"
			value, e = publicURL(value)
		case "name", "email", "ticker":
		case "transaction":
			field = "transaction_info"
		default:
			return invalid("--by must be domain, name, email, ticker, url or transaction")
		}
		if e != nil {
			return e
		}
		p := object{"type": "by_" + kind, field: value}
		if country != "" {
			p["country"] = strings.ToLower(country)
		}
		if exchange != "" {
			p["ticker_exchange"] = strings.ToUpper(exchange)
		}
		if language != "" {
			p["force_language"] = language
		}
		if fast {
			p["maxSpeed"] = true
		}
		if c.Flags().Changed("max-age") {
			if age < 0 {
				return invalid("--max-age cannot be negative")
			}
			p["maxAgeMs"] = age.Milliseconds()
		}
		if e = x.apply(p); e != nil {
			return e
		}
		return a.runData(c.Context(), "brand", p, false)
	})
	c.Example = "  context-dev brand stripe.com\n  context-dev brand AAPL --by ticker --json\n  context-dev brand Stripe --by name --country us"
	f := c.Flags()
	f.StringVar(&by, "by", "domain", "domain, name, email, ticker, url or transaction")
	f.StringVar(&country, "country", "", "Country for a name or transaction")
	f.StringVar(&exchange, "exchange", "", "Stock exchange for a ticker")
	f.StringVar(&language, "language", "", "Translate supported brand fields")
	f.BoolVar(&fast, "fast", false, "Skip slower enrichment")
	f.DurationVar(&age, "max-age", 0, "Maximum cache age for supported lookups")
	x.flags(c)
	return dataCommand("brand", c)
}

type discoveryFlags struct {
	x                extras
	subdomains       bool
	include, exclude string
	age              time.Duration
}

func (d *discoveryFlags) flags(c *cobra.Command) {
	f := c.Flags()
	f.BoolVar(&d.subdomains, "subdomains", false, "Include subdomains")
	f.StringVar(&d.include, "include", "", "Keep URLs matching this regular expression")
	f.StringVar(&d.exclude, "exclude", "", "Skip URLs matching this regular expression")
	f.DurationVar(&d.age, "max-age", 0, "Maximum cache age (0 requests a fresh result)")
	d.x.flags(c)
}
func (d *discoveryFlags) apply(c *cobra.Command, p object, subField string) error {
	if d.subdomains {
		p[subField] = true
	}
	if d.include != "" {
		p["urlRegex"] = d.include
	}
	if d.exclude != "" {
		p["excludeUrlRegex"] = d.exclude
	}
	if c.Flags().Changed("max-age") {
		if d.age < 0 {
			return invalid("--max-age cannot be negative")
		}
		p["maxAgeMs"] = d.age.Milliseconds()
	}
	return d.x.apply(p)
}

func (a *application) siteMap() *cobra.Command {
	var topic, sitemap string
	var urls bool
	var limit int
	var d discoveryFlags
	c := command("map DOMAIN", "Find URLs on one site, optionally ranked by topic", 1, 1, func(c *cobra.Command, args []string) error {
		raw, e := a.input(args[0])
		if e != nil {
			return e
		}
		domain, e := publicDomain(raw)
		if e != nil {
			return e
		}
		if urls && (a.opts.lines || a.opts.json || a.opts.selectFields != "") {
			return invalid("--urls requires plain text output without --select")
		}
		p := object{"domain": domain, "maxLinks": limit}
		if topic != "" {
			p["search"] = topic
		}
		put(p, "sitemapUrl", sitemap)
		if e = d.apply(c, p, "includeSubdomains"); e != nil {
			return e
		}
		if v, ok := p["sitemapUrl"].(string); ok {
			target, err := publicURL(v)
			if err != nil {
				return err
			}
			u, _ := url.Parse(target)
			if u.Hostname() != domain && !strings.HasSuffix(u.Hostname(), "."+domain) {
				return invalid("The sitemap must belong to the specified domain")
			}
			p["sitemapUrl"] = target
		}
		return a.runData(c.Context(), "map", p, urls)
	})
	c.Example = "  context-dev map docs.stripe.com --search webhooks --limit 10\n  context-dev map example.com --urls | context-dev batches submit - --dry-run"
	f := c.Flags()
	f.StringVar(&topic, "search", "", "Rank matching URLs by topic (one extra credit)")
	f.IntVarP(&limit, "limit", "n", 25, "Maximum URLs (1–100000)")
	f.BoolVar(&urls, "urls", false, "Print one URL per line")
	f.StringVar(&sitemap, "sitemap", "", "Start at a specific sitemap URL")
	d.flags(c)
	return dataCommand("map", c)
}

type crawlFlags struct {
	discoveryFlags
	pages, depth      int
	main, images, ocr bool
	background        bool
	formats           []string
	hook              string
}

func (a *application) crawl() *cobra.Command {
	var o crawlFlags
	c := a.mutation(command("crawl URL", "Read multiple pages as Markdown within a page limit", 1, 1, func(c *cobra.Command, args []string) error {
		raw, e := a.input(args[0])
		if e != nil {
			return e
		}
		target, e := publicURL(raw)
		if e != nil {
			return e
		}
		if o.background {
			if args[0] == "-" {
				a.interactive = false
			}
			return a.backgroundCrawl(c, target, o)
		}
		for _, name := range []string{"format", "webhook", "secret-output", "idempotency-key"} {
			if c.Flags().Changed(name) {
				return invalid("--%s requires --background", name)
			}
		}
		if o.pages > 500 {
			return invalid("crawl reads up to 500 pages in one request. Add --background for up to 100,000")
		}
		p := object{"url": target, "maxPages": o.pages}
		if c.Flags().Changed("max-depth") {
			p["maxDepth"] = o.depth
		}
		if o.main {
			p["useMainContentOnly"] = true
		}
		if o.images {
			p["includeImages"] = true
		}
		if o.ocr {
			p["pdf"] = object{"ocr": true}
		}
		if e = o.apply(c, p, "followSubdomains"); e != nil {
			return e
		}
		return a.runData(c.Context(), "crawl", p, false)
	}))
	c.Example = "  context-dev crawl docs.stripe.com --max-pages 10 --max-depth 2 --jsonl\n  context-dev crawl example.com --main-only --max-credits 10 --dry-run\n  context-dev crawl example.com --background --max-pages 2000 --dry-run"
	f := c.Flags()
	f.IntVar(&o.pages, "max-pages", 10, "Maximum pages to read (1–500, or up to 100000 with --background)")
	f.IntVar(&o.depth, "max-depth", 0, "Maximum link depth (0 reads the start page, omit for unlimited depth)")
	f.BoolVar(&o.main, "main-only", false, "Keep main page content")
	f.BoolVar(&o.images, "images", false, "Include image references in Markdown")
	f.BoolVar(&o.ocr, "ocr", false, "Read scanned PDFs")
	f.BoolVar(&o.background, "background", false, "Start a batch job and return its ID instead of waiting (needs batch write access)")
	f.StringSliceVarP(&o.formats, "format", "f", nil, "Scrape formats for each page (default markdown, with --background)")
	f.StringVar(&o.hook, "webhook", "", "URL to receive the completion event (with --background)")
	f.StringVar(&a.opts.secretFile, "secret-output", "", "New private file for the one-time webhook secret (with --background)")
	a.idempotencyFlag(c)
	o.flags(c)
	c = dataCommand("crawl", c)
	c.Annotations["variants"] = "batchSubmit"
	return c
}

// backgroundCrawl submits the same crawl as a batch job. Links outside
// --include are neither followed nor returned, so both rules carry the pattern.
func (a *application) backgroundCrawl(c *cobra.Command, target string, o crawlFlags) error {
	if o.x.zdr {
		return invalid("A background crawl stores its results, so it cannot use --zdr")
	}
	controls := object{"maxUrls": o.pages}
	if c.Flags().Changed("max-depth") {
		controls["maxDepth"] = o.depth
	}
	if o.subdomains {
		controls["followSubdomains"] = true
	}
	match := func(pattern string) []any { return []any{object{"kind": "regex", "pattern": pattern}} }
	if o.include != "" {
		controls["follow"], controls["scrape"] = match(o.include), match(o.include)
	}
	if o.exclude != "" {
		controls["exclude"] = match(o.exclude)
	}
	formats := object{}
	for _, format := range o.formats {
		formats[format] = true
	}
	if len(formats) == 0 {
		formats["markdown"] = true
	}
	data := object{"formats": formats, "source": object{"type": "start_url", "url": target, "controls": controls}}
	shared := object{}
	if o.main {
		shared["mainContentOnly"] = true
	}
	if o.ocr {
		shared["parsers"] = object{"pdf": object{"ocr": "auto"}}
	}
	if len(shared) > 0 {
		data["sharedParams"] = shared
	}
	if o.images {
		data["markdownParams"] = object{"includeImages": true}
	}
	if c.Flags().Changed("max-age") {
		if o.age < 0 {
			return invalid("--max-age cannot be negative")
		}
		data["maxAgeMs"] = o.age.Milliseconds()
	}
	job := object{"input": object{"mode": "crawl", "data": data}}
	if o.hook != "" {
		job["webhook"] = object{"url": o.hook}
	}
	if err := o.x.apply(job); err != nil {
		return err
	}
	if err := a.validateHook(job, true); err != nil {
		return err
	}
	if err := validateBatchInput(obj(job["input"])); err != nil {
		return err
	}
	return a.runData(c.Context(), "batchSubmit", job, false)
}
