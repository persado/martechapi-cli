package cli

import (
	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func bucketRenameTemplate(b *api.BucketRename) string {
	return template([]string{
		"Rename a bucket. The key stays the same; system buckets cannot be renamed.",
		"key: the bucket key, as printed by asset bucket list.",
		"name: the new display name, 1 to 64 characters.",
	}, object{{"key", b.Key}, {"name", b.Name}})
}

func newAssetBucketRenameCmd(g *globalFlags) *cobra.Command {
	var edit bool
	cmd := &cobra.Command{
		Use:     "rename KEY NAME",
		Short:   "Rename a bucket (POST /v1/asset/buckets/rename)",
		Long:    `Give bucket KEY the display name NAME. The key does not change.`,
		Example: `  persadomapicli asset bucket rename q4-briefs "Q4 2026 briefs"`,
		Args:    cobra.MaximumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := api.BucketRename{}
			if len(args) > 0 {
				req.Key = args[0]
			}
			if len(args) > 1 {
				req.Name = args[1]
			}
			if err := finalize(cmd, edit, "Rename a bucket (POST /v1/asset/buckets/rename)", &req, bucketRenameTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.RenameBucket(cmd.Context(), &req)
			if err != nil {
				return bucketErr(req.Key, err)
			}
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			return renderBuckets(cmd.OutOrStdout(), []api.Bucket{resp.Value})
		},
	}
	cmd.Flags().BoolVarP(&edit, "edit", "e", false, "fill the rename in the built-in editor, starting from the arguments given")
	return apiCommand(cmd)
}
