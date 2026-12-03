package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func newComplianceTextCmd(g *globalFlags) *cobra.Command {
	var (
		cf      complianceFlags
		variant string
		file    string
		edit    bool
	)
	cmd := &cobra.Command{
		Use:   "text",
		Short: "Check text copy against the advertising rules of one market (POST /v1/compliance)",
		Long: `Check one variant of text copy against the advertising rules of one market and
print the risk level, the regulations flagged and reminders. The call is
synchronous and costs one run unit. It is a faster check than the one inside
score and optimize, so the level can differ for the same copy.

Give the copy with --variant: plain text for the channel's text touchpoint, or a
JSON object of touchpoints for multi-part channels. --account and --country are
required. Start from a JSON request with --file, or fill the request in the
built-in editor with --edit. Flags override the file.

The sample request is free: channel EMAIL_SUBJECT_BODY with exactly the
touchpoints subject_line "Your new card is waiting", body "Apply in minutes."
and cta "Apply now".`,
		Example: `  persadomapicli compliance text -a "Acme Bank" --country US --variant "Get 0% APR for life"
  persadomapicli compliance text -a "Acme Bank" --country US -c EMAIL_SUBJECT_BODY \
    --variant '{"subject_line":"Your new card is waiting","body":"Apply in minutes.","cta":"Apply now"}'
  persadomapicli compliance text --file request.json -o json`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := &api.ComplianceRequest{}
			if file != "" {
				if err := loadFile(cmd, file, req); err != nil {
					return err
				}
			}
			cf.apply(cmd, complianceFields{channel: &req.Channel, commType: &req.CommunicationType, account: &req.Account,
				products: &req.Products, disclosures: &req.Disclosures, prescreened: &req.IsPrescreened, pii: &req.PIICheck})
			if cmd.Flags().Changed("variant") {
				t, err := parseVariant(variant)
				if err != nil {
					return err
				}
				req.Variant = t
			}
			if err := finalize(cmd, edit, "Text compliance check (POST /v1/compliance)", req, complianceTextTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.Compliance(cmd.Context(), req)
			if err != nil {
				return err
			}
			printCredits(cmd.ErrOrStderr(), resp.Header)
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			return renderCompliance(cmd.OutOrStdout(), &resp.Value)
		},
	}
	cf.register(cmd, "channel: "+strings.Join(api.Channels, ", ")+" (default "+api.DefaultChannel+")")
	f := cmd.Flags()
	f.StringVarP(&variant, "variant", "v", "", "the copy: plain text, or a JSON object of touchpoints")
	f.StringVarP(&file, "file", "f", "", "read the JSON request from this file (- for stdin)")
	f.BoolVarP(&edit, "edit", "e", false, "fill the request in the built-in editor, starting from the flags given")
	return apiCommand(cmd)
}

func complianceTextTemplate(r *api.ComplianceRequest) string {
	variant := r.Variant
	if len(variant) == 0 {
		variant = api.Touchpoints{"text": ""}
	}
	help := append([]string{
		"Check one variant of text copy. The variant maps touchpoint keys of the channel to copy.",
		"channel: one of " + strings.Join(api.Channels, ", ") + ".",
		"account.name: required, the brand the copy is for.",
	}, complianceHelp()...)
	return template(help, object{
		{"piiCheck", r.PIICheck},
		{"channel", orDefault(r.Channel, api.DefaultChannel)},
		{"account", complianceAccountTemplate(r.Account)},
		{"variant", variant},
		{"communicationType", r.CommunicationType},
		{"products", orEmptyList(r.Products)},
		{"disclosures", orEmptyList(r.Disclosures)},
		{"isPrescreened", r.IsPrescreened},
	})
}

func renderCompliance(w io.Writer, r *api.ComplianceResponse) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "Channel\t%s\nCountry\t%s\nRisk\t%s\nAssessment\t%s\n", r.Channel, r.Country, r.RiskLevel, oneLine(r.Assessment))
	if r.Notice != nil {
		_, _ = fmt.Fprintf(tw, "Notice\t%s: %s\n", r.Notice.Code, r.Notice.Message)
	}
	if len(r.Findings) == 0 {
		_, _ = fmt.Fprintln(tw, "Findings\tnone")
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	if len(r.Findings) > 0 {
		_, _ = fmt.Fprintln(w, "\nFindings")
		tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "Regulation\tRisk\tContent\tRationale")
		for _, f := range r.Findings {
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", f.DisplayName, orDash(f.RiskLevel, "%s"),
				dashIfEmpty(strings.Join(f.Content, " | ")), oneLine(orDash(f.Rationale, "%s")))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if err := renderRegulations(w, r.RegulationsStatus); err != nil {
		return err
	}
	return renderReminders(w, r.Reminders)
}
