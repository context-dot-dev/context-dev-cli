package cli

import (
	"net/netip"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"golang.org/x/net/idna"
)

func applySwarm(c *cobra.Command, p object, id string, once bool) error {
	if !c.Flags().Changed("swarm") {
		if once {
			return invalid("--once requires --swarm ID")
		}
		return nil
	}
	swarm := object{"id": strings.TrimSpace(id)}
	if once {
		swarm["once"] = true
	}
	p["swarm"] = swarm
	return nil
}

func (a *application) search() *cobra.Command {
	var swarm string
	var index, mode, cursor, since, until, sort string
	var sites, exclude, languages, countries, types []string
	var limit int
	var highlights, urls, online bool
	var x extras
	c := command("search QUERY", "Find web pages, news, papers, people or companies", 1, 1, func(c *cobra.Command, args []string) error {
		if !online && !a.opts.dryRun && legacySearch() {
			return invalid("An older CLI used search for private local data. Pass --online to send this query to Context.dev or run context-dev init --migrate after checking scripts.")
		}
		query, err := a.input(args[0])
		if err != nil {
			return err
		}
		if !slices.Contains([]string{"web", "news", "scholar", "people", "companies"}, index) {
			return invalid("--index must be web, news, scholar, people or companies")
		}
		if limit < 1 || limit > 100 {
			return invalid("--limit must be between 1 and 100")
		}
		if cursor != "" && index == "web" {
			return invalid("The web index has no cursor. Set --limit instead.")
		}
		if urls && (a.opts.json || a.opts.lines || a.opts.selectFields != "") {
			return invalid("--urls produces plain text and cannot be combined with a JSON output mode or --select")
		}
		idx := object{"id": index}
		options := []struct {
			flag, field, valid string
			value              any
		}{
			{"site", "includeDomains", "web,news", sites}, {"exclude-site", "excludeDomains", "web", exclude},
			{"language", "languages", "web,news", languages}, {"country", "countries", "news", countries},
			{"type", "types", "news", types}, {"mode", "mode", "people,companies", mode}, {"sort", "sort", "scholar", sort},
			{"highlights", "highlights", "web,news", object{}},
		}
		for _, s := range options {
			if !c.Flags().Changed(s.flag) || s.flag == "highlights" && !highlights {
				continue
			}
			if !slices.Contains(strings.Split(s.valid, ","), index) {
				return invalid("--%s only works with --index %s", s.flag, s.valid)
			}
			idx[s.field] = s.value
		}
		if since != "" || until != "" {
			if index == "people" || index == "companies" {
				return invalid("Date filters require web, news or scholar")
			}
			dates := object{}
			end := a.now().UTC()
			if until != "" {
				end, err = parseDate(until)
				if err != nil {
					return err
				}
				dates["to"] = until
			}
			if since != "" {
				start, err := parseStart(since, end)
				if err != nil {
					return err
				}
				if start.After(end) {
					return invalid("--since must precede --until")
				}
				dates["from"] = start.Format(time.RFC3339)
			}
			idx["date"] = dates
		}
		p := object{"query": query, "index": idx, "limit": limit}
		if err := applySwarm(c, p, swarm, false); err != nil {
			return err
		}
		if cursor != "" {
			p["cursor"] = cursor
		}
		if err = x.apply(p); err != nil {
			return err
		}
		if index == "news" {
			n := 0
			for _, k := range []string{"includeDomains", "countries", "types", "languages"} {
				if idx[k] != nil {
					n++
				}
			}
			if n > 1 {
				return invalid("News supports one of --site, --country, --type or --language at a time. A date filter can be added.")
			}
		}
		if index == "web" && p["cursor"] != nil {
			return invalid("The web index has no cursor")
		}
		if utf8.RuneCountInString(query) > 500 && idx["mode"] != "ultra" {
			return invalid("Queries over 500 characters require ultra mode on people or companies")
		}
		return a.runData(c.Context(), "search", p, urls)
	})
	c.Example = "  context-dev search \"Stripe webhooks\" --site docs.stripe.com --limit 3\n  context-dev search \"robotics\" --index news --since 7d\n  context-dev search \"compiler optimization\" --index scholar --agent"
	f := c.Flags()
	f.StringVar(&swarm, "swarm", "", "Skip results claimed by this swarm ID for 24 hours (requires sign-in)")
	f.StringVar(&index, "index", "web", "web, news, scholar, people or companies (basic web works anonymously)")
	f.IntVarP(&limit, "limit", "n", 5, "Results per page (1–100, anonymous up to 10)")
	f.StringVar(&cursor, "cursor", "", "Continue with the same query, index and limit")
	f.StringSliceVar(&sites, "site", nil, "Include domains (web or news)")
	f.StringSliceVar(&exclude, "exclude-site", nil, "Exclude domains (web)")
	f.StringSliceVar(&languages, "language", nil, "Language codes (web or news)")
	f.StringSliceVar(&countries, "country", nil, "Publisher countries, such as us,gb (news)")
	f.StringSliceVar(&types, "type", nil, "News coverage types, such as editorial")
	f.StringVar(&since, "since", "", "Start date or age such as 7d or 24h")
	f.StringVar(&until, "until", "", "End date or RFC 3339 timestamp")
	f.StringVar(&mode, "mode", "", "fast or ultra (people or companies)")
	f.StringVar(&sort, "sort", "", "relevance or date_desc (scholar)")
	f.BoolVar(&highlights, "highlights", false, "Include matching passages (web or news, additional credits)")
	f.BoolVar(&urls, "urls", false, "Print only source URLs, one per line")
	f.BoolVar(&online, "online", false, "Confirm web search on a machine with a legacy local search install")
	x.flags(c)
	return dataCommand("search", c)
}

