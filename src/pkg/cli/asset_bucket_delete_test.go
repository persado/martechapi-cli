package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/editor"
)

func TestAssetBucketDelete(t *testing.T) {
	var got string
	srv := bucketServer(t, &got)
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "asset", "bucket", "delete"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{"delete", []string{"q4"}, 0, "Key  Deleted\nq4   true", ""},
		{"json", []string{"q4", "-o", "json"}, 0, `"deleted": true`, ""},
		{"bad key", []string{"Q4"}, 1, "", "not a bucket key"},
		{"not empty", []string{"bucket_not_empty"}, 1, "", "move or delete them first"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runCLI(append(append([]string{}, base...), tc.args...)...)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
			}
			if !strings.Contains(out, tc.wantOut) || !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stdout %q (want %q), stderr %q (want %q)", out, tc.wantOut, errOut, tc.wantErr)
			}
		})
	}
	if got != `{"key":"bucket_not_empty"}` {
		t.Errorf("last body %s", got)
	}

	t.Run("edit", func(t *testing.T) {
		stubEditor(t, func(_ context.Context, _, text string, v editor.Validator) (string, error) {
			if !strings.Contains(text, `"key": ""`) {
				t.Errorf("template %q", text)
			}
			if v(`{"key":"Q"}`) == nil {
				t.Error("bad key accepted")
			}
			good := `{"key":"q4"}`
			return good, v(good)
		})
		code, out, errOut := runCLI(append(append([]string{}, base...), "-e")...)
		if code != 0 || !strings.Contains(out, "q4") {
			t.Errorf("code %d out %q err %q", code, out, errOut)
		}
	})
}
