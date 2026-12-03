package cli

import (
	"fmt"
	"io"
	"mime"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/spf13/cobra"
)

// probeAssetID stands in for the id of a file not yet uploaded, so the rest of
// the request is validated before anything is sent.
const probeAssetID = "00000000-0000-0000-0000-000000000000"

// creativeCheck is one check of a batch: its asset, and its job or error.
type creativeCheck struct {
	asset string
	job   *api.Job
	err   error
}

func newComplianceCreativeCmd(g *globalFlags) *cobra.Command {
	var (
		cf      complianceFlags
		w       waitFlags
		uploads []string
		file    string
		edit    bool
	)
	cmd := &cobra.Command{
		Use:   "creative [ASSET_ID...]",
		Short: "Check image or PDF creatives against the advertising rules of one market (POST /v1/compliance/creative)",
		Long: fmt.Sprintf(`Check one or more creatives, PNG, JPEG or WebP images or PDF documents of at
most 10 MiB stored as assets, against the advertising rules of one market. Each
check is a job of kind compliance_creative that costs 2 run units and takes
about 20 to 40 seconds. --country is required.

Give asset ids as arguments, or files with --upload (repeatable): each file is
checked locally for type and size, uploaded as an asset, and then checked. The
ids of uploaded assets are printed on stderr; delete them with asset delete when
no longer needed. The asset id %s runs the free sample check.

A failed check does not stop the others; the exit code is 1 if any check
failed. With several checks, a summary follows the results; with -o json the
jobs are printed as a JSON array.`, api.SampleCreative),
		Example: `  persadomapicli compliance creative sample-creative --country US
  persadomapicli compliance creative --upload ad.png --upload terms.pdf --country US -a "Acme Bank"
  persadomapicli compliance creative 0b9a3a8e-5d1f-4c53-9a77-3f2d6c1e8b40 --country GB --min-tier Medium -o json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			req := &api.ComplianceCreativeRequest{}
			if file != "" {
				if err := loadFile(cmd, file, req); err != nil {
					return err
				}
			}
			cf.apply(cmd, complianceFields{channel: &req.Channel, commType: &req.CommunicationType, account: &req.Account,
				products: &req.Products, disclosures: &req.Disclosures, prescreened: &req.IsPrescreened, pii: &req.PIICheck})
			if cmd.Flags().Changed("min-tier") {
				req.MinReportedTier = cf.tier
				for _, t := range api.RiskTiers {
					if strings.EqualFold(cf.tier, t) {
						req.MinReportedTier = t
					}
				}
			}
			var files []assetFile
			if len(uploads) > 0 {
				if edit {
					return fmt.Errorf("--edit cannot be combined with --upload; upload with asset create, then pass the asset id")
				}
				var err error
				if files, err = prepareCreatives(uploads); err != nil {
					return err
				}
			}
			ids := slices.Clone(args)
			if len(ids) > 0 {
				req.AssetID = ids[0]
			}
			probe := len(ids) == 0 && len(files) > 0
			if probe {
				req.AssetID = probeAssetID
			}
			if err := finalize(cmd, edit, "Creative compliance check (POST /v1/compliance/creative)", req, complianceCreativeTemplate); err != nil {
				return err
			}
			switch {
			case len(ids) > 0:
				ids[0] = req.AssetID
			case !probe:
				ids = []string{req.AssetID}
			}
			for _, id := range ids {
				if id != api.SampleCreative && !api.ValidAssetID(id) {
					return fmt.Errorf("%q is not an asset id (a UUID, as printed by asset create or asset list, or %s)", id, api.SampleCreative)
				}
			}
			c, err := g.client()
			if err != nil {
				return err
			}
			var checks []creativeCheck
			for _, af := range files {
				resp, err := uploadOne(cmd, c, af)
				if err != nil {
					if cmd.Context().Err() != nil {
						return err
					}
					checks = append(checks, creativeCheck{asset: af.path, err: fmt.Errorf("upload %s: %w", af.path, err)})
					continue
				}
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "Uploaded %s as asset %s\n", af.path, resp.Value.ID)
				ids = append(ids, resp.Value.ID)
			}
			var raws []string
			for _, id := range ids {
				r := *req
				r.AssetID = id
				job, raw, err := startJob(cmd, w, c, func(wait int) (*api.Response[api.Job], error) {
					return c.ComplianceCreative(cmd.Context(), &r, wait)
				})
				if err != nil && cmd.Context().Err() != nil {
					return err
				}
				checks = append(checks, creativeCheck{asset: id, job: job, err: err})
				if err == nil {
					raws = append(raws, string(raw))
				}
			}
			return printCreativeChecks(cmd, g.output, checks, raws)
		},
	}
	cf.register(cmd, "channel the creative runs in: one of the display channels of catalogue (default: read from the creative)")
	w.register(cmd, true)
	f := cmd.Flags()
	f.StringVar(&cf.tier, "min-tier", "", "report only findings of this tier or higher: "+strings.Join(api.RiskTiers, ", "))
	f.StringArrayVar(&uploads, "upload", nil, "upload this PNG, JPEG, WebP or PDF file as an asset and check it (repeatable)")
	f.StringVarP(&file, "file", "f", "", "read the JSON request from this file (- for stdin)")
	f.BoolVarP(&edit, "edit", "e", false, "fill the request in the built-in editor, starting from the flags given")
	return apiCommand(cmd)
}

// prepareCreatives checks every file's type and size before any is sent.
func prepareCreatives(paths []string) ([]assetFile, error) {
	files, err := prepareAssets(paths)
	if err != nil {
		return nil, err
	}
	var bad []string
	for _, af := range files {
		mt, _, _ := mime.ParseMediaType(af.meta.MimeType)
		if !slices.Contains(api.CreativeMimeTypes, mt) {
			bad = append(bad, fmt.Sprintf("%s: is %s; a creative must be PNG, JPEG, WebP or PDF", af.path, af.meta.MimeType))
		}
		if af.meta.Length > api.MaxCreativeBytes {
			bad = append(bad, fmt.Sprintf("%s: is %d bytes; a creative must be at most %d bytes (10 MiB)", af.path, af.meta.Length, api.MaxCreativeBytes))
		}
	}
	if len(bad) > 0 {
		return nil, fmt.Errorf("cannot check (nothing was sent):\n%s", strings.Join(bad, "\n"))
	}
	return files, nil
}

// printCreativeChecks prints one job as printJob does, or several jobs and a
// summary; failed checks make the command exit 1.
func printCreativeChecks(cmd *cobra.Command, format string, checks []creativeCheck, raws []string) error {
	out, errw := cmd.OutOrStdout(), cmd.ErrOrStderr()
	if len(checks) == 1 {
		if checks[0].err != nil {
			return checks[0].err
		}
		return printJob(out, format, checks[0].job, []byte(raws[0]))
	}
	failed := 0
	for _, ch := range checks {
		if ch.err != nil {
			failed++
			_, _ = fmt.Fprintf(errw, "%s: %v\n", ch.asset, ch.err)
		} else if ch.job.Status == api.JobFailed {
			failed++
		}
	}
	if format == outputJSON {
		if err := printJSON(out, []byte("["+strings.Join(raws, ",")+"]")); err != nil {
			return err
		}
	} else {
		if err := renderCreativeBatch(out, checks); err != nil {
			return err
		}
	}
	if failed > 0 {
		return fmt.Errorf("%d of %d checks failed", failed, len(checks))
	}
	return nil
}

func renderCreativeBatch(w io.Writer, checks []creativeCheck) error {
	n := 0
	for _, ch := range checks {
		if ch.job == nil {
			continue
		}
		if n > 0 {
			_, _ = fmt.Fprintln(w)
		}
		n++
		if err := renderJob(w, ch.job); err != nil {
			return err
		}
	}
	if len(checks) < 2 {
		return nil
	}
	_, _ = fmt.Fprintln(w, "\nSummary")
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "Asset\tJob\tStatus\tRisk")
	for _, ch := range checks {
		job, status, risk := "-", "error", "-"
		if j := ch.job; j != nil {
			job, status = j.ID, j.Status
			if j.Creative != nil {
				risk = creativeRisk(j.Creative)
			}
		}
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", ch.asset, job, status, risk)
	}
	return tw.Flush()
}

func creativeRisk(r *api.ComplianceCreativeResult) string {
	if r.RiskScore == nil {
		return r.RiskLevel
	}
	return fmt.Sprintf("%s (%d)", r.RiskLevel, *r.RiskScore)
}

func complianceCreativeTemplate(r *api.ComplianceCreativeRequest) string {
	help := append([]string{
		"Check an image or PDF creative stored as an asset.",
		"assetId: the asset UUID, as printed by asset create or asset list, or " + api.SampleCreative + " for the free sample.",
		"channel: empty (read from the creative) or one of the display channels of catalogue.",
		"account.name: optional; empty reads the brand from the creative.",
		"minReportedTier: empty or one of " + strings.Join(api.RiskTiers, ", ") + "; findings below it are not listed.",
	}, complianceHelp()...)
	return template(help, object{
		{"piiCheck", r.PIICheck},
		{"assetId", r.AssetID},
		{"channel", r.Channel},
		{"account", complianceAccountTemplate(r.Account)},
		{"communicationType", r.CommunicationType},
		{"products", orEmptyList(r.Products)},
		{"disclosures", orEmptyList(r.Disclosures)},
		{"isPrescreened", r.IsPrescreened},
		{"minReportedTier", r.MinReportedTier},
	})
}

// renderCreative prints the result of a compliance_creative job; its first
// lines go to tw, the job header's writer, so the columns line up.
func renderCreative(w io.Writer, tw *tabwriter.Writer, r *api.ComplianceCreativeResult) error {
	_, _ = fmt.Fprintf(tw, "Asset\t%s\nChannel\t%s\nRisk\t%s\nExplanation\t%s\n", r.AssetID, orDash(r.Channel, "%s"), creativeRisk(r), oneLine(r.Explanation))
	if !r.Complete {
		_, _ = fmt.Fprintln(tw, "Result\tpartial: the job is still running and values can change")
	}
	if r.Notice != nil {
		_, _ = fmt.Fprintf(tw, "Notice\t%s: %s\n", r.Notice.Code, r.Notice.Message)
	}
	if d := r.Detected; d != nil {
		_, _ = fmt.Fprintf(tw, "Detected\tbrand %s; channel %s; type %s; country %s; products %s\n", dashIfEmpty(d.Brand), dashIfEmpty(d.Channel),
			dashIfEmpty(d.CommunicationType), dashIfEmpty(d.Country), dashIfEmpty(strings.Join(d.Products, ", ")))
		fp := "absent"
		if d.FinePrint.Present {
			fp = fmt.Sprintf("present; legibility %s; location %s", dashIfEmpty(d.FinePrint.Legibility), dashIfEmpty(d.FinePrint.Location))
		}
		_, _ = fmt.Fprintf(tw, "Fine print\t%s\n", fp)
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
		_, _ = fmt.Fprintln(tw, "Observation\tRegulation\tRisk\tScore\tContent at issue\tDescription")
		for _, f := range r.Findings {
			_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n", f.ObservationID, f.DisplayName, orDash(f.RiskLevel, "%s"),
				orDash(f.RiskScore, "%d"), oneLine(dashIfEmpty(f.ContentAtIssue)), oneLine(f.Description))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(r.RecommendedDisclosures) > 0 {
		_, _ = fmt.Fprintln(w, "\nRecommended disclosures")
		tw = tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
		_, _ = fmt.Fprintln(tw, "Applies to\tText")
		for _, d := range r.RecommendedDisclosures {
			_, _ = fmt.Fprintf(tw, "%s\t%s\n", dashIfEmpty(strings.Join(d.AppliesTo, ", ")), oneLine(d.Text))
		}
		if err := tw.Flush(); err != nil {
			return err
		}
	}
	if len(r.ExtractedMarketingCopy) > 0 {
		_, _ = fmt.Fprintln(w, "\nCopy read from the creative")
		for _, s := range r.ExtractedMarketingCopy {
			_, _ = fmt.Fprintf(w, "  %s\n", oneLine(s))
		}
	}
	if err := renderRegulations(w, r.RegulationsStatus); err != nil {
		return err
	}
	return renderReminders(w, r.Reminders)
}
