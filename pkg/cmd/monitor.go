// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/context-dot-dev/context-dev-cli/internal/apiquery"
	"github.com/context-dot-dev/context-dev-cli/internal/requestflag"
	"github.com/context-dot-dev/context-go-sdk/v2"
	"github.com/context-dot-dev/context-go-sdk/v2/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var monitorsCreate = requestflag.WithInnerFlags(cli.Command{
	Name:    "create",
	Usage:   "Get alerted when a page, a sitemap, search results, or data on a site changes.\nCheck as often as every 10 minutes and get a webhook for every change.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Display name for the monitor.",
			Required: true,
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "target",
			Usage:    "What to watch: a page, a sitemap, data extracted from a site, or web search results.",
			Required: true,
			BodyPath: "target",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "change-detection",
			Usage:    "How changes are judged. Defaults to `semantic` for extract targets, search targets, and pages with `instructions`; otherwise `exact`. Sitemaps support only `exact`, and extract targets only `semantic`.",
			BodyPath: "change_detection",
		},
		&requestflag.Flag[string]{
			Name:     "mode",
			Usage:    "Monitor category. Always `web`.",
			BodyPath: "mode",
		},
		&requestflag.Flag[[]string]{
			Name:     "policy",
			Usage:    "IDs of access policies to apply to every run. Access policies must be enabled for your organization.",
			BodyPath: "policies",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "schedule",
			Usage:    "Run at a fixed interval, anywhere from every 10 minutes to once a year.",
			BodyPath: "schedule",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "Labels for grouping monitors. Filter monitors, changes, and credit usage by tag.",
			BodyPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "webhook",
			Usage:    "Webhook that receives monitor events. `null` when no webhook is configured.",
			BodyPath: "webhook",
		},
	},
	Action:          handleMonitorsCreate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"schedule": {
		&requestflag.InnerFlag[int64]{
			Name:       "schedule.frequency",
			Usage:      "Number of `unit`s between runs, such as `6` with `hours`. The total must be between 10 minutes and 1 year.",
			InnerField: "frequency",
		},
		&requestflag.InnerFlag[string]{
			Name:       "schedule.type",
			Usage:      "Use `interval` to run on a repeating schedule.",
			InnerField: "type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "schedule.unit",
			Usage:      "Time unit for `frequency`.",
			InnerField: "unit",
		},
	},
	"webhook": {
		&requestflag.InnerFlag[string]{
			Name:       "webhook.url",
			Usage:      "Public HTTP(S) URL that receives events. Slack and GovSlack webhook URLs get formatted messages.",
			InnerField: "url",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "webhook.events",
			Usage:      "Events to send. Defaults to `change.detected`. Add `run.completed` to hear about every completed run, even when nothing changed.",
			InnerField: "events",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "webhook.retry",
			Usage:      "Automatic retry settings. Pass `{}` for the default schedule.",
			InnerField: "retry",
		},
		&requestflag.InnerFlag[string]{
			Name:       "webhook.secret",
			Usage:      "Secret for verifying deliveries. Returned only to API keys with full access or the `monitors:write` permission.",
			InnerField: "secret",
		},
	},
})

var monitorsRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "See what a monitor is watching, whether it's healthy, and the baseline it\ncompares against.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "monitor-id",
			Usage:     "ID of the monitor.",
			Required:  true,
			PathParam: "monitor_id",
		},
	},
	Action:          handleMonitorsRetrieve,
	HideHelpCommand: true,
}