// Only send public HTTP targets. This also protects agent sessions from passing
// common local addresses and presigned links through to a third party.
func publicURL(raw string) (string, error) {
	if strings.IndexFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 || strings.Contains(raw, "\\") {
		return "", invalid("Expected a single public URL")
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, e := url.Parse(raw)
	if e != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Hostname() == "" {
		return "", invalid("Expected an HTTP(S) URL without embedded credentials")
	}
	h := u.Hostname()
	if !strings.Contains(h, ":") {
		h, e = idna.Lookup.ToASCII(h)
		if e != nil {
			return "", invalid("Expected a valid public hostname")
		}
		h = strings.ToLower(strings.TrimSuffix(h, "."))
		if port := u.Port(); port != "" {
			u.Host = h + ":" + port
		} else {
			u.Host = h
		}
	}
	if ip, e := netip.ParseAddr(h); e == nil {
		ip = ip.Unmap()
		if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.Zone() != "" || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) {
			return "", invalid("Private addresses cannot be sent to Context.dev")
		}
	} else {
		// Some URL parsers interpret dotted octal, hex and shortened IPv4 as network addresses.
		// A public DNS name cannot have a numeric final label.
		last := h[strings.LastIndexByte(h, '.')+1:]
		if !strings.Contains(h, ".") || strings.ContainsAny(h, "[]:") || strings.Contains(h, "..") || strings.HasPrefix(h, ".") || len(h) > 253 ||
			strings.Trim(last, "0123456789") == "" || strings.HasPrefix(last, "0x") && strings.Trim(last[2:], "0123456789abcdef") == "" {
			return "", invalid("Expected a public hostname")
		}
		for _, s := range []string{"localhost", "local", "internal", "lan", "home", "home.arpa", "localdomain", "corp", "onion"} {
			if h == s || strings.HasSuffix(h, "."+s) {
				return "", invalid("Private hostnames cannot be sent to Context.dev")
			}
		}
	}
	if port := u.Port(); port != "" {
		n, e := strconv.Atoi(port)
		if e != nil || n < 1 || n > 65535 {
			return "", invalid("Invalid port")
		}
	}
	q, e := url.ParseQuery(u.RawQuery)
	if e != nil {
		return "", invalid("Invalid URL query")
	}
	for k := range q {
		switch strings.ToLower(k) {
		case "signature", "sig", "x-amz-signature", "x-goog-signature", "x-amz-credential", "x-goog-credential", "token", "access_token", "api_key", "api-key", "apikey", "key-pair-id", "auth", "authorization", "password", "secret", "code_verifier", "refresh_token", "id_token", "client_secret":
			return "", invalid("Remove credentials and signatures from the URL")
		}
	}
	u.Fragment = ""
	return u.String(), nil
}

func validateFormats(p object, batch bool) (int, error) {
	fm := obj(p["formats"])
	for _, pair := range [][2]string{{"json", "schema"}, {"highlights", "focus"}, {"parse", "parser"}, {"network", "network-url"}} {
		format, flag := pair[0], pair[1]
		if fm[format] == true && p[format+"Params"] == nil {
			if batch {
				return 0, invalid("%s requires input.data.%sParams in --params", format, format)
			}
			return 0, invalid("%s requires --%s or %sParams", format, flag, format)
		}
	}
	enabled := 0
	for _, v := range fm {
		if v == true {
			enabled++
		}
	}
	if enabled == 0 {
		return 0, invalid("Enable at least one scrape format")
	}
	return enabled, nil
}

