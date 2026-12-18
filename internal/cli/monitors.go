package cli

import (
	"strconv"

	"github.com/spf13/cobra"
)

func (a *application) monitors() *cobra.Command {
	c := a.collection("monitors", "Track pages, sitemaps, extracted data or searches on a schedule")
	c.Example = "  context-dev monitors --status active\n  context-dev monitors create stripe.com/pricing --every 6h --dry-run\n  context-dev monitors changes --since 24h"
	rotate := a.mutation(dataCommand("monitorRotate", command("rotate-secret ID", "Replace the webhook signing secret and save it with -o FILE", 1, 1, func(c *cobra.Command, args []string) error {
		if a.opts.output == "" || a.opts.output == "-" || a.opts.selectFields != "" {
			return invalid("Use -o FILE to save the new signing secret privately")
		}
		a.opts.secretFile = a.opts.output
		a.opts.output = ""
		return a.runData(c.Context(), "monitorRotate", object{}, false, args...)
	})))
	c.AddCommand(a.monitorEdit(true), a.monitorEdit(false), a.monitorRuns(), a.changeFeed(false), a.changeFeed(true), rotate,
		a.byID("monitorGet", "get ID", "Inspect a monitor, its baseline and schedule"),
		a.byID("monitorChange", "change CHANGE_ID", "Inspect one detected change"),
		a.mutation(a.byID("monitorRun", "run ID", "Start one additional check without changing the schedule")),
		a.mutation(a.byID("monitorDelete", "delete ID", "Permanently delete the monitor and its history")),
		dataCommand("monitorLimits", command("limits", "Check account limits for monitors", 0, 0, func(c *cobra.Command, _ []string) error {
			return a.runData(c.Context(), "monitorLimits", object{}, false)
		})))
	return c
}

func schedule(raw string) (object, error) {
	if len(raw) < 2 {
		return nil, invalid("Specify --every as whole minutes, hours or days, such as 30m, 6h or 1d")
	}
	n, err := strconv.Atoi(raw[:len(raw)-1])
	unit := map[byte]string{'m': "minutes", 'h': "hours", 'd': "days"}[raw[len(raw)-1]]
	if err != nil || !validInterval(n, unit) {
		return nil, invalid("--every must be between 10 minutes and 365 days, such as 30m, 6h or 1d")
	}
	return object{"type": "interval", "frequency": n, "unit": unit}, nil
}
func validInterval(n int, unit string) bool {
	minutes := map[string]int{"minutes": 1, "hours": 60, "days": 1440}[unit]
	return n > 0 && n <= 525600 && n*minutes >= 10 && n*minutes <= 525600
}

func (a *application) monitorEdit(create bool) *cobra.Command {
	var x extras
	var kind, name, instructions, when, hook, detect, status string
	op, use, short := "monitorUpdate", "update ID", "Edit a monitor, pause it or resume it"
	if create {
		op, use, short = "monitorCreate", "create TARGET", "Schedule recurring checks and start a paid baseline"
	}
	c := a.mutation(dataCommand(op, command(use, short, 1, 1, func(c *cobra.Command, args []string) error {
		p := object{}
		var ids []string
		if create {
			raw, e := a.input(args[0])
			if e != nil {
				return e
			}
			if args[0] == "-" {
				a.interactive = false
			}
			target := object{"type": kind}
			if kind == "search" {
				target["query"] = raw
			} else {
				target["url"] = raw
			}
			put(target, "instructions", instructions)
			p["target"] = target
			if name == "" {
				label := []rune(raw)
				name = string(label[:min(90, len(label))])
			}
		} else {
			ids = args
			put(p, "status", status)
		}
		put(p, "name", name)
		if when != "" {
			s, e := schedule(when)
			if e != nil {
				return e
			}
			p["schedule"] = s
		}
		if hook != "" {
			p["webhook"] = object{"url": hook}
		}
		if detect != "" {
			p["change_detection"] = object{"type": detect}
		}
		if e := x.apply(p); e != nil {
			return e
		}
		if create && p["schedule"] == nil {
			return invalid("Set --every, for example --every 6h. This creates a recurring monitor")
		}
		if len(p) == 0 {
			return invalid("Specify a change, such as --status paused")
		}
		if e := validateMonitor(p); e != nil {
			return e
		}
		if e := a.validateHook(p, false); e != nil {
			return e
		}
		return a.runData(c.Context(), op, p, false, ids...)
	})))
	x.paramsFlag(c)
	f := c.Flags()
	f.StringVar(&name, "name", "", "Display name")
	f.StringVar(&when, "every", "", "Interval from 10m to 365d, such as 6h")
	f.StringVar(&hook, "webhook", "", "Receive change events at this URL")
	f.StringVar(&a.opts.secretFile, "secret-output", "", "Save the signing secret to a new private file")
	f.StringVar(&detect, "detect", "", "exact or semantic (inferred from the target by default)")
	f.StringSliceVar(&x.tags, "tag", nil, "Monitor labels")
	if create {
		f.StringVar(&kind, "type", "page", "page, search, extract or sitemap")
		f.StringVar(&instructions, "instructions", "", "Specify changes to watch for (required for extract)")
		c.Example = "  context-dev monitors create stripe.com/pricing --every 6h --dry-run\n  context-dev monitors create \"Stripe API release\" --type search --every 1d --name Releases --yes"
	} else {
		f.StringVar(&status, "status", "", "paused to pause or active to resume")
		c.Example = "  context-dev monitors update MONITOR_ID --status paused --dry-run"
	}
	return c
}

