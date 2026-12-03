package cli

import (
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func newCreateCmd(g *globalFlags) *cobra.Command {
	var (
		acc                       accountFlags
		w                         waitFlags
		offer, offerFile, context string
		campaignID, file          string
		scores, alwaysUse         []string
		charLimit                 map[string]int
		variants                  int
		edit                      bool
	)
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Write new variants for a channel from a brief (POST /v1/create)",
		Long: fmt.Sprintf(`Write new variants of marketing copy for a channel from a brief, and return them
ranked best first. Unlike optimize, there is no original: --offer (1 to %d
characters, or --offer-file) says what to write about, and --channel is
required. Every touchpoint of the channel is written.

--variants is a target from 1 to %d (default 5). Variants that break a
--char-limit or an --always-use term, or whose compliance risk is high, are
discarded, so fewer can return (notice below_target), or none. No score is
returned unless you ask with --score performance and/or --score compliance.
The server checks the offer, context and terms for personal data and fails the
job if it finds any. A run costs 5 credits.

Start from a JSON request with --file, or fill the request in the built-in
editor with --edit. Flags override the file. The offer "Spring offer for new
cardholders: 0%% intro APR for 15 months, then a variable rate. No annual fee."
runs the free sample.

The run is a job. By default the command waits for it and prints the variants;
--async prints the job id at once (read it later with "persadomapicli job").`, api.MaxCreateOffer, api.MaxCreateVariants),
		Example: `  persadomapicli create -a "Acme Bank" -c PUSH_NOTIFICATION --offer "0% intro APR for 15 months. No annual fee." --score performance --score compliance
  persadomapicli create -a "Acme Bank" -c EMAIL_SUBJECT --offer-file brief.txt --variants 3 --char-limit text=50 --campaign-id spring-cards
  persadomapicli create --edit`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := &api.CreateRequest{}
			if file != "" {
				if err := loadFile(cmd, file, req); err != nil {
					return err
				}
			}
			f := cmd.Flags()
			if f.Changed("offer") && f.Changed("offer-file") {
				return fmt.Errorf("--offer and --offer-file cannot be combined")
			}
			acc.apply(cmd, &req.Channel, &req.DisplayChannel, &req.Account)
			if f.Changed("offer") {
				req.Brief.Offer = offer
			}
			if f.Changed("offer-file") {
				b, err := os.ReadFile(offerFile)
				if err != nil {
					return fmt.Errorf("read --offer-file: %w", err)
				}
				req.Brief.Offer = strings.TrimSpace(string(b))
			}
			if f.Changed("variants") {
				req.NumVariants = &variants
			}
			if f.Changed("score") {
				req.Scores = make([]string, len(scores))
				for i, s := range scores {
					req.Scores[i] = strings.ToLower(strings.TrimSpace(s))
				}
			}
			if f.Changed("campaign-id") {
				req.CampaignID = campaignID
			}
			if f.Changed("context") {
				req.Context = context
			}
			if f.Changed("always-use") {
				req.AlwaysUse = alwaysUse
			}
			if f.Changed("char-limit") {
				req.CharacterLimits = mergeLimits(req.CharacterLimits, charLimit)
			}
			if err := finalize(cmd, edit, "Create request (POST /v1/create)", req, createTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			return runJob(cmd, g, w, c, func(wait int) (*api.Response[api.Job], error) {
				return c.Create(cmd.Context(), req, wait)
			})
		},
	}
	acc.register(cmd)
	w.register(cmd, true)
	f := cmd.Flags()
	f.Lookup("channel").Usage = "channel (required): " + strings.Join(api.Channels, ", ")
	f.StringVar(&offer, "offer", "", fmt.Sprintf("the offer or message to write about (1 to %d characters, no personal data)", api.MaxCreateOffer))
	f.StringVar(&offerFile, "offer-file", "", "read the offer from this text file")
	f.IntVar(&variants, "variants", 0, fmt.Sprintf("how many variants to write, 1 to %d (default 5); fewer can return", api.MaxCreateVariants))
	f.StringArrayVar(&scores, "score", nil, "a score to return on each variant: "+strings.Join(api.CreateScores, " or ")+" (repeatable; default none)")
	f.StringVar(&campaignID, "campaign-id", "", fmt.Sprintf("your reference for the campaign, returned unchanged (1 to %d characters, no personal data)", api.MaxCampaignIDLength))
	f.StringVar(&context, "context", "", fmt.Sprintf("background that guides generation (up to %d characters, no personal data)", api.MaxContextLength))
	f.StringArrayVar(&alwaysUse, "always-use", nil, fmt.Sprintf("a term every variant must contain (repeat for up to %d)", api.MaxAlwaysUse))
	f.StringToIntVar(&charLimit, "char-limit", nil, "maximum length per touchpoint, KEY=N (repeat, or comma-separated)")
	f.StringVarP(&file, "file", "f", "", "read the JSON request from this file (- for stdin)")
	f.BoolVarP(&edit, "edit", "e", false, "fill the request in the built-in editor, starting from the flags given")
	return apiCommand(cmd)
}

