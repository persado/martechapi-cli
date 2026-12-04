package cli

import "github.com/spf13/cobra"

func newEmotionsCmd(g *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "emotions",
		Short: "List Persado's emotions, detect the emotions of a text, or score messages by emotion",
		Long: `List the 15 emotions Persado uses, in 5 families (emotions list), detect the
emotions of one text (emotions detect), or score up to 10 messages by how their
emotional language has performed for an industry and channel (emotions score).`,
	}
	cmd.AddCommand(newEmotionsListCmd(g), newEmotionsDetectCmd(g), newEmotionsScoreCmd(g))
	return cmd
}
