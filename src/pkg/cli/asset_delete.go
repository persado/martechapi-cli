package cli

import (
	"fmt"
	"strings"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

// assetDeleteRequest holds the ids of "asset delete".
type assetDeleteRequest struct {
	IDs []string `json:"ids"`
}

func (r *assetDeleteRequest) Validate() error {
	var errs api.ValidationError
	if len(r.IDs) == 0 {
		errs = append(errs, api.ErrorDetail{Field: "ids", Reason: "give at least one asset id"})
	}
	for i, id := range r.IDs {
		if !api.ValidAssetID(id) {
			errs = append(errs, api.ErrorDetail{Field: fmt.Sprintf("ids[%d]", i), Reason: fmt.Sprintf("%q is not an asset id (a UUID, as printed by asset create or asset list)", id)})
		}
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}

func assetDeleteTemplate(r *assetDeleteRequest) string {
	ids := r.IDs
	if ids == nil {
		ids = []string{}
	}
	return template([]string{
		"Delete assets. Deletion cannot be undone.",
		"ids: the asset UUIDs, as printed by asset create or asset list.",
	}, object{{"ids", ids}})
}

func newAssetDeleteCmd(g *globalFlags) *cobra.Command {
	var edit bool
	cmd := &cobra.Command{
		Use:   "delete ASSET_ID...",
		Short: "Delete assets (POST /v1/asset/delete)",
		Long: `Delete one or more assets. Deletion cannot be undone.

An id that is not found does not stop the others; failures are listed on stderr
and the exit code is 1 if any delete failed. With -o json the answers are
printed as a JSON array.`,
		Example: `  persadomapicli asset delete 0b9a3a8e-5d1f-4c53-9a77-3f2d6c1e8b40
  persadomapicli asset delete ID1 ID2 ID3 -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			req := assetDeleteRequest{IDs: args}
			if err := finalize(cmd, edit, "Delete assets (POST /v1/asset/delete)", &req, assetDeleteTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			out, errw := cmd.OutOrStdout(), cmd.ErrOrStderr()
			text := g.output != outputJSON
			if text {
				_, _ = fmt.Fprintf(out, "%-36s  %s\n", "ID", "Deleted")
			}
			var (
				raws   []string
				failed int
			)
			for _, id := range req.IDs {
				resp, err := c.DeleteAsset(cmd.Context(), id)
				if err != nil {
					if cmd.Context().Err() != nil {
						return err
					}
					failed++
					_, _ = fmt.Fprintf(errw, "%s: %v\n", id, assetErr(id, err))
					continue
				}
				raws = append(raws, string(resp.Raw))
				if text {
					_, _ = fmt.Fprintf(out, "%-36s  %t\n", resp.Value.ID, resp.Value.Deleted)
				}
			}
			if !text {
				if err := printJSON(out, []byte("["+strings.Join(raws, ",")+"]")); err != nil {
					return err
				}
			}
			if failed > 0 {
				return fmt.Errorf("%d of %d deletes failed", failed, len(req.IDs))
			}
			return nil
		},
	}
	cmd.Flags().BoolVarP(&edit, "edit", "e", false, "fill the asset ids in the built-in editor")
	return apiCommand(cmd)
}
