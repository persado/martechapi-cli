package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func newEmotionsListCmd(g *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List the emotions and their families (GET /v1/emotions)",
		Long:    `List the 5 emotion families and the 15 emotions with their definitions. The call is free.`,
		Example: `  persadomapicli emotions list`,
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.EmotionTaxonomy(cmd.Context())
			if err != nil {
				return err
			}
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			return renderTaxonomy(cmd.OutOrStdout(), &resp.Value)
		},
	}
	return apiCommand(cmd)
}

func renderTaxonomy(w io.Writer, t *api.EmotionTaxonomy) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "Family\tName\tEmotions\tDescription")
	for _, f := range t.Families {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", f.Key, f.Name, strings.Join(f.Emotions, ", "), oneLine(f.Description))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(w)
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "Emotion\tFamily\tDefinition\tCues")
	for _, e := range t.Emotions {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", e.Emotion, e.Family, oneLine(e.Definition), dashIfEmpty(strings.Join(e.Cues, " | ")))
	}
	return tw.Flush()
}
