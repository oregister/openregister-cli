// File generated from our OpenAPI spec by Stainless. See CONTRIBUTING.md for details.

package cmd

import (
	"context"
	"fmt"

	"github.com/oregister/openregister-cli/internal/apiquery"
	"github.com/oregister/openregister-cli/internal/requestflag"
	"github.com/oregister/openregister-go/v2"
	"github.com/oregister/openregister-go/v2/option"
	"github.com/tidwall/gjson"
	"github.com/urfave/cli/v3"
)

var searchAutocompleteCompaniesV1 = cli.Command{
	Name:    "autocomplete-companies-v1",
	Usage:   "Autocomplete company search",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "query",
			Usage:     "Text search query to find companies by name.\nExample: \"Descartes Technologies UG\"\n",
			Required:  true,
			QueryPath: "query",
		},
	},
	Action:          handleSearchAutocompleteCompaniesV1,
	HideHelpCommand: true,
}

var searchFindCompaniesV1 = requestflag.WithInnerFlags(cli.Command{
	Name:    "find-companies-v1",
	Usage:   "Search for companies",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]map[string]any]{
			Name:     "filter",
			Usage:    "Filters to filter companies.\n",
			BodyPath: "filters",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "location",
			Usage:    "Location to filter companies.\n",
			BodyPath: "location",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "pagination",
			BodyPath: "pagination",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "query",
			Usage:    "Search query to filter companies.\n",
			BodyPath: "query",
		},
	},
	Action:          handleSearchFindCompaniesV1,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"location": {
		&requestflag.InnerFlag[float64]{
			Name:       "location.latitude",
			Usage:      "Latitude to filter on.\n",
			InnerField: "latitude",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "location.longitude",
			Usage:      "Longitude to filter on.\n",
			InnerField: "longitude",
		},
		&requestflag.InnerFlag[float64]{
			Name:       "location.radius",
			Usage:      "Radius in kilometers to filter on.\nExample: 10\n",
			InnerField: "radius",
		},
	},
	"pagination": {
		&requestflag.InnerFlag[int64]{
			Name:       "pagination.page",
			Usage:      "Page number to return.\n",
			InnerField: "page",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pagination.per-page",
			Usage:      "Number of results per page.\n",
			InnerField: "per_page",
		},
	},
	"query": {
		&requestflag.InnerFlag[string]{
			Name:       "query.value",
			Usage:      "Search query to filter companies.\n",
			InnerField: "value",
		},
	},
})

var searchFindInsolvenciesV1 = requestflag.WithInnerFlags(cli.Command{
	Name:    "find-insolvencies-v1",
	Usage:   "Search for insolvency proceedings",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]map[string]any]{
			Name:     "filter",
			Usage:    "Filters to filter insolvency proceedings.\n",
			BodyPath: "filters",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "pagination",
			BodyPath: "pagination",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "query",
			Usage:    "Search query to filter insolvency proceedings.\n",
			BodyPath: "query",
		},
	},
	Action:          handleSearchFindInsolvenciesV1,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"pagination": {
		&requestflag.InnerFlag[int64]{
			Name:       "pagination.page",
			Usage:      "Page number to return.\n",
			InnerField: "page",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pagination.per-page",
			Usage:      "Number of results per page.\n",
			InnerField: "per_page",
		},
	},
	"query": {
		&requestflag.InnerFlag[string]{
			Name:       "query.value",
			Usage:      "Search query to filter insolvency proceedings.\nMatches against debtor name, case number, administrator name and court.\n",
			InnerField: "value",
		},
	},
})

var searchFindPersonV1 = requestflag.WithInnerFlags(cli.Command{
	Name:    "find-person-v1",
	Usage:   "Search for people",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[[]map[string]any]{
			Name:     "filter",
			Usage:    "Filters to filter people.\n",
			BodyPath: "filters",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "pagination",
			BodyPath: "pagination",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "query",
			Usage:    "Search query to filter people.\n",
			BodyPath: "query",
		},
	},
	Action:          handleSearchFindPersonV1,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"pagination": {
		&requestflag.InnerFlag[int64]{
			Name:       "pagination.page",
			Usage:      "Page number to return.\n",
			InnerField: "page",
		},
		&requestflag.InnerFlag[int64]{
			Name:       "pagination.per-page",
			Usage:      "Number of results per page.\n",
			InnerField: "per_page",
		},
	},
	"query": {
		&requestflag.InnerFlag[string]{
			Name:       "query.value",
			Usage:      "Search query to filter people.\n",
			InnerField: "value",
		},
	},
})

var searchLookupCompanyByURL = cli.Command{
	Name:    "lookup-company-by-url",
	Usage:   "Find company by website URL",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "url",
			Usage:     "Website URL to search for.\nExample: \"https://openregister.de\"\n",
			Required:  true,
			QueryPath: "url",
		},
	},
	Action:          handleSearchLookupCompanyByURL,
	HideHelpCommand: true,
}

