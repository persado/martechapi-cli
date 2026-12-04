package cli

import (
	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func bucketCreateTemplate(b *api.BucketCreate) string {
	return template([]string{
		"Create a bucket.",
		"name: the display name, 1 to 64 characters; it need not be unique.",
		"key: optional, 1 to 63 of a-z, 0-9, '_' and '-', starting with a letter or digit. Empty derives the key from the name.",
	}, object{{"name", b.Name}, {"key", b.Key}})
}

func newAssetBucketCreateCmd(g *globalFlags) *cobra.Command {
	var (
		req  api.BucketCreate
		edit bool
	)
	cmd := &cobra.Command{
		Use:   "create NAME",
		Short: "Create a bucket (POST /v1/asset/buckets/create)",
		Long: `Create a bucket with display name NAME. Without --key the key is derived from
the name. The key never changes; use it with asset create --bucket.`,
		Example: `  persadomapicli asset bucket create "Q4 briefs"
  persadomapicli asset bucket create "Q4 briefs" --key q4-briefs`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) == 1 {
				req.Name = args[0]
			}
			if err := finalize(cmd, edit, "Create a bucket (POST /v1/asset/buckets/create)", &req, bucketCreateTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.CreateBucket(cmd.Context(), &req)
			if err != nil {
				return bucketErr(req.Key, err)
			}
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			return renderBuckets(cmd.OutOrStdout(), []api.Bucket{resp.Value})
		},
	}
	cmd.Flags().StringVar(&req.Key, "key", "", "bucket key, such as q4-briefs (default: derived from the name)")
	cmd.Flags().BoolVarP(&edit, "edit", "e", false, "fill the bucket in the built-in editor, starting from the arguments given")
	return apiCommand(cmd)
}