// Steps run in the order given. Plain text is an instruction for the page,
// and a JSON object is any other action the API supports.
func browserActions(steps []string) ([]any, error) {
	actions := make([]any, 0, len(steps))
	for _, step := range steps {
		step = strings.TrimSpace(step)
		if step == "" {
			return nil, invalid("--action needs an instruction, such as \"Click Load more\"")
		}
		if !strings.HasPrefix(step, "{") {
			if utf8.RuneCountInString(step) > 500 {
				return nil, invalid("Keep each --action instruction under 500 characters")
			}
			actions = append(actions, object{"type": "perform", "action": step})
			continue
		}
		action, err := jsonObject(step)
		if err != nil {
			return nil, invalid("Expected an --action object such as {\"type\":\"waitFor\",\"selector\":\".results\"}")
		}
		actions = append(actions, action)
	}
	if len(actions) > 5 {
		return nil, invalid("A page accepts up to 5 --action steps")
	}
	return actions, nil
}

const binaryLimitMessage = "Binary data cannot be text-truncated. Omit --agent and --max-chars, then use --output FILE or --json."

func (a *application) scrape() *cobra.Command {
	var swarm string
	var once bool
	var formats, patterns, include, exclude, steps []string
	var focus, schema, parser, wait, country, browserProfile string
	var full, main, stdin, allowPartial bool
	var age time.Duration
	var x extras
	c := command("scrape [URL]", "Read a URL as Markdown or extract specific formats", 0, 1, func(c *cobra.Command, args []string) error {
		if stdin == (len(args) > 0) {
			return invalid("Provide a URL or use --stdin for one URL per line")
		}
		var target string
		var e error
		if !stdin {
			raw, err := a.input(args[0])
			if err != nil {
				return err
			}
			target, e = publicURL(raw)
			if e != nil {
				return e
			}
		}
		fm := object{}
		p := object{"url": target, "formats": fm}
		if err := applySwarm(c, p, swarm, once); err != nil {
			return err
		}
		for _, s := range formats {
			fm[s] = true
		}
		if schema != "" {
			spec, e := jsonObject(schema)
			if e != nil {
				return e
			}
			if spec["type"] != "object" {
				return invalid("--schema must describe a top-level object")
			}
			p["jsonParams"] = object{"schema": spec}
			fm["json"] = true
		}
		if focus != "" {
			p["highlightsParams"] = object{"query": focus}
			fm["highlights"] = true
		}
		if len(patterns) > 0 {
			p["networkParams"] = object{"urls": patterns}
			fm["network"] = true
		}
		if parser != "" {
			p["parseParams"] = object{"type": "prebuilt", "parser": parser}
			fm["parse"] = true
		}
		if full {
			p["screenshotParams"] = object{"area": "fullPage"}
			fm["screenshot"] = true
		}
		if c.Flags().Changed("max-age") {
			if age < 0 {
				return invalid("--max-age cannot be negative")
			}
			p["maxAgeMs"] = age.Milliseconds()
		}
		shared := object{}
		if c.Flags().Changed("main-only") {
			shared["mainContentOnly"] = main
		}
		if len(include) > 0 {
			shared["includeSelectors"] = include
		}
		if len(exclude) > 0 {
			shared["excludeSelectors"] = exclude
		}
		if country != "" {
			shared["country"] = country
		}
		if wait != "" {
			if n, e := strconv.Atoi(wait); e == nil {
				shared["waitFor"] = n
			} else {
				shared["waitFor"] = wait
			}
		}
		if len(steps) > 0 {
			actions, err := browserActions(steps)
			if err != nil {
				return err
			}
			shared["actions"] = actions
		}
		if len(shared) > 0 {
			p["sharedParams"] = shared
		}
		if c.Flags().Changed("allow-partial-formats") {
			p["allowPartialFormats"] = allowPartial
		}
		if e = x.apply(p); e != nil {
			return e
		}
		if len(fm) == 0 {
			fm["markdown"] = true
		}
		if _, ok := obj(p["sharedParams"])["profile"]; ok {
			return invalid("Use --browser-profile ID to reuse a saved session with an API key. Login details are not accepted")
		}
		if c.Flags().Changed("browser-profile") {
			if p["swarm"] != nil {
				return invalid("Swarm scrapes cannot use a browser profile")
			}
			if stdin || args[0] == "-" || a.opts.anonymous || a.opts.profile != "" {
				return invalid("--browser-profile requires one explicit HTTPS URL and CONTEXT_DEV_API_KEY")
			}
			if err := useBrowserProfile(p, browserProfile); err != nil {
				return err
			}
		}
		if _, specified := p["allowPartialFormats"]; !specified && a.opts.agent && mixedScrape(fm) {
			p["allowPartialFormats"] = true
		}
		enabled, err := validateFormats(p, false)
		if err != nil {
			return err
		}
		if fm["bytes"] == true || fm["screenshot"] == true {
			if a.opts.max > 0 && !a.opts.dryRun && !keyless("scrape", p) {
				return invalid(binaryLimitMessage)
			}
			if enabled == 1 && !a.opts.json && !a.opts.lines && a.terminal && (a.opts.output == "" || a.opts.output == "-") && !a.opts.dryRun {
				return invalid("Use --output FILE or redirect binary output")
			}
		}
		if stdin {
			if fm["bytes"] == true || fm["screenshot"] == true {
				return invalid("Use batches submit for multiple binary results")
			}
			return a.scrapeLines(c.Context(), p)
		}
		return a.runData(c.Context(), "scrape", p, false)
	})
	c.Example = "  context-dev scrape example.com\n  context-dev scrape example.com --format markdown,images --json\n  context-dev scrape example.com --full-page -o page.png\n  context-dev scrape example.com --schema @fields.json\n  context-dev scrape example.com --action \"Click the Pricing tab\" --action '{\"type\":\"waitFor\",\"selector\":\".price\"}'\n  context-dev search \"Stripe webhooks\" --urls | context-dev scrape --stdin --jsonl"
	f := c.Flags()
	f.BoolVar(&allowPartial, "allow-partial-formats", false, "Keep supported keyless outputs when other formats require a key (automatic with --agent)")
	f.BoolVar(&stdin, "stdin", false, "Read up to 500 public URLs, one per line. Defaults to JSONL")
	f.StringVar(&browserProfile, "browser-profile", "", "Saved website profile ID for one HTTPS URL (API key only)")
	f.StringSliceVarP(&formats, "format", "f", nil, "markdown (default), html, screenshot, images, bytes, json, highlights, product, parse, network, changes, transcript (YouTube, signed-in only)")
	f.StringVar(&focus, "focus", "", "Extract passages relevant to this question")
	f.StringVar(&schema, "schema", "", "JSON Schema for structured extraction, inline or @file")
	f.StringVar(&parser, "parser", "", "Prebuilt parser name")
	f.StringSliceVar(&patterns, "network-url", nil, "Network URL patterns to capture (additional credits)")
	f.BoolVar(&full, "full-page", false, "Capture a full-page screenshot")
	f.BoolVar(&main, "main-only", false, "Keep main page content only")
	f.StringSliceVar(&include, "include", nil, "Include CSS selectors")
	f.StringSliceVar(&exclude, "exclude", nil, "Exclude CSS selectors")
	f.StringVar(&country, "country", "", "Country code for rendering")
	f.StringArrayVar(&steps, "action", nil, "Browser step to run before reading, such as \"Click Load more\" or a JSON action (repeatable up to 5, 1 extra credit, needs pay as you go or a subscription)")
	f.StringVar(&wait, "wait-for", "", "Wait for a selector or number of milliseconds")
	f.DurationVar(&age, "max-age", 0, "Maximum cache age (explicit 0 forces a fresh fetch)")
	x.flags(c)
	f.StringVar(&swarm, "swarm", "", "Reuse matching public scrapes under this swarm ID for up to 24 hours (requires sign-in)")
	f.BoolVar(&once, "once", false, "Skip the page body on a repeat scrape (requires --swarm)")
	return dataCommand("scrape", c)
}

