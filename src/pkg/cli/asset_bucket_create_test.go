package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/editor"
)

func TestAssetBucketCreate(t *testing.T) {
	var got string
	srv := bucketServer(t, &got)
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "asset", "bucket", "create"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantBody string
		wantOut  string
		wantErr  string
	}{
		{"name", []string{"Q4 briefs"}, 0, `{"name":"Q4 briefs"}`, "Q4 briefs  false", ""},
		{"key", []string{"Q4 briefs", "--key", "q4"}, 0, `{"name":"Q4 briefs","key":"q4"}`, "q4", ""},
		{"json", []string{"Q4", "-o", "json"}, 0, "", `"key": "q4"`, ""},
		{"no name", nil, 1, "", "", "name: is required"},
		{"bad key", []string{"Q4", "--key", "Q4"}, 1, "", "", "not a bucket key"},
		{"exists", []string{"Q4", "--key", "bucket_exists"}, 1, "", "", "bucket key bucket_exists is taken"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got = ""
			code, out, errOut := runCLI(append(append([]string{}, base...), tc.args...)...)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
			}
			if tc.wantBody != "" && got != tc.wantBody {
				t.Errorf("body %s, want %s", got, tc.wantBody)
			}
			if !strings.Contains(out, tc.wantOut) || !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stdout %q (want %q), stderr %q (want %q)", out, tc.wantOut, errOut, tc.wantErr)
			}
		})
	}

	t.Run("edit", func(t *testing.T) {
		stubEditor(t, func(_ context.Context, _, text string, v editor.Validator) (string, error) {
			if !strings.Contains(text, `"name": "Q4"`) || !strings.Contains(text, `"key": ""`) {
				t.Errorf("template %q", text)
			}
			good := `{"name":"Q4","key":"q4"}`
			return good, v(good)
		})
		code, _, errOut := runCLI(append(append([]string{}, base...), "Q4", "-e")...)
		if code != 0 || got != `{"name":"Q4","key":"q4"}` {
			t.Errorf("code %d body %s err %q", code, got, errOut)
		}
	})
}
