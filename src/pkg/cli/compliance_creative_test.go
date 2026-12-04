package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/persado/martechapi-cli/src/pkg/editor"
)

const (
	failedCheckID  = "22222222-2222-2222-2222-222222222222"
	uploadedID     = "33333333-3333-3333-3333-333333333333"
	creativeResult = `{"complete":true,"assetId":%q,"channel":null,"riskLevel":"High","riskScore":77,"explanation":"Absolute claims.",
"findings":[{"observationId":"o1","observationSummary":"s","contentAtIssue":"0%% APR forever","regulation":"UDAAP","displayName":"UDAAP","citation":"c","description":"Deceptive.","riskLevel":"High","riskScore":73,"content":"x"}],
"recommendedDisclosures":[{"text":"Add terms.","appliesTo":["o1"]}],"regulationsStatus":{"UDAAP":"flagged"},
"extractedMarketingCopy":["0%% APR forever"],"extractedDisclosures":[],
"detected":{"brand":"Acme","company":"","industry":"","language":"","channel":"","products":["CREDIT_CARDS"],"communicationType":"PROMOTIONAL","country":"US","isPrescreened":null,"finePrint":{"present":true,"legibility":"clear","location":"footer","notes":""}},
"reminders":[],"notice":null}`
)

// creativeServer answers asset uploads and creative checks; it records the
// creative request bodies.
func creativeServer(t *testing.T, bodies *[]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/v1/asset/create":
			_, _ = w.Write([]byte(`{"id":"` + uploadedID + `"}`))
		case "/v1/compliance/creative":
			var buf bytes.Buffer
			_, _ = buf.ReadFrom(r.Body)
			*bodies = append(*bodies, buf.String())
			var req struct{ AssetID string }
			_ = json.Unmarshal(buf.Bytes(), &req)
			switch req.AssetID {
			case missingAssetID:
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"error":{"code":"invalid_request","message":"The request is invalid.","details":[{"field":"assetId","reason":"is not one of your assets"}]}}`))
				return
			case failedCheckID:
				_, _ = w.Write([]byte(`{"id":"job_22222222222222222222222222222222","kind":"compliance_creative","status":"failed","result":null,"error":{"code":"invalid_input","message":"unreadable"}}`))
				return
			}
			result := fmt.Sprintf(creativeResult, req.AssetID)
			_, _ = fmt.Fprintf(w, `{"id":"job_11111111111111111111111111111111","kind":"compliance_creative","status":"completed","result":%s,"error":null}`, result)
		default:
			t.Errorf("path %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestComplianceCreative(t *testing.T) {
	var bodies []string
	srv := creativeServer(t, &bodies)
	dir := t.TempDir()
	t.Chdir(dir)
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	for name, data := range map[string][]byte{"ad.png": png, "notes.txt": []byte("hello")} {
		if err := os.WriteFile(name, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	big, err := os.Create("big.pdf")
	if err != nil {
		t.Fatal(err)
	}
	if err := big.Truncate(api.MaxCreativeBytes + 1); err != nil {
		t.Fatal(err)
	}
	_ = big.Close()

	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "compliance", "creative"}
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantBodies []string
		wantOut    []string
		wantErr    []string
	}{
		{"sample", []string{api.SampleCreative, "--country", "us", "--min-tier", "medium", "--product", "credit_cards"}, 0,
			[]string{`{"assetId":"sample-creative","account":{"country":"US"},"products":["CREDIT_CARDS"],"minReportedTier":"Medium"}`},
			[]string{"Asset        sample-creative", "Risk         High (77)", "Channel      -", "Detected     brand Acme; channel -; type PROMOTIONAL; country US; products CREDIT_CARDS",
				"Fine print   present; legibility clear; location footer", "o1           UDAAP       High  73     0% APR forever", "o1          Add terms.", "  0% APR forever", "UDAAP       flagged"}, nil},
		{"upload", []string{"--upload", "ad.png", "--country", "US"}, 0,
			[]string{`{"assetId":"` + uploadedID + `","account":{"country":"US"}}`}, []string{"Asset        " + uploadedID}, []string{"Uploaded ad.png as asset " + uploadedID}},
		{"batch", []string{api.SampleCreative, missingAssetID, failedCheckID, "--country", "US"}, 1, nil,
			[]string{"Summary", "sample-creative                       job_11111111111111111111111111111111  completed  High (77)",
				missingAssetID + "  -                                     error      -", failedCheckID + "  job_22222222222222222222222222222222  failed     -", "Error    invalid_input: unreadable"},
			[]string{missingAssetID + ": The request is invalid.", "assetId: is not one of your assets", "2 of 3 checks failed"}},
		{"batch json", []string{api.SampleCreative, api.SampleCreative, "--country", "US", "-o", "json"}, 0, nil, []string{"[\n  {", `"kind": "compliance_creative"`}, nil},
		{"single error", []string{missingAssetID, "--country", "US"}, 1, nil, nil, []string{"is not one of your assets"}},
		{"single failed job", []string{failedCheckID, "--country", "US"}, 1, nil, []string{"failed"}, []string{"job failed"}},
		{"local refusal", []string{"--upload", "notes.txt", "--upload", "big.pdf", "--country", "US"}, 1, []string{},
			nil, []string{"cannot check (nothing was sent)", "notes.txt: is text/plain", "big.pdf: is 10485761 bytes"}},
		{"missing file", []string{"--upload", "nope.png", "--country", "US"}, 1, []string{}, nil, []string{"nope.png"}},
		{"no country", []string{api.SampleCreative}, 1, []string{}, nil, []string{"account.country (--country): is required"}},
		{"bad second id", []string{api.SampleCreative, "x", "--country", "US"}, 1, []string{}, nil, []string{`"x" is not an asset id`}},
		{"no asset", []string{"--country", "US"}, 1, []string{}, nil, []string{"assetId"}},
		{"bad tier", []string{api.SampleCreative, "--country", "US", "--min-tier", "huge"}, 1, []string{}, nil, []string{"minReportedTier (--min-tier)"}},
		{"edit with upload", []string{"--upload", "ad.png", "--country", "US", "-e"}, 1, []string{}, nil, []string{"--edit cannot be combined with --upload"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			bodies = nil
			code, out, errOut := runCLI(append(append([]string{}, base...), tc.args...)...)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
			}
			if tc.wantBodies != nil && strings.Join(bodies, "\n") != strings.Join(tc.wantBodies, "\n") {
				t.Errorf("bodies\n%s\nwant\n%s", strings.Join(bodies, "\n"), strings.Join(tc.wantBodies, "\n"))
			}
			for _, w := range tc.wantOut {
				if !strings.Contains(out, w) {
					t.Errorf("stdout lacks %q:\n%s", w, out)
				}
			}
			for _, w := range tc.wantErr {
				if !strings.Contains(errOut, w) {
					t.Errorf("stderr lacks %q:\n%s", w, errOut)
				}
			}
		})
	}

	t.Run("edit", func(t *testing.T) {
		bodies = nil
		stubEditor(t, func(_ context.Context, _, text string, v editor.Validator) (string, error) {
			for _, want := range []string{`"assetId": "sample-creative"`, `"minReportedTier": ""`, "// minReportedTier: empty or one of Low, Medium, High"} {
				if !strings.Contains(text, want) {
					t.Errorf("template lacks %q:\n%s", want, text)
				}
			}
			good := `{"assetId":"` + testAssetID + `","account":{"country":"GB"}}`
			return good, v(good)
		})
		code, _, errOut := runCLI(append(append([]string{}, base...), api.SampleCreative, "--country", "US", "-e")...)
		if code != 0 || len(bodies) != 1 || !strings.Contains(bodies[0], testAssetID) {
			t.Errorf("code %d bodies %v err %q", code, bodies, errOut)
		}
	})

	t.Run("cancel stops the batch", func(t *testing.T) {
		bodies = nil
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		var stdout, stderr bytes.Buffer
		code := Run(ctx, append(append([]string{}, base...), api.SampleCreative, api.SampleCreative, "--country", "US"), &stdout, &stderr)
		if code != 1 || len(bodies) != 0 || strings.Contains(stderr.String(), "checks failed") {
			t.Errorf("code %d bodies %d stderr %q", code, len(bodies), stderr.String())
		}
	})
}

func TestCreativeRisk(t *testing.T) {
	n := 5
	if got := creativeRisk(&api.ComplianceCreativeResult{RiskLevel: "Low"}); got != "Low" {
		t.Errorf("no score: %q", got)
	}
	if got := creativeRisk(&api.ComplianceCreativeResult{RiskLevel: "Low", RiskScore: &n}); got != "Low (5)" {
		t.Errorf("score: %q", got)
	}
}

func TestRenderCreativePartial(t *testing.T) {
	var b bytes.Buffer
	job := &api.Job{ID: "j", Creative: &api.ComplianceCreativeResult{AssetID: "a", RiskLevel: "Low",
		Detected: &api.DetectedMetadata{}, Notice: &api.Notice{Code: "sample_content", Message: "m"}}}
	if err := renderJob(&b, job); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Result       partial", "Notice       sample_content: m", "Fine print   absent", "Findings     none"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, b.String())
		}
	}
}