func validateMonitor(p object) error {
	if s := obj(p["schedule"]); s != nil && !validInterval(intField(s, "frequency", 0), stringVal(s["unit"])) {
		return invalid("The interval must be between 10 minutes and 365 days")
	}
	t := obj(p["target"])
	if t == nil {
		return nil
	}
	if t["type"] != "search" {
		u, e := publicURL(stringVal(t["url"]))
		if e != nil {
			return e
		}
		t["url"] = u
	}
	method := obj(p["change_detection"])["type"]
	switch t["type"] {
	case "sitemap":
		if method == "semantic" {
			return invalid("Sitemaps only support exact detection")
		}
	case "extract":
		if t["instructions"] == nil || method == "exact" {
			return invalid("Extract requires instructions and semantic detection")
		}
	case "page", "search":
		if method == "exact" && t["instructions"] != nil {
			return invalid("Instructions require semantic detection")
		}
		if t["type"] == "page" && method == "semantic" && t["instructions"] == nil {
			return invalid("Semantic page checks require --instructions")
		}
	}
	return nil
}

func (a *application) monitorRuns() *cobra.Command {
	var status string
	var pages pagination
	c := dataCommand("allRuns", command("runs [ID] [RUN_ID]", "List checks for all monitors, one monitor or a single run", 0, 2, func(c *cobra.Command, args []string) error {
		if len(args) == 2 {
			if status != "" || pages.cursor != "" || c.Flags().Changed("limit") {
				return invalid("List filters cannot be used with a run ID")
			}
			return a.runData(c.Context(), "monitorRunGet", object{}, false, args...)
		}
		p := object{}
		pages.apply(p)
		put(p, "status", status)
		op := "allRuns"
		if len(args) == 1 {
			op = "monitorRuns"
		}
		return a.runData(c.Context(), op, p, false, args...)
	}))
	c.Annotations["variants"] = "monitorRuns monitorRunGet"
	pages.flags(c)
	c.Flags().StringVar(&status, "status", "", "queued, running, completed, failed or skipped")
	return c
}

func (a *application) changeFeed(usage bool) *cobra.Command {
	var dates period
	var pages pagination
	var tag, kind, detect string
	op, use, short, maxArgs := "allChanges", "changes [ID]", "Read changes for one monitor or across the account", 1
	if usage {
		op, use, short, maxArgs = "monitorUsage", "usage", "Inspect monitor credit consumption", 0
	}
	c := dataCommand(op, command(use, short, 0, maxArgs, func(c *cobra.Command, args []string) error {
		p := object{}
		put(p, "tag", tag)
		if err := dates.apply(a.now().UTC(), p, "since", "until"); err != nil {
			return err
		}
		if usage {
			return a.runData(c.Context(), op, p, false)
		}
		if a.opts.follow && (dates.until != "" || pages.cursor != "") {
			return invalid("--follow cannot use --until or --cursor")
		}
		pages.apply(p)
		if len(args) > 0 {
			if kind != "" || detect != "" {
				return invalid("--type and --detect apply to the account-wide feed")
			}
			return a.runData(c.Context(), "monitorChanges", p, false, args...)
		}
		put(p, "target_type", kind)
		put(p, "change_detection_type", detect)
		return a.runData(c.Context(), op, p, false)
	}))
	dates.flags(c)
	c.Flags().StringVar(&tag, "tag", "", "Only include this tag")
	if !usage {
		pages.flags(c)
		c.Annotations["variants"] = "monitorChanges"
		c.Flags().BoolVar(&a.opts.follow, "follow", false, "Poll for new changes until interrupted")
		c.Flags().StringVar(&kind, "type", "", "Filter the account feed by target type")
		c.Flags().StringVar(&detect, "detect", "", "Filter the account feed by detection method")
		c.Example = "  context-dev monitors changes --since 24h --agent\n  context-dev monitors changes MONITOR_ID --follow --jsonl"
	}
	return c
}