func (a *application) enrich() *cobra.Command {
	var name, company, city, education string
	var profiles []string
	var x extras
	c := command("enrich [EMAIL]", "Resolve one professional identity (requires login)", 0, 1, func(c *cobra.Command, args []string) error {
		p := object{}
		if len(args) > 0 {
			email, e := a.input(args[0])
			if e != nil {
				return e
			}
			p["email"] = email
		}
		if name != "" {
			words := strings.Fields(name)
			if len(words) < 2 {
				return invalid("Include both first and last name")
			}
			p["name"] = object{"first": words[0], "last": strings.Join(words[1:], " ")}
		}
		if company != "" {
			p["company"] = object{"name": company}
		}
		if city != "" {
			p["location"] = object{"city": city}
		}
		if education != "" {
			p["education"] = []object{{"institution": object{"name": education}}}
		}
		if len(profiles) > 0 {
			urls := make([]any, len(profiles))
			for i, value := range profiles {
				urls[i] = value
			}
			p["social_urls"] = urls
		}
		if e := x.apply(p); e != nil {
			return e
		}
		if urls, ok := p["social_urls"].([]any); ok {
			for i, v := range urls {
				target, e := publicURL(stringVal(v))
				if e != nil {
					return e
				}
				urls[i] = target
			}
		}
		if p["email"] == nil && p["social_urls"] == nil {
			person := obj(p["name"])
			if person["first"] == nil || person["last"] == nil || (p["company"] == nil && p["location"] == nil && p["education"] == nil) {
				return invalid("Provide an email, --profile-url, or --name with --company, --location or --education")
			}
		}
		return a.runData(c.Context(), "enrich", p, false)
	})
	f := c.Flags()
	f.StringVar(&name, "name", "", "First and last name")
	f.StringVar(&company, "company", "", "Company name")
	f.StringVar(&city, "location", "", "City")
	f.StringVar(&education, "education", "", "School name")
	f.StringSliceVar(&profiles, "profile-url", nil, "Public professional profile URL")
	c.Example = "  context-dev enrich jane@example.com\n  context-dev enrich --name 'Jane Smith' --company Example"
	x.flags(c)
	return dataCommand("enrich", c)
}