var searchMatchCompanyV1 = requestflag.WithInnerFlags(cli.Command{
	Name:    "match-company-v1",
	Usage:   "Match a company",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[map[string]any]{
			Name:     "address",
			Usage:    "Address as known to you, as one line of text or as separate parts.\n",
			BodyPath: "address",
		},
		&requestflag.Flag[string]{
			Name:     "city",
			Usage:    "City of the registered seat (Sitz). Defaults to the address city.\nExample: \"Hamburg\"\n",
			BodyPath: "city",
		},
		&requestflag.Flag[string]{
			Name:     "lei",
			Usage:    "Legal Entity Identifier.\nExample: \"529900G3SW56SHYNPR95\"\n",
			BodyPath: "lei",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Company name as known to you. Legal form suffixes and spelling\nvariants are tolerated.\nExample: \"Mueller Maschinenbau GmbH\"\n",
			BodyPath: "name",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "options",
			Usage:    "How results are returned.\n",
			BodyPath: "options",
		},
		&requestflag.Flag[map[string]any]{
			Name:     "register",
			Usage:    "Register information as known to you, as one line of text or as\nseparate parts.\n",
			BodyPath: "register",
		},
		&requestflag.Flag[string]{
			Name:     "vat-id",
			Usage:    "VAT identification number.\nExample: \"DE123456789\"\n",
			BodyPath: "vat_id",
		},
	},
	Action:          handleSearchMatchCompanyV1,
	HideHelpCommand: true,
}, map[string][]requestflag.HasOuterFlag{
	"address": {
		&requestflag.InnerFlag[string]{
			Name:       "address.city",
			Usage:      "City or locality name.\nExample: \"Berlin\"\n",
			InnerField: "city",
		},
		&requestflag.InnerFlag[string]{
			Name:       "address.street",
			Usage:      "Street name and number.\nExample: \"Musterstraße 1\"\n",
			InnerField: "street",
		},
		&requestflag.InnerFlag[string]{
			Name:       "address.text",
			Usage:      "Address as one line, split into street, postal code and city. The\nseparate parts below take precedence over what is parsed.\nExample: \"Musterstraße 1, 10117 Berlin\"\n",
			InnerField: "text",
		},
		&requestflag.InnerFlag[string]{
			Name:       "address.zip",
			Usage:      "Postal or ZIP code.\nExample: \"10117\"\n",
			InnerField: "zip",
		},
	},
	"options": {
		&requestflag.InnerFlag[int64]{
			Name:       "options.limit",
			Usage:      "Maximum number of candidates to return. Defaults to 5, maximum 20.\n",
			InnerField: "limit",
		},
	},
	"register": {
		&requestflag.InnerFlag[string]{
			Name:       "register.court",
			Usage:      "Court where the company is registered. Official names, common\nabbreviations and aliases are accepted.\nExample: \"Charlottenburg\" for \"Berlin (Charlottenburg)\"\n",
			InnerField: "court",
		},
		&requestflag.InnerFlag[string]{
			Name:       "register.number",
			Usage:      "Registration number in the company register. Leading zeros are ignored.\nExample: \"267645\"\n",
			InnerField: "number",
		},
		&requestflag.InnerFlag[string]{
			Name:       "register.text",
			Usage:      "Register reference as printed on documents.\nExample: \"Amtsgericht München HRB 123456\" or \"HRB 1200 B\"\n",
			InnerField: "text",
		},
		&requestflag.InnerFlag[string]{
			Name:       "register.type",
			Usage:      "Type of company register where the entity is recorded.\nCommon types:\n- HRB: Commercial Register B (limited liability companies, stock corporations)\n- HRA: Commercial Register A (partnerships, sole proprietorships)\n- PR: Partnership Register\n- GnR: Cooperative Register\n- VR: Association Register\n",
			InnerField: "type",
		},
	},
})

func handleSearchAutocompleteCompaniesV1(ctx context.Context, cmd *cli.Command) error {
	client := openregister.NewClient(getDefaultRequestOptions(cmd)...)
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

	params := openregister.SearchAutocompleteCompaniesV1Params{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Search.AutocompleteCompaniesV1(ctx, params, options...)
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
		Title:          "search autocomplete-companies-v1",
		Transform:      transform,
	})
}

func handleSearchFindCompaniesV1(ctx context.Context, cmd *cli.Command) error {
	client := openregister.NewClient(getDefaultRequestOptions(cmd)...)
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

	params := openregister.SearchFindCompaniesV1Params{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Search.FindCompaniesV1(ctx, params, options...)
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
		Title:          "search find-companies-v1",
		Transform:      transform,
	})
}

func handleSearchFindInsolvenciesV1(ctx context.Context, cmd *cli.Command) error {
	client := openregister.NewClient(getDefaultRequestOptions(cmd)...)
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

	params := openregister.SearchFindInsolvenciesV1Params{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Search.FindInsolvenciesV1(ctx, params, options...)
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
		Title:          "search find-insolvencies-v1",
		Transform:      transform,
	})
}

func handleSearchFindPersonV1(ctx context.Context, cmd *cli.Command) error {
	client := openregister.NewClient(getDefaultRequestOptions(cmd)...)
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

	params := openregister.SearchFindPersonV1Params{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Search.FindPersonV1(ctx, params, options...)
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
		Title:          "search find-person-v1",
		Transform:      transform,
	})
}

func handleSearchLookupCompanyByURL(ctx context.Context, cmd *cli.Command) error {
	client := openregister.NewClient(getDefaultRequestOptions(cmd)...)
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

	params := openregister.SearchLookupCompanyByURLParams{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Search.LookupCompanyByURL(ctx, params, options...)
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
		Title:          "search lookup-company-by-url",
		Transform:      transform,
	})
}

func handleSearchMatchCompanyV1(ctx context.Context, cmd *cli.Command) error {
	client := openregister.NewClient(getDefaultRequestOptions(cmd)...)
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

	params := openregister.SearchMatchCompanyV1Params{}

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Search.MatchCompanyV1(ctx, params, options...)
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
		Title:          "search match-company-v1",
		Transform:      transform,
	})
}