func createTemplate(r *api.CreateRequest) string {
	scores := r.Scores
	if scores == nil {
		scores = []string{}
	}
	alwaysUse := r.AlwaysUse
	if alwaysUse == nil {
		alwaysUse = []string{}
	}
	numVariants := 5
	if r.NumVariants != nil {
		numVariants = *r.NumVariants
	}
	help := append([]string{
		"Create variants from a brief: the API writes them for the channel, scores them as asked and ranks them best first.",
		"channel is required: " + strings.Join(api.Channels, ", ") + ".",
		fmt.Sprintf("brief.offer is required: the offer or message to write about, 1 to %d characters, no personal data.", api.MaxCreateOffer),
		fmt.Sprintf("numVariants: a target from 1 to %d; fewer can return.", api.MaxCreateVariants),
		"scores: any of " + strings.Join(api.CreateScores, ", ") + "; empty returns no score.",
		fmt.Sprintf("campaignId: your reference, 1 to %d characters, or empty.", api.MaxCampaignIDLength),
		fmt.Sprintf("context: background that guides generation (up to %d characters, no personal data).", api.MaxContextLength),
		fmt.Sprintf("alwaysUse: up to %d terms (1 to %d characters each) every variant must contain.", api.MaxAlwaysUse, api.MaxAlwaysUseLength),
		"characterLimits: maximum length per touchpoint, such as {\"headline\": 35}.",
	}, accountHelp()...)
	return template(help, object{
		{"channel", r.Channel},
		{"displayChannel", r.DisplayChannel},
		{"account", accountTemplate(r.Account)},
		{"brief", object{{"offer", r.Brief.Offer}}},
		{"numVariants", numVariants},
		{"scores", scores},
		{"campaignId", r.CampaignID},
		{"context", r.Context},
		{"alwaysUse", alwaysUse},
		{"characterLimits", orEmpty(r.CharacterLimits)},
	})
}

// renderCreate prints a create result after the job header in tw.
func renderCreate(w io.Writer, tw *tabwriter.Writer, r *api.CreateResult) error {
	_, _ = fmt.Fprintf(tw, "Brand\t%s\nChannel\t%s\nIndustry\t%s\nCampaign\t%s\n", r.Brand, r.Channel, orDash(r.Industry, "%s"), dashIfEmpty(r.CampaignID))
	if !r.Complete {
		_, _ = fmt.Fprintln(tw, "Result\tpartial: the job is still running and values can change")
	}
	if !r.ComplianceApplicable {
		_, _ = fmt.Fprintln(tw, "Compliance\tnot applicable to this request")
	}
	if r.Notice != nil {
		_, _ = fmt.Fprintf(tw, "Notice\t%s: %s\n", r.Notice.Code, r.Notice.Message)
	}
	if len(r.Variants) == 0 {
		_, _ = fmt.Fprintln(tw, "Variants\tnone")
		return tw.Flush()
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	// The columns follow the touchpoints of the first variant, in the channel's order.
	var keys []string
	for _, tp := range r.Variants[0].Touchpoints {
		keys = append(keys, tp.Key)
	}
	_, _ = fmt.Fprintln(w, "\nVariants (best first)")
	vt := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	header := []string{"Rank", "Performance", "Compliance"}
	for _, k := range keys {
		header = append(header, touchpointHeader(k))
	}
	_, _ = fmt.Fprintln(vt, strings.Join(header, "\t"))
	for _, v := range r.Variants {
		compliance := "-"
		if v.Compliance != nil {
			compliance = orDefault(v.Compliance.Risk, v.Compliance.State)
		}
		row := []string{fmt.Sprint(v.Rank), orDash(v.Performance, "%d"), compliance}
		for _, k := range keys {
			text := "-"
			for _, tp := range v.Touchpoints {
				if tp.Key == k {
					text = oneLine(tp.Text)
				}
			}
			row = append(row, text)
		}
		_, _ = fmt.Fprintln(vt, strings.Join(row, "\t"))
	}
	return vt.Flush()
}

// touchpointHeader turns a touchpoint key such as subject_line into "Subject line".
func touchpointHeader(k string) string {
	k = strings.ReplaceAll(k, "_", " ")
	if k == "" {
		return k
	}
	return strings.ToUpper(k[:1]) + k[1:]
}
