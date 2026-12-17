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

var batchRetrieve = cli.Command{
	Name:    "retrieve",
	Usage:   "Track a batch as it runs: pages done, credits used, and download links when it\nfinishes. Results are kept for 180 days.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "batch-id",
			Usage:     "ID of the batch.",
			Required:  true,
			PathParam: "batch_id",
		},
	},
	Action:          handleBatchRetrieve,
	HideHelpCommand: true,
}

var batchList = cli.Command{
	Name:    "list",
	Usage:   "See every batch you've run, newest first. Filter by status or tag, or search by\nID, start URL, or domain.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Cursor from the previous page's `next_cursor`. Omit for the first page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of batches to return per page.",
			Default:   25,
			QueryPath: "limit",
		},
		&requestflag.Flag[string]{
			Name:      "q",
			Usage:     "Text to search for in batch IDs, start URLs, sitemap domains, and tags.",
			QueryPath: "q",
		},
		&requestflag.Flag[string]{
			Name:      "search-type",
			Usage:     "How `q` matches. `prefix` (default) matches the start of a term, for search as you type. `exact` matches whole terms.",
			QueryPath: "search_type",
		},
		&requestflag.Flag[string]{
			Name:      "status",
			Usage:     "Filter by batch status.",
			QueryPath: "status",
		},
		&requestflag.Flag[any]{
			Name:      "tags",
			Usage:     "Comma-separated tags. Returns batches that have any of them.",
			QueryPath: "tags",
		},
	},
	Action:          handleBatchList,
	HideHelpCommand: true,
}

var batchDelete = cli.Command{
	Name:    "delete",
	Usage:   "Permanently delete a finished batch and its results. Its webhook deliveries can\nno longer be retried.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "batch-id",
			Usage:     "ID of the batch.",
			Required:  true,
			PathParam: "batch_id",
		},
	},
	Action:          handleBatchDelete,
	HideHelpCommand: true,
}

var batchCancel = cli.Command{
	Name:    "cancel",
	Usage:   "Stop a batch and get your unused credits back. Pages already in progress finish\nfirst.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "batch-id",
			Usage:     "ID of the batch.",
			Required:  true,
			PathParam: "batch_id",
		},
	},
	Action:          handleBatchCancel,
	HideHelpCommand: true,
}

var batchGetResults = cli.Command{
	Name:    "get-results",
	Usage:   "Read a finished batch's results as JSON, page by page, in the same shape as\n`POST /web/scrape`. Results are kept for 180 days.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "batch-id",
			Usage:     "ID of the batch.",
			Required:  true,
			PathParam: "batch_id",
		},
		&requestflag.Flag[string]{
			Name:      "cursor",
			Usage:     "Cursor from the previous page's `next_cursor`. Omit for the first page.",
			QueryPath: "cursor",
		},
		&requestflag.Flag[int64]{
			Name:      "limit",
			Usage:     "Maximum number of results to return per page. Pages can hold fewer to stay under about 8 MB, so rely on `next_cursor`.",
			Default:   25,
			QueryPath: "limit",
		},
	},
	Action:          handleBatchGetResults,
	HideHelpCommand: true,
}

var batchSubmit = requestflag.WithInnerFlags(cli.Command{
	Name:    "submit",
	Usage:   "Scrape up to 100,000 URLs or crawl a whole site in one request, with every\nScrape Anything format. Get a webhook when it's done.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "input",
			Usage:    "What to scrape: a list of URLs (`scrape`) or a site crawl (`crawl`).",
			Required: true,
			BodyPath: "input",
		},
		&requestflag.Flag[[]string]{
			Name:     "policy",
			Usage:    "IDs of access policies to apply to every page. A URL must pass all of them. Access policies must be enabled for your organization.",
			BodyPath: "policies",
		},
		&requestflag.Flag[[]string]{
			Name:     "tag",
			Usage:    "Tags to store on the batch. Filter `GET /batch/list` by them later.",
			BodyPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "webhook",
			Usage:    "Webhook to notify when the batch finishes. Pass `retry: {}` for automatic retries, or omit `retry` for a single attempt.",
			BodyPath: "webhook",
		},
		&requestflag.Flag[string]{
			Name:       "idempotency-key",
			Usage:      "Unique key for this submission. Retrying with the same key and body returns the original batch instead of a new one.",
			HeaderPath: "Idempotency-Key",
		},
	},
	Action:          handleBatchSubmit,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"webhook": {
		&requestflag.InnerFlag[string]{
			Name:       "webhook.url",
			Usage:      "Public HTTP or HTTPS URL that receives the `batch.completed`, `batch.failed`, or `batch.cancelled` event.",
			InnerField: "url",
		},
		&requestflag.InnerFlag[map[string]any]{
			Name:       "webhook.retry",
			Usage:      "Automatic retry settings. Pass `{}` for the default schedule.",
			InnerField: "retry",
		},
	},
})

func handleBatchRetrieve(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("batch-id") && len(unusedArgs) > 0 {
		cmd.Set("batch-id", unusedArgs[0])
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
	_, err = client.Batch.Get(ctx, cmd.Value("batch-id").(string), options...)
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
		Title:          "batch retrieve",
		Transform:      transform,
	})
}

func handleBatchList(ctx context.Context, cmd *cli.Command) error {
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

	params := contextdev.BatchListParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Batch.List(ctx, params, options...)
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
		Title:          "batch list",
		Transform:      transform,
	})
}

func handleBatchDelete(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("batch-id") && len(unusedArgs) > 0 {
		cmd.Set("batch-id", unusedArgs[0])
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
	_, err = client.Batch.Delete(ctx, cmd.Value("batch-id").(string), options...)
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
		Title:          "batch delete",
		Transform:      transform,
	})
}

func handleBatchCancel(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("batch-id") && len(unusedArgs) > 0 {
		cmd.Set("batch-id", unusedArgs[0])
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
	_, err = client.Batch.Cancel(ctx, cmd.Value("batch-id").(string), options...)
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
		Title:          "batch cancel",
		Transform:      transform,
	})
}

func handleBatchGetResults(ctx context.Context, cmd *cli.Command) error {
	client := contextdev.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("batch-id") && len(unusedArgs) > 0 {
		cmd.Set("batch-id", unusedArgs[0])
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

	params := contextdev.BatchGetResultsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Batch.GetResults(
		ctx,
		cmd.Value("batch-id").(string),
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
		Title:          "batch get-results",
		Transform:      transform,
	})
}

func handleBatchSubmit(ctx context.Context, cmd *cli.Command) error {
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

	params := contextdev.BatchSubmitParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Batch.Submit(ctx, params, options...)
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
		Title:          "batch submit",
		Transform:      transform,
	})
}
