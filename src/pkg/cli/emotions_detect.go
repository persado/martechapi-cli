package cli

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

func newEmotionsDetectCmd(g *globalFlags) *cobra.Command {
	var (
		flags api.EmotionsRequest
		file  string
		edit  bool
	)
	cmd := &cobra.Command{
		Use:   "detect",
		Short: "Detect the emotions of one text (POST /v1/emotions)",
		Long: fmt.Sprintf(`Detect the emotions of one text (1 to %d characters), highest confidence
first. The call is synchronous and costs one run unit. Give --industry and
--channel together to add each emotion's benchmark lift and win rate.

Start from a JSON request with --file, or fill the request in the built-in
editor with --edit. Flags override the file. The text "Your new card is waiting.
Apply in minutes." runs the free sample.`, api.MaxEmotionText),
		Example: `  persadomapicli emotions detect --text "Your new card is waiting. Apply in minutes."
  persadomapicli emotions detect --text "Last chance: 5% cash back ends tonight" --industry FINANCIAL_SERVICES -c EMAIL_SUBJECT --top-k 3`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := &api.EmotionsRequest{}
			if file != "" {
				if err := loadFile(cmd, file, req); err != nil {
					return err
				}
			}
			f := cmd.Flags()
			if f.Changed("text") {
				req.Text = flags.Text
			}
			if f.Changed("top-k") {
				req.TopK = flags.TopK
			}
			if f.Changed("threshold") {
				req.Threshold = flags.Threshold
			}
			applyEmotionFlags(cmd, &req.Industry, &req.Channel, &req.Version, flags.Industry, flags.Channel, flags.Version)
			applyPII(cmd, &req.PIICheck, flags.PIICheck)
			if err := finalize(cmd, edit, "Detect emotions (POST /v1/emotions)", req, emotionsDetectTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.Emotions(cmd.Context(), req)
			if err != nil {
				return err
			}
			printCredits(cmd.ErrOrStderr(), resp.Header)
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			return renderEmotions(cmd.OutOrStdout(), &resp.Value)
		},
	}
	f := cmd.Flags()
	f.StringVarP(&flags.Text, "text", "t", "", fmt.Sprintf("the text to analyse, 1 to %d characters", api.MaxEmotionText))
	f.IntVar(&flags.TopK, "top-k", 0, fmt.Sprintf("how many emotions to return, 1 to %d (default 5)", api.MaxEmotionTopK))
	f.Float64Var(&flags.Threshold, "threshold", 0, "leave out emotions with a confidence below this value, 0 to 1")
	emotionFlags(cmd, &flags.Industry, &flags.Channel, &flags.Version, "(with --channel)", "(with --industry)")
	piiFlag(cmd, &flags.PIICheck)
	f.StringVarP(&file, "file", "f", "", "read the JSON request from this file (- for stdin)")
	f.BoolVarP(&edit, "edit", "e", false, "fill the request in the built-in editor, starting from the flags given")
	return apiCommand(cmd)
}

func emotionsDetectTemplate(r *api.EmotionsRequest) string {
	return template([]string{
		fmt.Sprintf("Detect the emotions of one text. text: 1 to %d characters, not blank.", api.MaxEmotionText),
		fmt.Sprintf("topK: 1 to %d, 0 for the default (5). threshold: 0 to 1.", api.MaxEmotionTopK),
		"industry and channel: both empty, or both set to add benchmark lift and win rate.",
		"industry: one of " + strings.Join(api.Industries, ", ") + ".",
		"channel: one of " + strings.Join(api.Channels, ", ") + ".",
		"version: empty (v1), v1 or v2.",
		piiHelp,
	}, object{{"piiCheck", r.PIICheck}, {"text", r.Text}, {"topK", r.TopK}, {"threshold", r.Threshold},
		{"industry", r.Industry}, {"channel", r.Channel}, {"version", r.Version}})
}

func renderEmotions(w io.Writer, r *api.EmotionsResponse) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "Version\t%s\n", r.Version)
	if r.Notice != nil {
		_, _ = fmt.Fprintf(tw, "Notice\t%s: %s\n", r.Notice.Code, r.Notice.Message)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(w)
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "Emotion\tFamily\tConfidence\tLift\tWin rate\tBenchmark\tDescription")
	for _, e := range r.Emotions {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", e.Emotion, orDash(e.Family, "%s"), strconv.FormatFloat(e.Confidence, 'f', -1, 64),
			num(e.PerformanceLift), num(e.WinRate), orDash(e.Benchmark, "%s"), oneLine(e.Description))
	}
	return tw.Flush()
}
