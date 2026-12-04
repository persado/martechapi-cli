package cli

import "github.com/spf13/cobra"

func newComplianceCmd(g *globalFlags) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "compliance",
		Short: "Check text copy or an image or PDF creative against the advertising rules of one market",
		Long: `Check text copy (compliance text) or an image or PDF creative (compliance
creative) against the advertising rules of one market: US, GB (or UK), FR or GR.
The checks are decision support, not legal advice; two checks of the same copy
can differ.`,
	}
	cmd.AddCommand(newComplianceTextCmd(g), newComplianceCreativeCmd(g))
	return cmd
}