func parseDate(s string) (time.Time, error) {
	for _, layout := range []string{"2006-01-02", time.RFC3339} {
		if t, e := time.Parse(layout, s); e == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, invalid("Expected YYYY-MM-DD or an RFC 3339 timestamp")
}
func parseStart(s string, end time.Time) (time.Time, error) {
	if strings.HasSuffix(s, "d") {
		n, e := strconv.Atoi(strings.TrimSuffix(s, "d"))
		if e != nil || n < 1 || n > 36500 {
			return time.Time{}, invalid("Expected a positive number of days")
		}
		return end.AddDate(0, 0, -n), nil
	}
	if d, e := time.ParseDuration(s); e == nil && d > 0 {
		return end.Add(-d), nil
	}
	return parseDate(s)
}

func (a *application) usage() *cobra.Command {
	var balance, filters extras
	c := dataCommand("usage", command("usage", "Check plan, remaining credits, refill and automatic top-up", 0, 0, func(c *cobra.Command, _ []string) error {
		p := object{}
		if err := balance.apply(p); err != nil {
			return err
		}
		return a.runData(c.Context(), "usage", p, false)
	}))
	balance.paramsFlag(c)
	var from, to, since, interval, by string
	history := dataCommand("history", command("history", "Inspect requests and credits over time", 0, 0, func(c *cobra.Command, _ []string) error {
		end := a.now().UTC().Truncate(time.Second)
		var err error
		if to != "" {
			end, err = parseDate(to)
			if err != nil {
				return err
			}
		}
		if from != "" && c.Flags().Changed("since") {
			return invalid("Choose --since or --from")
		}
		var start time.Time
		if from != "" {
			start, err = parseDate(from)
		} else {
			start, err = parseStart(since, end)
		}
		if err != nil {
			return err
		}
		if !start.Before(end) {
			return invalid("Start must precede end")
		}
		if end.Sub(start) > 366*24*time.Hour || interval == "hour" && end.Sub(start) > 7*24*time.Hour {
			return invalid("Usage allows 7 days hourly or 366 days daily/monthly")
		}
		p := object{"from": start.Format(time.RFC3339), "to": end.Format(time.RFC3339), "interval": interval}
		if by != "" {
			field := map[string]string{"endpoint": "path", "key": "key_id", "status": "status_code"}[by]
			if field == "" {
				return invalid("--by must be endpoint, key or status")
			}
			p["group_by"] = field
		}
		if err := filters.apply(p); err != nil {
			return err
		}
		return a.runData(c.Context(), "history", p, false)
	}))
	filters.paramsFlag(history)
	history.Example = "  context-dev usage history --since 7d --by endpoint\n  context-dev usage history --from 2026-10-01 --to 2026-11-01 --json"
	f := history.Flags()
	f.StringVar(&from, "from", "", "Start date or timestamp")
	f.StringVar(&to, "to", "", "Exclusive end date or timestamp (default now)")
	f.StringVar(&since, "since", "7d", "Age or start date")
	f.StringVar(&interval, "interval", "day", "hour, day or month")
	f.StringVar(&by, "by", "", "Group by endpoint, key or status")
	c.AddCommand(history)
	return c
}
