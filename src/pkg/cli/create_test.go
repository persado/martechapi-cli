package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"text/tabwriter"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/persado/martechapi-cli/src/pkg/editor"
)

func createJob(status, result string) string {
	return `{"id":"` + testJobID + `","kind":"create","status":"` + status + `","createdAt":"c","updatedAt":"u","expiresAt":"e","result":` + result + `}`
}

const createResult = `{"complete":true,"brand":"Acme","industry":"FINANCIAL_SERVICES","channel":"PUSH_NOTIFICATION","displayChannel":null,
"complianceApplicable":true,"campaignId":"spring","notice":{"code":"below_target","message":"Fewer variants."},"variants":[
{"variantId":"v1","rank":1,"touchpoints":{"headline":"15 months at 0%","body":"Then a\nvariable rate."},"performance":38,"compliance":{"risk":"Low Risk","state":"pass"}},
{"variantId":"v2","rank":2,"touchpoints":{"headline":"No fee","body":"Apply."},"performance":null,"compliance":null}]}`

func TestCreate(t *testing.T) {
	offerFile := filepath.Join(t.TempDir(), "offer.txt")
	if err := os.WriteFile(offerFile, []byte("  From a file.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantBody string
		wantOut  []string
		wantErr  string
	}{
		{"flags", []string{"-a", "Acme", "-c", "push_notification", "--offer", "0% APR", "--variants", "2", "--score", "Performance", "--score", "compliance",
			"--campaign-id", "spring", "--context", "ctx", "--always-use", "0%", "--char-limit", "Headline=35"}, 0,
			`{"channel":"PUSH_NOTIFICATION","account":{"name":"Acme"},"brief":{"offer":"0% APR"},"numVariants":2,"scores":["performance","compliance"],"campaignId":"spring","context":"ctx","alwaysUse":["0%"],"characterLimits":{"headline":35}}`,
			[]string{"Campaign  spring", "Notice    below_target: Fewer variants.", "Variants (best first)",
				"Rank  Performance  Compliance  Headline         Body", "1     38           Low Risk    15 months at 0%  Then a / variable rate.", "2     -            -           No fee           Apply."}, ""},
		{"offer file", []string{"-a", "Acme", "-c", "SMS_EMS", "--offer-file", offerFile}, 0,
			`{"channel":"SMS_EMS","account":{"name":"Acme"},"brief":{"offer":"From a file."}}`, nil, ""},
		{"json", []string{"-a", "Acme", "-c", "SMS_EMS", "--offer", "o", "-o", "json"}, 0, "", []string{`"variantId": "v1"`}, ""},
		{"no channel", []string{"-a", "Acme", "--offer", "o"}, 1, "", nil, "channel (--channel/-c): is required"},
		{"no offer", []string{"-a", "Acme", "-c", "SMS_EMS"}, 1, "", nil, "brief.offer (--offer): is required"},
		{"variants 0", []string{"-a", "Acme", "-c", "SMS_EMS", "--offer", "o", "--variants", "0"}, 1, "", nil, "numVariants (--variants): must be 1 to 15"},
		{"bad score", []string{"-a", "Acme", "-c", "SMS_EMS", "--offer", "o", "--score", "brand"}, 1, "", nil, "scores[0] (--score)"},
		{"offer and file", []string{"--offer", "o", "--offer-file", offerFile}, 1, "", nil, "cannot be combined"},
		{"missing offer file", []string{"--offer-file", filepath.Join(t.TempDir(), "none")}, 1, "", nil, "read --offer-file"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			srv, seen := ctJobServer(t, createJob("completed", createResult))
			code, out, errOut := runCLI(append([]string{"create", "--base-url", srv.URL, "--api-key", "pmk_test"}, tc.args...)...)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
			}
			if tc.wantBody != "" {
				if len(*seen) == 0 || (*seen)[0].Path != "/v1/create" || (*seen)[0].Body != tc.wantBody {
					t.Errorf("requests %+v\nwant body %s", *seen, tc.wantBody)
				}
			}
			for _, w := range tc.wantOut {
				if !strings.Contains(out, w) {
					t.Errorf("stdout lacks %q:\n%s", w, out)
				}
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stderr %q lacks %q", errOut, tc.wantErr)
			}
		})
	}

	t.Run("edit", func(t *testing.T) {
		srv, seen := ctJobServer(t, createJob("completed", createResult))
		stubEditor(t, func(_ context.Context, _, text string, v editor.Validator) (string, error) {
			for _, want := range []string{`"channel": ""`, `"offer": "seed"`, `"numVariants": 5`, `"scores": []`} {
				if !strings.Contains(text, want) {
					t.Errorf("template lacks %q:\n%s", want, text)
				}
			}
			good := `{"channel":"SMS_EMS","account":{"name":"A"},"brief":{"offer":"edited"}}`
			return good, v(good)
		})
		code, _, errOut := runCLI("create", "--base-url", srv.URL, "--api-key", "pmk_test", "--offer", "seed", "-e")
		if code != 0 || len(*seen) == 0 || (*seen)[0].Body != `{"channel":"SMS_EMS","account":{"name":"A"},"brief":{"offer":"edited"}}` {
			t.Errorf("code %d seen %+v err %q", code, *seen, errOut)
		}
	})
}

func TestRenderCreate(t *testing.T) {
	tests := []struct {
		name string
		r    api.CreateResult
		want []string
		not  []string
	}{
		{"empty with notice", api.CreateResult{Complete: true, Channel: "SMS_EMS", ComplianceApplicable: true, Notice: &api.Notice{Code: "no_variants", Message: "None."}},
			[]string{"Industry  -", "Campaign  -", "Notice    no_variants: None.", "Variants  none"}, []string{"Rank"}},
		{"partial, compliance not applicable", api.CreateResult{Variants: []api.CreateVariant{{Rank: 1, Touchpoints: api.OrderedTouchpoints{{Key: "subject_line", Text: "t"}},
			Compliance: &api.Compliance{State: "neutral"}}}},
			[]string{"Result      partial", "Compliance  not applicable", "Subject line", "neutral"}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			if err := renderCreate(&b, tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0), &tc.r); err != nil {
				t.Fatal(err)
			}
			for _, w := range tc.want {
				if !strings.Contains(b.String(), w) {
					t.Errorf("output lacks %q:\n%s", w, b.String())
				}
			}
			for _, w := range tc.not {
				if strings.Contains(b.String(), w) {
					t.Errorf("output must not contain %q:\n%s", w, b.String())
				}
			}
		})
	}
}

func TestTouchpointHeader(t *testing.T) {
	for in, want := range map[string]string{"subject_line": "Subject line", "cta": "Cta", "": ""} {
		if got := touchpointHeader(in); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}
