package cli

import (
	"errors"
	"fmt"
	"io"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func newAssetBucketCmd(g *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "bucket",
		Short: "List, create, rename and delete asset buckets",
		Long: `List, create, rename and delete the buckets that hold your assets. Every owner
has three system buckets (default, brand_guidelines, disclosure_library), which
cannot be renamed or deleted, and can create up to 20 of their own.`,
	}
	cmd.AddCommand(newAssetBucketListCmd(g), newAssetBucketCreateCmd(g), newAssetBucketRenameCmd(g), newAssetBucketDeleteCmd(g))
	return cmd
}

func newAssetBucketListCmd(g *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List your buckets, system buckets first (GET /v1/asset/buckets)",
		Example: `  persadomapicli asset bucket list`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.Buckets(cmd.Context())
			if err != nil {
				return err
			}
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			if err := renderBuckets(cmd.OutOrStdout(), resp.Value.Buckets); err != nil {
				return err
			}
			own := 0
			for _, b := range resp.Value.Buckets {
				if !b.System {
					own++
				}
			}
			_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Own buckets: %d of %d\n", own, resp.Value.MaxUserBuckets)
			return nil
		},
	}
	return apiCommand(cmd)
}

func renderBuckets(w io.Writer, bs []api.Bucket) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "Key\tName\tSystem")
	for _, b := range bs {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%t\n", b.Key, b.Name, b.System)
	}
	return tw.Flush()
}

// bucketErr adds the next step to the bucket error codes of the API.
func bucketErr(key string, err error) error {
	var apiErr *api.Error
	if !errors.As(err, &apiErr) {
		return err
	}
	switch apiErr.Code {
	case "not_found":
		return fmt.Errorf("bucket %s not found; list your buckets with: persadomapicli asset bucket list: %w", key, err)
	case "bucket_exists":
		return fmt.Errorf("bucket key %s is taken; choose another --key: %w", key, err)
	case "bucket_limit_reached":
		return fmt.Errorf("you have the most buckets allowed; delete one with: persadomapicli asset bucket delete KEY: %w", err)
	case "bucket_protected":
		return fmt.Errorf("%s is a system bucket and cannot be renamed or deleted: %w", key, err)
	case "bucket_not_empty":
		return fmt.Errorf("bucket %s holds assets; move or delete them first (persadomapicli asset list --bucket %s): %w", key, key, err)
	}
	return err
}
