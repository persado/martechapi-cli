package cli

import (
	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func assetUpdateTemplate(u *api.AssetUpdate) string {
	path := any(nil)
	if u.Path != nil {
		path = *u.Path
	}
	return template([]string{
		"Move an asset or change its visibility. Give at least one of path, bucket and visibility.",
		"id: the asset UUID, as printed by asset create or asset list.",
		"path: the new path, such as campaigns/q4/brief.pdf; \"\" moves the asset to the root folder; null keeps it.",
		"bucket: the bucket key to move the asset to, such as brand_guidelines; empty keeps it.",
		"visibility: public or private; empty keeps it. A public asset has a permalink anyone can read.",
	}, object{{"id", u.ID}, {"path", path}, {"bucket", u.Bucket}, {"visibility", u.Visibility}})
}

func newAssetUpdateCmd(g *globalFlags) *cobra.Command {
	var (
		req  api.AssetUpdate
		path string
		edit bool
	)
	cmd := &cobra.Command{
		Use:   "update ASSET_ID",
		Short: "Move an asset or change its visibility (POST /v1/asset/update)",
		Long: `Move an asset to another path or bucket, or make it public or private. Give at
least one of --path, --bucket and --visibility. --path "" moves the asset to the
root folder. A public asset has a permalink that anyone can read without a key.`,
		Example: `  persadomapicli asset update 0b9a3a8e-5d1f-4c53-9a77-3f2d6c1e8b40 --path campaigns/q4/brief.pdf
  persadomapicli asset update 0b9a3a8e-5d1f-4c53-9a77-3f2d6c1e8b40 --bucket brand_guidelines --visibility public`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				req.ID = args[0]
			}
			if cmd.Flags().Changed("path") {
				req.Path = &path
			}
			if err := finalize(cmd, edit, "Update an asset (POST /v1/asset/update)", &req, assetUpdateTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.UpdateAsset(cmd.Context(), &req)
			if err != nil {
				return assetErr(req.ID, err)
			}
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			return renderAssets(cmd.OutOrStdout(), []api.Asset{resp.Value})
		},
	}
	f := cmd.Flags()
	f.StringVar(&path, "path", "", `new path, such as campaigns/q4/brief.pdf ("" moves to the root folder)`)
	f.StringVar(&req.Bucket, "bucket", "", "move to this bucket, such as brand_guidelines")
	f.StringVar(&req.Visibility, "visibility", "", "public or private")
	f.BoolVarP(&edit, "edit", "e", false, "fill the update in the built-in editor, starting from the flags given")
	return apiCommand(cmd)
}
