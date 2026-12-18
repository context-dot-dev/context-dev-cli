package cli

import (
	"strings"
	"time"

	"github.com/spf13/cobra"
)

type pagination struct {
	limit  int
	cursor string
}

func (o *pagination) flags(c *cobra.Command) {
	c.Flags().IntVarP(&o.limit, "limit", "n", 25, "Items per page (1–100)")
	c.Flags().StringVar(&o.cursor, "cursor", "", "Continue with next_cursor and the same filters")
}
func (o pagination) apply(p object) {
	p["limit"] = o.limit
	if o.cursor != "" {
		p["cursor"] = o.cursor
	}
}

type period struct{ since, until string }

func (t *period) flags(c *cobra.Command) {
	c.Flags().StringVar(&t.since, "since", "", "Start date, timestamp or age such as 24h")
	c.Flags().StringVar(&t.until, "until", "", "End date or timestamp")
}

func (t period) apply(now time.Time, p object, from, to string) error {
	end := now
	var e error
	if t.until != "" {
		end, e = parseDate(t.until)
		if e != nil {
			return e
		}
		p[to] = end.Format(time.RFC3339Nano)
	}
	if t.since != "" {
		start, e := parseStart(t.since, end)
		if e != nil {
			return e
		}
		if start.After(end) {
			return invalid("--since must precede --until")
		}
		p[from] = start.Format(time.RFC3339Nano)
	}
	return nil
}
func put(p object, key, value string) {
	if value != "" {
		p[key] = value
	}
}

func (a *application) mutation(c *cobra.Command) *cobra.Command {
	c.Flags().BoolVar(&a.opts.yes, "yes", false, "Confirm this action without prompting")
	return c
}

func (a *application) byID(name, use, short string) *cobra.Command {
	c := command(use, short, 1, 1, func(c *cobra.Command, args []string) error {
		return a.runData(c.Context(), name, object{}, false, args...)
	})
	return dataCommand(name, c)
}

func (a *application) browser() *cobra.Command {
	root := &cobra.Command{Use: "browser", Short: "List saved website sign-ins (API key only)"}
	var pages pagination
	c := dataCommand("profiles", command("profiles", "List saved website profiles by ID, description and creation time", 0, 0, func(c *cobra.Command, _ []string) error {
		p := object{}
		pages.apply(p)
		return a.runData(c.Context(), "profiles", p, false)
	}))
	pages.flags(c)
	c.Example = "  context-dev browser profiles --limit 10\n  context-dev browser profiles --select id,created_at --jsonl"
	root.AddCommand(c)
	return root
}
func (a *application) logs() *cobra.Command {
	var path, key, code, query string
	var tags []string
	var page, limit, status int
	var errorsOnly bool
	var dates period
	c := dataCommand("logs", command("logs", "Inspect individual API requests, latency and cost", 0, 0, func(c *cobra.Command, _ []string) error {
		if a.opts.follow && (dates.until != "" || page != 1) {
			return invalid("--follow starts on page 1 and cannot use --until")
		}
		p := object{"page": page, "limit": limit}
		if err := dates.apply(a.now().UTC(), p, "from", "to"); err != nil {
			return err
		}
		put(p, "path", path)
		put(p, "key_id", key)
		put(p, "error_code", code)
		put(p, "search", query)
		if c.Flags().Changed("status") {
			p["status_code"] = status
		}
		if errorsOnly {
			p["errors_only"] = true
		}
		if len(tags) > 0 {
			p["tags"] = strings.Join(tags, ",")
		}
		return a.runData(c.Context(), "logs", p, false)
	}))
	c.Example = "  context-dev logs --errors --since 1h\n  context-dev logs --follow --errors --jsonl\n  context-dev logs --path /web/scrape --status 429"
	dates.flags(c)
	f := c.Flags()
	f.StringVar(&path, "path", "", "API path, such as /web/scrape")
	f.StringVar(&key, "key-id", "", "Filter by API key identifier")
	f.IntVar(&status, "status", 0, "Exact HTTP status code")
	f.StringVar(&code, "error-code", "", "API error code")
	f.BoolVar(&errorsOnly, "errors", false, "Only 4xx or 5xx requests")
	f.StringSliceVar(&tags, "tag", nil, "Filter by request tag")
	f.StringVar(&query, "search", "", "Search the retained request input")
	f.IntVar(&page, "page", 1, "Page number")
	f.IntVarP(&limit, "limit", "n", 50, "Rows per page (1–100)")
	f.BoolVar(&a.opts.follow, "follow", false, "Poll for new requests until interrupted")
	get := a.byID("logGet", "get REQUEST_ID", "Inspect a request by UUID")
	get.Flags().BoolVar(&a.opts.includeBody, "include-body", false, "Include retained request and response bodies, which can contain private data")
	c.AddCommand(get)
	return c
}

