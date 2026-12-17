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

var industryRetrieveNaics = requestflag.WithInnerFlags(cli.Command{
	Name:    "retrieve-naics",
	Usage:   "Turn a company's domain or name into NAICS industry codes, with a confidence\nlevel for each.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "input",
			Usage:     "Domain or name of the company to classify.",
			Required:  true,
			QueryPath: "input",
		},
		&requestflag.Flag[int64]{
			Name:      "max-results",
			Usage:     "Maximum number of codes to return, from 1 to 10. Defaults to 5.",
			Default:   5,
			QueryPath: "maxResults",
		},
		&requestflag.Flag[int64]{
			Name:      "min-results",
			Usage:     "Minimum number of codes to return. Defaults to 1.",
			Default:   1,
			QueryPath: "minResults",
		},
		&requestflag.Flag[[]string]{
			Name:      "tag",
			Usage:     "Comma-separated labels, such as `production,team-alpha`. Filter usage and logs by them.",
			QueryPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "timeout-opts",
			Usage:     "How long to wait, and what to return when time runs out.",
			QueryPath: "timeoutOpts",
		},
		&requestflag.Flag[string]{
			Name:      "zdr",
			Usage:     "`enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.",
			Default:   "disabled",
			QueryPath: "zdr",
		},
	},
	Action:          handleIndustryRetrieveNaics,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"timeout-opts": {
		&requestflag.InnerFlag[int64]{
			Name:       "timeout-opts.milliseconds",
			Usage:      "Time limit in milliseconds.",
			InnerField: "milliseconds",
		},
		&requestflag.InnerFlag[string]{
			Name:       "timeout-opts.behavior",
			Usage:      "`fail` returns 408 at the deadline. `return-partial` returns whatever finished in time.",
			InnerField: "behavior",
		},
	},
})

var industryRetrieveSic = requestflag.WithInnerFlags(cli.Command{
	Name:    "retrieve-sic",
	Usage:   "Turn a company's domain or name into SIC industry codes, with a confidence level\nfor each. Choose the original 1987 codes or the latest SEC list.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "input",
			Usage:     "Domain or name of the company to classify.",
			Required:  true,
			QueryPath: "input",
		},
		&requestflag.Flag[int64]{
			Name:      "max-results",
			Usage:     "Maximum number of codes to return, from 1 to 10. Defaults to 5.",
			Default:   5,
			QueryPath: "maxResults",
		},
		&requestflag.Flag[int64]{
			Name:      "min-results",
			Usage:     "Minimum number of codes to return. Defaults to 1.",
			Default:   1,
			QueryPath: "minResults",
		},
		&requestflag.Flag[[]string]{
			Name:      "tag",
			Usage:     "Comma-separated labels, such as `production,team-alpha`. Filter usage and logs by them.",
			QueryPath: "tags",
		},
		&requestflag.Flag[map[string]any]{
			Name:      "timeout-opts",
			Usage:     "How long to wait, and what to return when time runs out.",
			QueryPath: "timeoutOpts",
		},
		&requestflag.Flag[string]{
			Name:      "type",
			Usage:     "SIC list to use: `original_sic` (1987) or `latest_sec` (the current SEC list).",
			Default:   "original_sic",
			QueryPath: "type",
		},
		&requestflag.Flag[string]{
			Name:      "zdr",
			Usage:     "`enabled` turns on zero data retention. Returns 403 `ZDR_NOT_ENABLED` unless your organization has ZDR.",
			Default:   "disabled",
			QueryPath: "zdr",
		},
	},
	Action:          handleIndustryRetrieveSic,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"timeout-opts": {
		&requestflag.InnerFlag[int64]{
			Name:       "timeout-opts.milliseconds",
			Usage:      "Time limit in milliseconds.",
			InnerField: "milliseconds",
		},
		&requestflag.InnerFlag[string]{
			Name:       "timeout-opts.behavior",
			Usage:      "`fail` returns 408 at the deadline. `return-partial` returns whatever finished in time.",
			InnerField: "behavior",
		},
	},
})

func handleIndustryRetrieveNaics(ctx context.Context, cmd *cli.Command) error {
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

	params := contextdev.IndustryGetNaicsParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Industry.GetNaics(ctx, params, options...)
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
		Title:          "industry retrieve-naics",
		Transform:      transform,
	})
}

func handleIndustryRetrieveSic(ctx context.Context, cmd *cli.Command) error {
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

	params := contextdev.IndustryGetSicParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Industry.GetSic(ctx, params, options...)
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
		Title:          "industry retrieve-sic",
		Transform:      transform,
	})
}
