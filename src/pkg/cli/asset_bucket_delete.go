package cli

import (
	"fmt"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

// bucketKeyRequest holds the key argument of "asset bucket delete".
type bucketKeyRequest struct {
	Key string `json:"key"`
}

func (r *bucketKeyRequest) Validate() error {
	if !api.ValidBucketKey(r.Key) {
		return api.ValidationError{{Field: "key", Reason: fmt.Sprintf("%q is not a bucket key: 1 to 63 of a-z, 0-9, '_' and '-', starting with a letter or digit", r.Key)}}
	}
	return nil
}

func bucketDeleteTemplate(r *bucketKeyRequest) string {
	return template([]string{
		"Delete an empty bucket. System buckets cannot be deleted.",
		"key: the bucket key, as printed by asset bucket list.",
	}, object{{"key", r.Key}})
}

func newAssetBucketDeleteCmd(g *globalFlags) *cobra.Command {
	var edit bool
	cmd := &cobra.Command{
		Use:   "delete KEY",
		Short: "Delete an empty bucket (POST /v1/asset/buckets/delete)",
		Long: `Delete bucket KEY. The bucket must hold no assets: move or delete them first.
System buckets cannot be deleted.`,
		Example: `  persadomapicli asset bucket delete q4-briefs`,
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			req := bucketKeyRequest{}
			if len(args) == 1 {
				req.Key = args[0]
			}
			if err := finalize(cmd, edit, "Delete a bucket (POST /v1/asset/buckets/delete)", &req, bucketDeleteTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.DeleteBucket(cmd.Context(), req.Key)
			if err != nil {
				return bucketErr(req.Key, err)
			}
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			tw := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 0, 2, ' ', 0)
			_, _ = fmt.Fprintf(tw, "Key\tDeleted\n%s\t%t\n", resp.Value.Key, resp.Value.Deleted)
			return tw.Flush()
		},
	}
	cmd.Flags().BoolVarP(&edit, "edit", "e", false, "fill the bucket key in the built-in editor")
	return apiCommand(cmd)
}