var monitorsUpdate = requestflag.WithInnerFlags(cli.Command{
	Name:    "update",
	Usage:   "Change what you watch, how often, or who gets alerted. Pause and resume any\ntime.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "monitor-id",
			Usage:     "ID of the monitor.",
			Required:  true,
			PathParam: "monitor_id",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "change-detection",
			Usage:    "How changes are judged. Defaults to `semantic` for extract targets, search targets, and pages with `instructions`; otherwise `exact`. Sitemaps support only `exact`, and extract targets only `semantic`.",
			BodyPath: "change_detection",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Display name for the monitor.",
			BodyPath: "name",
		},
		&requestflag.Flag[[]string]{
			Name:     "policy",
			Usage:    "IDs of access policies to apply to every run. Send an empty list to remove them. Access policies must be enabled for your organization.",
			BodyPath: "policies",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "schedule",
			Usage:    "Run at a fixed interval, anywhere from every 10 minutes to once a year.",
			BodyPath: "schedule",
		},
		&requestflag.Flag[string]{
			Name:     "status",
			Usage:    "`paused` stops scheduled runs. `active` resumes them and runs the monitor promptly.",
			BodyPath: "status",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "Labels for grouping monitors. Filter monitors, changes, and credit usage by tag.",
			BodyPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "target",
			Usage:    "What to watch: a page, a sitemap, data extracted from a site, or web search results.",
			BodyPath: "target",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "webhook",
			Usage:    "Set to `null` to remove the webhook. Changing `url` generates a new secret.",
			BodyPath: "webhook",
		},
	},
	Action:          handleMonitorsUpdate,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"schedule": {
		&requestflag.InnerFlag[int64]{
			Name:       "schedule.frequency",
			Usage:      "Number of `unit`s between runs, such as `6` with `hours`. The total must be between 10 minutes and 1 year.",
			InnerField: "frequency",
		},
		&requestflag.InnerFlag[string]{
			Name:       "schedule.type",
			Usage:      "Use `interval` to run on a repeating schedule.",
			InnerField: "type",
		},
		&requestflag.InnerFlag[string]{
			Name:       "schedule.unit",
			Usage:      "Time unit for `frequency`.",
			InnerField: "unit",
		},
	},
	"webhook": {
		&requestflag.InnerFlag[string]{
			Name:       "webhook.url",
			Usage:      "Public HTTP(S) URL that receives events. Slack and GovSlack webhook URLs get formatted messages.",
			InnerField: "url",
		},
		&requestflag.InnerFlag[[]string]{
			Name:       "webhook.events",
			Usage:      "Events to send. Defaults to `change.detected`. Add `run.completed` to hear about every completed run, even when nothing changed.",
			InnerField: "events",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "webhook.retry",
			Usage:      "Automatic retry settings. Pass `{}` for the default schedule.",
			InnerField: "retry",
		},
		&requestflag.InnerFlag[string]{
			Name:       "webhook.secret",
			Usage:      "Secret for verifying deliveries. Returned only to API keys with full access or the `monitors:write` permission.",
			InnerField: "secret",
		},
	},
})

var monitorsList = cli.Command{
	Name:    "list",
	Usage:   "See everything you're watching, newest first. Search by name, URL, or\ninstructions, and filter by status, type, or tag.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "change-detection-type",
			Usage:     "Filter by change detection type.",
			QueryPath: "change_detection_type",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Cursor from the previous page's `next_cursor`. Omit for the first page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of monitors to return per page. Defaults to 25.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "q",
			Usage:     "Text to search for in the fields listed in `search_by`.",
			QueryPath: "q",
		},
		&requestflag.Flag[any]{
			Name:      "search-by",
			Usage:     "Comma-separated fields to search with `q`. Defaults to all. For search monitors, `url` matches the query.",
			QueryPath: "search_by",
		},
		&requestflag.Flag[string]{
			Name:      "search-type",
			Usage:     "How `q` matches. `prefix` (default) matches the start of words and allows one typo. `exact` matches whole words.",
			QueryPath: "search_type",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Filter by monitor status.",
			QueryPath: "status",
		},
		&requestflag.Flag[any]{
			Name:      "tag",
			Usage:     "Comma-separated tags. Returns monitors that have any of them.",
			QueryPath: "tags",
		},
		&requestflag.Flag[string]{
			Name:      "target-type",
			Usage:     "Filter by target type.",
			QueryPath: "target_type",
		},
	},
	Action:          handleMonitorsList,
	HideHelpCommand: true,
}

var monitorsDelete = cli.Command{
	Name:    "delete",
	Usage:   "Delete a monitor along with its runs, changes, and baseline. Future runs and\npending webhook retries stop.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "monitor-id",
			Usage:     "ID of the monitor.",
			Required:  true,
			PathParam: "monitor_id",
		},
	},
	Action:          handleMonitorsDelete,
	HideHelpCommand: true,
}

