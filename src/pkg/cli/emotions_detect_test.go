package cli

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/editor"
)

func TestEmotionsDetect(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/emotions" {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set(headerCreditsCharged, "1")
		_, _ = w.Write([]byte(`{"version":"v1","emotions":[{"emotion":"urgency","family":"fear","confidence":0.8974,"description":"Time pressure","performanceLift":-0.0607,"winRate":0.4796,"benchmark":"all_industries"},
{"emotion":"luck","family":null,"confidence":0.01,"description":"Chance","performanceLift":null,"winRate":null,"benchmark":null}],
"notice":{"code":"sample_content","message":"Sample."}}`))
	}))
	defer srv.Close()
	reqFile := filepath.Join(t.TempDir(), "req.json")
	if err := os.WriteFile(reqFile, []byte(`{"text":"from file","topK":2,"version":"v2"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "emotions", "detect"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantBody string
		wantOut  []string
		wantErr  string
	}{
		{"flags", []string{"-t", "Ends tonight", "--industry", "financial_services", "-c", "sms_ems", "--top-k", "3", "--threshold", "0.01", "--version", "V2", "--pii-check"}, 0,
			`{"text":"Ends tonight","topK":3,"threshold":0.01,"industry":"FINANCIAL_SERVICES","channel":"SMS_EMS","version":"v2","piiCheck":true}`,
			[]string{"Version  v1", "Notice   sample_content: Sample.", "urgency  fear    0.8974      -0.0607  0.4796    all_industries  Time pressure", "luck     -       0.01        -        -         -               Chance"}, "Credits charged 1"},
		{"file and override", []string{"--file", reqFile, "--top-k", "4"}, 0, `{"text":"from file","topK":4,"version":"v2"}`, nil, ""},
		{"json", []string{"-t", "x", "-o", "json"}, 0, "", []string{`"emotion": "urgency"`}, ""},
		{"no text", nil, 1, "", nil, "text (--text/-t): is required"},
		{"industry alone", []string{"-t", "x", "--industry", "FINANCIAL_SERVICES"}, 1, "", nil, "industry (--industry): send industry and channel together"},
		{"bad top-k", []string{"-t", "x", "--top-k", "20"}, 1, "", nil, "topK (--top-k)"},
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
			for _, want := range []string{`"text": "seed"`, `"topK": 0`, `"threshold": 0`, "// version: empty (v1), v1 or v2."} {
				if !strings.Contains(text, want) {
					t.Errorf("template lacks %q:\n%s", want, text)
				}
			}
			good := `{"text":"edited"}`
			return good, v(good)
		})
		code, _, errOut := runCLI(append(append([]string{}, base...), "-t", "seed", "-e")...)
		if code != 0 || gotBody != `{"text":"edited"}` {
			t.Errorf("code %d body %s err %q", code, gotBody, errOut)
		}
	})
}
