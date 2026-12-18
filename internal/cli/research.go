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

func (a *application) crawl() *cobra.Command {
	var pages, depth int
	var main, images, ocr bool
	var d discoveryFlags
	c := command("crawl URL", "Read multiple pages as Markdown within a page limit", 1, 1, func(c *cobra.Command, args []string) error {
		raw, e := a.input(args[0])
		if e != nil {
			return e
		}
		target, e := publicURL(raw)
		if e != nil {
			return e
		}
		p := object{"url": target, "maxPages": pages}
		if c.Flags().Changed("max-depth") {
			p["maxDepth"] = depth
		}
		if main {
			p["useMainContentOnly"] = true
		}
		if images {
			p["includeImages"] = true
		}
		if ocr {
			p["pdf"] = object{"ocr": true}
		}
		if e = d.apply(c, p, "followSubdomains"); e != nil {
			return e
		}
		return a.runData(c.Context(), "crawl", p, false)
	})
	c.Example = "  context-dev crawl docs.stripe.com --max-pages 10 --max-depth 2 --jsonl\n  context-dev crawl example.com --main-only --max-credits 10 --dry-run"
	f := c.Flags()
	f.IntVar(&pages, "max-pages", 10, "Maximum pages to read (1–500)")
	f.IntVar(&depth, "max-depth", 0, "Maximum link depth (0 reads the start page, omit for unlimited depth)")
	f.BoolVar(&main, "main-only", false, "Keep main page content")
	f.BoolVar(&images, "images", false, "Include image references in Markdown")
	f.BoolVar(&ocr, "ocr", false, "Read scanned PDFs")
	d.flags(c)
	return dataCommand("crawl", c)
}