func (a *application) feedback() *cobra.Command {
	var category, id, raw string
	var tags []string
	c := a.mutation(dataCommand("feedback", command("feedback NOTE", "Report an issue with a request or URL to Context.dev", 1, 1, func(c *cobra.Command, args []string) error {
		if id == "" && raw == "" {
			return invalid("Provide --request-id or --url")
		}
		note, e := a.input(args[0])
		if e != nil {
			return e
		}
		if args[0] == "-" {
			a.interactive = false
		}
		p := object{"category": category, "note": note}
		put(p, "request_id", id)
		if raw != "" {
			target, e := publicURL(raw)
			if e != nil {
				return e
			}
			p["url"] = target
		}
		if len(tags) > 0 {
			p["tags"] = tags
		}
		return a.runData(c.Context(), "feedback", p, false)
	})))
	c.Example = "  context-dev feedback \"The example uses an old flag\" --category docs_mismatch --url https://docs.context.dev/install-cli --dry-run"
	f := c.Flags()
	f.StringVar(&id, "request-id", "", "Request UUID")
	f.StringVar(&category, "category", "other", "bug, docs_mismatch, friction, feature_gap, quality_degradation, bad_brand or other")
	f.StringVar(&raw, "url", "", "Public URL to report")
	f.StringSliceVar(&tags, "tag", nil, "Request labels")
	return c
}

func (a *application) idempotencyFlag(c *cobra.Command) {
	c.Flags().StringVar(&a.opts.idempotencyKey, "idempotency-key", "", "Use the same unique key to safely retry the same action")
}

func (a *application) webhooks() *cobra.Command {
	var kind, batch, monitor, run, status, since string
	var pages pagination
	var tags []string
	c := dataCommand("webhooks", command("webhooks", "Inspect deliveries for --type batch or --type monitor", 0, 0, func(c *cobra.Command, _ []string) error {
		if batch != "" {
			if kind != "" && kind != "batch" || monitor != "" || run != "" {
				return invalid("Choose one webhook source")
			}
			kind = "batch"
		}
		if monitor != "" || run != "" {
			if kind != "" && kind != "monitor" {
				return invalid("Choose one webhook source")
			}
			kind = "monitor"
		}
		if kind != "batch" && kind != "monitor" {
			return invalid("Specify --type batch or --type monitor, or filter by a source ID")
		}
		p := object{"type": kind}
		pages.apply(p)
		put(p, "batch_id", batch)
		put(p, "monitor_id", monitor)
		put(p, "run_id", run)
		put(p, "status", status)
		if len(tags) > 0 {
			p["tags"] = tags
		}
		if since != "" {
			start, err := parseStart(since, a.now().UTC())
			if err != nil {
				return err
			}
			p["created_after"] = start.Format(time.RFC3339Nano)
		}
		return a.runData(c.Context(), "webhooks", p, false)
	}))
	pages.flags(c)
	c.Example = "  context-dev webhooks --type monitor --status failed\n  context-dev webhooks --batch BATCH_ID --since 24h"
	f := c.Flags()
	f.StringVar(&kind, "type", "", "batch or monitor (inferred from an ID)")
	f.StringVar(&batch, "batch", "", "Limit to a batch ID")
	f.StringVar(&monitor, "monitor", "", "Limit to a monitor ID")
	f.StringVar(&run, "run", "", "Limit to a monitor run")
	f.StringVar(&status, "status", "", "pending, delivering, retrying, delivered, failed or cancelled")
	f.StringVar(&since, "since", "", "Created after this date, timestamp or age")
	f.StringSliceVar(&tags, "tag", nil, "Request labels")
	for _, spec := range []struct{ op, use, description string }{
		{"webhookGet", "get ID", "Inspect a delivery and the next retry"},
		{"webhookAttempts", "attempts ID", "List attempts to deliver a webhook"},
		{"webhookRetry", "retry ID", "Resend the original event to the current endpoint"},
	} {
		var labels []string
		var force bool
		var page pagination
		sub := dataCommand(spec.op, command(spec.use, spec.description, 1, 1, func(c *cobra.Command, args []string) error {
			p := object{}
			if spec.op == "webhookAttempts" {
				page.apply(p)
			}
			if len(labels) > 0 {
				p["tags"] = labels
			}
			if force {
				p["force"] = true
			}
			return a.runData(c.Context(), spec.op, p, false, args...)
		}))
		sub.Flags().StringSliceVar(&labels, "tag", nil, "Request labels")
		if spec.op == "webhookAttempts" {
			page.flags(sub)
		}
		if spec.op == "webhookRetry" {
			a.mutation(sub)
			a.idempotencyFlag(sub)
			sub.Flags().BoolVar(&force, "force", false, "Allow resending a previously successful delivery (still requires confirmation)")
		}
		c.AddCommand(sub)
	}
	return c
}