var monitorsGetCreditUsage = cli.Command{
	Name:    "get-credit-usage",
	Usage:   "See which monitors use the most credits. Filter by tag to split costs by\ncustomer, team, or project.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[any]{
			Name:      "since",
			Usage:     "Count only runs created at or after this time.",
			QueryPath: "since",
		},
		&requestflag.Flag[string]{
			Name:      "tag",
			Usage:     "Only include monitors that currently have this tag. Deleted monitors are left out.",
			QueryPath: "tag",
		},
		&requestflag.Flag[any]{
			Name:      "until",
			Usage:     "Count only runs created at or before this time.",
			QueryPath: "until",
		},
	},
	Action:          handleMonitorsGetCreditUsage,
	HideHelpCommand: true,
}

var monitorsGetLimits = cli.Command{
	Name:            "get-limits",
	Usage:           "See how many monitors you have and how many your plan allows.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleMonitorsGetLimits,
	HideHelpCommand: true,
}

var monitorsListAccountChanges = cli.Command{
	Name:    "list-account-changes",
	Usage:   "See every change across all your monitors in one feed, newest first. Filter by\nmonitor, type, tag, or time.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "change-detection-type",
			Usage:     "Filter by change detection type.",
			QueryPath: "change_detection_type",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Cursor from the previous page's `next_cursor`. Omit for the first page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of changes to return per page. Defaults to 25.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "monitor-id",
			Usage:     "Return only changes from this monitor.",
			QueryPath: "monitor_id",
		},
		&requestflag.Flag[any]{
			Name:      "since",
			Usage:     "Return only changes detected at or after this time.",
			QueryPath: "since",
		},
		&requestflag.Flag[string]{
			Name:      "tag",
			Usage:     "Return only changes that have this tag.",
			QueryPath: "tag",
		},
		&requestflag.Flag[string]{
			Name:      "target-type",
			Usage:     "Filter by target type.",
			QueryPath: "target_type",
		},
		&requestflag.Flag[any]{
			Name:      "until",
			Usage:     "Return only changes detected at or before this time.",
			QueryPath: "until",
		},
	},
	Action:          handleMonitorsListAccountChanges,
	HideHelpCommand: true,
}

var monitorsListAccountRuns = cli.Command{
	Name:    "list-account-runs",
	Usage:   "See every run across all your monitors in one feed, newest first.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Cursor from the previous page's `next_cursor`. Omit for the first page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of runs to return per page. Defaults to 25.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Filter by run status.",
			QueryPath: "status",
		},
	},
	Action:          handleMonitorsListAccountRuns,
	HideHelpCommand: true,
}

var monitorsListChanges = cli.Command{
	Name:    "list-changes",
	Usage:   "See every change a monitor has caught, newest first, with the full diff and\nevidence.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "monitor-id",
			Usage:     "ID of the monitor.",
			Required:  true,
			PathParam: "monitor_id",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Cursor from the previous page's `next_cursor`. Omit for the first page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of changes to return per page. Defaults to 25.",
			QueryPath: "limit",
		},
		&requestflag.Flag[any]{
			Name:      "since",
			Usage:     "Return only changes detected at or after this time.",
			QueryPath: "since",
		},
		&requestflag.Flag[string]{
			Name:      "tag",
			Usage:     "Return only changes that have this tag.",
			QueryPath: "tag",
		},
		&requestflag.Flag[any]{
			Name:      "until",
			Usage:     "Return only changes detected at or before this time.",
			QueryPath: "until",
		},
	},
	Action:          handleMonitorsListChanges,
	HideHelpCommand: true,
}

var monitorsListRuns = cli.Command{
	Name:    "list-runs",
	Usage:   "See every check a monitor has run, newest first, with its status, timing, and\ncredits.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "monitor-id",
			Usage:     "ID of the monitor.",
			Required:  true,
			PathParam: "monitor_id",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Cursor from the previous page's `next_cursor`. Omit for the first page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of runs to return per page. Defaults to 25.",
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Filter by run status.",
			QueryPath: "status",
		},
	},
	Action:          handleMonitorsListRuns,
	HideHelpCommand: true,
}

