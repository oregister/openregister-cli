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

var transparenzregisterDeleteCredentialsV1 = cli.Command{
	Name:    "delete-credentials-v1",
	Usage:   "Permanently delete a stored Transparenzregister credential set. The freed slot\ncounts toward the account's credential limit again. Completed extracts stay\nretrievable. Polling an extract that is still processing under this name returns\n`409` until credentials are stored under the same name again.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:      "name",
			Required:  true,
			PathParam: "name",
		},
	},
	Action:          handleTransparenzregisterDeleteCredentialsV1,
	HideHelpCommand: true,
}

var transparenzregisterListCredentialsV1 = cli.Command{
	Name:            "list-credentials-v1",
	Usage:           "List the Transparenzregister credential sets stored for this account, ordered by\nname. Passwords are never returned.",
	Suggest:         true,
	Flags:           []cli.Flag{},
	Action:          handleTransparenzregisterListCredentialsV1,
	HideHelpCommand: true,
}

var transparenzregisterSetCredentialsV1 = cli.Command{
	Name:    "set-credentials-v1",
	Usage:   "Store username and password credentials for accessing the Transparenzregister\nAPI. These credentials will be used for subsequent requests to retrieve company\ndocuments. Credential names are user-scoped; the reserved name `sandbox` cannot\nbe used. Credentials are validated against Transparenzregister before they are\npersisted.",
	Suggest: true,
	Flags: []cli.Flag{
		&requestflag.Flag[string]{
			Name:     "password",
			Usage:    "Password for Transparenzregister API access.\n",
			Required: true,
			BodyPath: "password",
		},
		&requestflag.Flag[string]{
			Name:     "username",
			Usage:    "Username for Transparenzregister API access.\nExample: \"compliance@example.com\"\n",
			Required: true,
			BodyPath: "username",
		},
		&requestflag.Flag[string]{
			Name:     "name",
			Usage:    "Name to identify this set of credentials. Allows storing multiple\nTransparenzregister credentials per user (e.g., for different accounts\nor clients). Defaults to 'default' if not provided.\nCannot be `sandbox` because that name is reserved for test-mode extracts.\nLetters, digits, `_` and `-` only, at most 64 characters.\nExample: \"client_a\"\n",
			Default:  "default",
			BodyPath: "name",
		},
	},
	Action:          handleTransparenzregisterSetCredentialsV1,
	HideHelpCommand: true,
}

func handleTransparenzregisterDeleteCredentialsV1(ctx context.Context, cmd *cli.Command) error {
	client := openregister.NewClient(getDefaultRequestOptions(cmd)...)
	unusedArgs := cmd.Args().Slice()
	if !cmd.IsSet("name") && len(unusedArgs) > 0 {
		cmd.Set("name", unusedArgs[0])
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

	return client.Transparenzregister.DeleteCredentialsV1(ctx, cmd.Value("name").(string), options...)
}

func handleTransparenzregisterListCredentialsV1(ctx context.Context, cmd *cli.Command) error {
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

	var res []byte
	options = append(options, option.WithResponseBodyInto(&res))
	_, err = client.Transparenzregister.ListCredentialsV1(ctx, options...)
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
		Title:          "transparenzregister list-credentials-v1",
		Transform:      transform,
	})
}

func handleTransparenzregisterSetCredentialsV1(ctx context.Context, cmd *cli.Command) error {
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

	params := openregister.TransparenzregisterSetCredentialsV1Params{}

	return client.Transparenzregister.SetCredentialsV1(ctx, params, options...)
}
