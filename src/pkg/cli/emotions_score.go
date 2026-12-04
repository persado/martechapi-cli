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

func newEmotionsScoreCmd(g *globalFlags) *cobra.Command {
	var (
		flags api.EmotionScoreRequest
		file  string
		edit  bool
	)
	cmd := &cobra.Command{
		Use:   "score",
		Short: "Score messages by the emotion benchmark of an industry and channel (POST /v1/emotions/score)",
		Long: fmt.Sprintf(`Score 1 to %d messages by how their emotional language has performed for an
industry and channel, so that you can rank variants. The call is synchronous and
costs one run unit per message. --industry and --channel are required. The
ADWORD and DIRECT_MAIL channels and the EDUCATION industry have no benchmark;
their scores print as -.

Start from a JSON request with --file, or fill the request in the built-in
editor with --edit. Flags override the file. The messages "Unlock 5%% cash back
on every purchase" and "Your cash back starts today", in that order, run the
free sample.`, api.MaxEmotionMessages),
		Example: `  persadomapicli emotions score --industry FINANCIAL_SERVICES -c EMAIL_SUBJECT \
    -m "Unlock 5% cash back on every purchase" -m "Your cash back starts today"`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			req := &api.EmotionScoreRequest{}
			if file != "" {
				if err := loadFile(cmd, file, req); err != nil {
					return err
				}
			}
			if cmd.Flags().Changed("message") {
				req.Messages = flags.Messages
			}
			applyEmotionFlags(cmd, &req.Industry, &req.Channel, &req.Version, flags.Industry, flags.Channel, flags.Version)
			applyPII(cmd, &req.PIICheck, flags.PIICheck)
			if err := finalize(cmd, edit, "Score messages by emotion (POST /v1/emotions/score)", req, emotionsScoreTemplate); err != nil {
				return err
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			resp, err := c.EmotionScore(cmd.Context(), req)
			if err != nil {
				return err
			}
			printCredits(cmd.ErrOrStderr(), resp.Header)
			if g.output == outputJSON {
				return printJSON(cmd.OutOrStdout(), []byte(resp.Raw))
			}
			return renderEmotionScores(cmd.OutOrStdout(), &resp.Value)
		},
	}
	f := cmd.Flags()
	f.StringArrayVarP(&flags.Messages, "message", "m", nil, fmt.Sprintf("a message to score (repeatable, 1 to %d)", api.MaxEmotionMessages))
	emotionFlags(cmd, &flags.Industry, &flags.Channel, &flags.Version, "(required)", "(required)")
	piiFlag(cmd, &flags.PIICheck)
	f.StringVarP(&file, "file", "f", "", "read the JSON request from this file (- for stdin)")
	f.BoolVarP(&edit, "edit", "e", false, "fill the request in the built-in editor, starting from the flags given")
	return apiCommand(cmd)
}

func emotionsScoreTemplate(r *api.EmotionScoreRequest) string {
	return template([]string{
		fmt.Sprintf("Score messages by emotion. messages: 1 to %d, each 1 to %d characters, not blank.", api.MaxEmotionMessages, api.MaxEmotionText),
		"industry: required, one of " + strings.Join(api.Industries, ", ") + ".",
		"channel: required, one of " + strings.Join(api.Channels, ", ") + ".",
		"version: empty (v1), v1 or v2.",
		piiHelp,
	}, object{{"piiCheck", r.PIICheck}, {"messages", orEmptyList(r.Messages)}, {"industry", r.Industry}, {"channel", r.Channel}, {"version", r.Version}})
}

func renderEmotionScores(w io.Writer, r *api.EmotionScoreResponse) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintf(tw, "Industry\t%s\nChannel\t%s\nVersion\t%s\n", r.Industry, r.Channel, r.Version)
	if r.Notice != nil {
		_, _ = fmt.Fprintf(tw, "Notice\t%s: %s\n", r.Notice.Code, r.Notice.Message)
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(w)
	tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "#\tEmotion score\tWin rate score\tCoverage\tBenchmark\tTop emotion\tConfidence\tText")
	for i, it := range r.Results {
		_, _ = fmt.Fprintf(tw, "%d\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n", i+1, num(it.EmotionScore), num(it.WinRateScore),
			strconv.FormatFloat(it.Coverage, 'f', -1, 64), orDash(it.Benchmark, "%s"), it.TopEmotion,
			strconv.FormatFloat(it.Confidence, 'f', -1, 64), oneLine(it.Text))
	}
	return tw.Flush()
}
