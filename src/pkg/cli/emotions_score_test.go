package cli

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/editor"
)

func TestEmotionsScore(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if r.Method != http.MethodPost || r.URL.Path != "/v1/emotions/score" {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"industry":"FINANCIAL_SERVICES","channel":"ADWORD","version":"v1","results":[
{"text":"Earn 5%","emotionScore":-0.1063,"winRateScore":0.465,"coverage":1,"benchmark":"mixed","topEmotion":"fascination","confidence":0.539},
{"text":"Today","emotionScore":null,"winRateScore":null,"coverage":0,"benchmark":null,"topEmotion":"urgency","confidence":0.6233}],
"notice":{"code":"no_benchmark","message":"No benchmark."}}`))
	}))
	defer srv.Close()
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "emotions", "score"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantBody string
		wantOut  []string
		wantErr  string
	}{
		{"flags", []string{"--industry", "financial_services", "-c", "adword", "-m", "Earn 5%", "-m", "Today", "--version", "v1", "--pii-check"}, 0,
			`{"messages":["Earn 5%","Today"],"industry":"FINANCIAL_SERVICES","channel":"ADWORD","version":"v1","piiCheck":true}`,
			[]string{"Channel   ADWORD", "Notice    no_benchmark: No benchmark.", "1  -0.1063        0.465           1         mixed      fascination  0.539       Earn 5%",
				"2  -              -               0         -          urgency      0.6233      Today"}, ""},
		{"json", []string{"--industry", "FINANCIAL_SERVICES", "-c", "ADWORD", "-m", "x", "-o", "json"}, 0, "", []string{`"coverage": 0`}, ""},
		{"no messages", []string{"--industry", "FINANCIAL_SERVICES", "-c", "ADWORD"}, 1, "", nil, "messages (--message/-m): must hold 1 to 10"},
		{"no industry", []string{"-c", "ADWORD", "-m", "x"}, 1, "", nil, "industry (--industry): is required"},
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
			if !strings.Contains(text, `"messages": []`) || !strings.Contains(text, `"industry": "FINANCIAL_SERVICES"`) {
				t.Errorf("template %q", text)
			}
			good := `{"messages":["a"],"industry":"FINANCIAL_SERVICES","channel":"SMS_EMS"}`
			return good, v(good)
		})
		code, _, errOut := runCLI(append(append([]string{}, base...), "--industry", "FINANCIAL_SERVICES", "-e")...)
		if code != 0 || gotBody != `{"messages":["a"],"industry":"FINANCIAL_SERVICES","channel":"SMS_EMS"}` {
			t.Errorf("code %d body %s err %q", code, gotBody, errOut)
		}
	})
}