var monitorsRetrieveChange = cli.Command{
	Name:    "retrieve-change",
	Usage:   "See exactly what changed: a plain-language summary, the diff, the URLs, and the\nevidence behind it.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "change-id",
			Usage:     "ID of the change.",
			Required:  true,
			PathParam: "change_id",
		},
	},
	Action:          handleMonitorsRetrieveChange,
	HideHelpCommand: true,
}

var monitorsRun = cli.Command{
	Name:    "run",
	Usage:   "Check for changes right now, without touching the schedule. Returns a run ID to\npoll.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "monitor-id",
			Usage:     "ID of the monitor.",
			Required:  true,
			PathParam: "monitor_id",
		},
	},
	Action:          handleMonitorsRun,
	HideHelpCommand: true,
}

func handleMonitorsCreate(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorNewParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.New(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors create",
		Transform:      transform,
	})
}

func handleMonitorsRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("monitor-id") && len(unusedArgs) > 0 {
		cmd.Set("monitor-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.Get(ctx, cmd.Value("monitor-id").(string), options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors retrieve",
		Transform:      transform,
	})
}

func handleMonitorsUpdate(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("monitor-id") && len(unusedArgs) > 0 {
		cmd.Set("monitor-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		ApplicationJSON,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorUpdateParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.Update(
		ctx,
		cmd.Value("monitor-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors update",
		Transform:      transform,
	})
}

func handleMonitorsList(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.List(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors list",
		Transform:      transform,
	})
}

func handleMonitorsDelete(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("monitor-id") && len(unusedArgs) > 0 {
		cmd.Set("monitor-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.Delete(ctx, cmd.Value("monitor-id").(string), options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors delete",
		Transform:      transform,
	})
}

func handleMonitorsGetCreditUsage(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorGetCreditUsageParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.GetCreditUsage(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors get-credit-usage",
		Transform:      transform,
	})
}

func handleMonitorsGetLimits(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.GetLimits(ctx, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors get-limits",
		Transform:      transform,
	})
}

func handleMonitorsListAccountChanges(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorListAccountChangesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.ListAccountChanges(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors list-account-changes",
		Transform:      transform,
	})
}

func handleMonitorsListAccountRuns(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()

	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorListAccountRunsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.ListAccountRuns(ctx, params, options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors list-account-runs",
		Transform:      transform,
	})
}

func handleMonitorsListChanges(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("monitor-id") && len(unusedArgs) > 0 {
		cmd.Set("monitor-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorListChangesParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.ListChanges(
		ctx,
		cmd.Value("monitor-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors list-changes",
		Transform:      transform,
	})
}

func handleMonitorsListRuns(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("monitor-id") && len(unusedArgs) > 0 {
		cmd.Set("monitor-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	params := contextdev.MonitorListRunsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.ListRuns(
		ctx,
		cmd.Value("monitor-id").(string),
		params,
		options...,
	)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors list-runs",
		Transform:      transform,
	})
}

func handleMonitorsRetrieveChange(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("change-id") && len(unusedArgs) > 0 {
		cmd.Set("change-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.GetChange(ctx, cmd.Value("change-id").(string), options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors retrieve-change",
		Transform:      transform,
	})
}

func handleMonitorsRun(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("monitor-id") && len(unusedArgs) > 0 {
		cmd.Set("monitor-id", unusedArgs[0])
		unusedArgs = unusedArgs[1:]
	}
	if len(unusedArgs) > 0 {
		return fmt.Errorf("Unexpected extra arguments: %v", unusedArgs)
	}

	options, err := flagOptions(
		cmd,
		apiquery.NestedQueryFormatBrackets,
		apiquery.ArrayQueryFormatComma,
		EmptyBody,
		false,
	)
	if err != nil {
		return err
	}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Monitors.Run(ctx, cmd.Value("monitor-id").(string), options...)
	if err != nil {
		return err
	}

	obj := gjson.ParseBytes(res)
	format := cmd.Root().String("format")
	explicitFormat := cmd.Root().IsSet("format")
	transform := cmd.Root().String("transform")
	return ShowJSON(obj, ShowJSONOpts{
		ExplicitFormat: explicitFormat,
		Format:         format,
		RawOutput:      cmd.Root().Bool("raw-output"),
		Title:          "monitors run",
		Transform:      transform,
	})
}
