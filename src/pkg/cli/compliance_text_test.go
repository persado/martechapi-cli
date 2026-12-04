package cli

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/persado/martechapi-cli/src/pkg/editor"
)

const complianceReply = `{"channel":"EMAIL_SUBJECT","country":"US","riskLevel":"High","assessment":"Absolute claims.",
"findings":[{"regulation":"UDAAP","displayName":"UDAAP","riskLevel":"High","rationale":"Deceptive.","content":["no credit check","guaranteed"]},
{"regulation":"X","displayName":"Other","riskLevel":null,"rationale":null,"content":[]}],
"regulationsStatus":{"UDAAP":"flagged","CAN_SPAM":"compliant"},
"reminders":[{"regulation":"CAN_SPAM","displayName":"CAN-SPAM Act","message":"Add a footer."}],
"notice":{"code":"no_disclosures","message":"No disclosures were sent."}}`

func TestComplianceText(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if r.URL.Path != "/v1/compliance" || r.Method != http.MethodPost {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set(headerCreditsCharged, "1")
		_, _ = w.Write([]byte(complianceReply))
	}))
	defer srv.Close()
	dir := t.TempDir()
	reqFile := filepath.Join(dir, "req.json")
	if err := os.WriteFile(reqFile, []byte(`{"account":{"name":"File","country":"FR"},"variant":{"text":"from file"},
"disclosures":[{"content":"APR 20%","url":"https://x.example","versionDate":"2026-01-01"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "compliance", "text"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantBody string
		wantOut  []string
		wantErr  string
	}{
		{"flags", []string{"-a", "Acme", "--country", "us", "--industry", "financial_services", "--language", "EN", "-v", "Get 0% APR",
			"--communication-type", "promotional", "--product", "credit_cards", "--disclosure", "Terms apply", "--prescreened", "--pii-check"}, 0,
			`{"account":{"name":"Acme","country":"US","industry":"FINANCIAL_SERVICES","language":"en"},"variant":{"text":"Get 0% APR"},"communicationType":"PROMOTIONAL","products":["CREDIT_CARDS"],"disclosures":[{"content":"Terms apply"}],"isPrescreened":true,"piiCheck":true}`,
			[]string{"Risk        High", "Notice      no_disclosures", "UDAAP       High  no credit check | guaranteed  Deceptive.", "Other       -     -", "CAN_SPAM    compliant", "CAN-SPAM Act  Add a footer."}, "Credits charged 1"},
		{"file and override", []string{"--file", reqFile, "--country", "GR", "--prescreened=false"}, 0,
			`{"account":{"name":"File","country":"GR"},"variant":{"text":"from file"},"disclosures":[{"content":"APR 20%","url":"https://x.example","versionDate":"2026-01-01"}],"isPrescreened":false}`, nil, ""},
		{"json", []string{"-a", "A", "--country", "US", "-v", "x", "-o", "json"}, 0, "", []string{`"riskLevel": "High"`}, ""},
		{"no country", []string{"-a", "A", "-v", "x"}, 1, "", nil, "account.country (--country): is required"},
		{"bad product", []string{"-a", "A", "--country", "US", "-v", "x", "--product", "cars"}, 1, "", nil, `products[0] (--product): "CARS" is not one of`},
		{"bad variant json", []string{"-a", "A", "--country", "US", "-v", "{"}, 1, "", nil, "variant"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotBody = ""
			code, out, errOut := runCLI(append(append([]string{}, base...), tc.args...)...)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
			}
			if tc.wantBody != "" && gotBody != tc.wantBody {
				t.Errorf("body\n%s\nwant\n%s", gotBody, tc.wantBody)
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
		stubEditor(t, func(_ context.Context, _, text string, v editor.Validator) (string, error) {
			for _, want := range []string{`"country": "US"`, `"variant": {`, `"text": ""`, `"products": []`, `"isPrescreened": null`, "// communicationType: empty or one of PROMOTIONAL"} {
				if !strings.Contains(text, want) {
					t.Errorf("template lacks %q:\n%s", want, text)
				}
			}
			if v(`{"account":{"name":"A","country":"US","region":"x"},"variant":{"text":"x"}}`) == nil {
				t.Error("region accepted")
			}
			good := `{"account":{"name":"A","country":"US"},"variant":{"text":"x"}}`
			return good, v(good)
		})
		code, _, errOut := runCLI(append(append([]string{}, base...), "--country", "US", "-e")...)
		if code != 0 || gotBody != `{"account":{"name":"A","country":"US"},"variant":{"text":"x"}}` {
			t.Errorf("code %d body %s err %q", code, gotBody, errOut)
		}
	})
}

func TestRenderComplianceNoFindings(t *testing.T) {
	var b bytes.Buffer
	if err := renderCompliance(&b, &api.ComplianceResponse{RiskLevel: "Low", Assessment: "a\nb"}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Findings    none", "Assessment  a / b"} {
		if !strings.Contains(b.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, b.String())
		}
	}
	if strings.Contains(b.String(), "Regulations") || strings.Contains(b.String(), "Reminders") || strings.Contains(b.String(), "Notice") {
		t.Errorf("empty sections printed:\n%s", b.String())
	}
}
