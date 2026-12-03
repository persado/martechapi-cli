package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/editor"
)

func TestAssetBucketRename(t *testing.T) {
	var got string
	srv := bucketServer(t, &got)
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "asset", "bucket", "rename"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantBody string
		wantOut  string
		wantErr  string
	}{
		{"rename", []string{"q4", "Q4 briefs"}, 0, `{"key":"q4","name":"Q4 briefs"}`, "Q4 briefs", ""},
		{"json", []string{"q4", "New", "-o", "json"}, 0, "", `"name": "Q4 briefs"`, ""},
		{"no name", []string{"q4"}, 1, "", "", "name: is required"},
		{"protected", []string{"default", "bucket_protected"}, 1, "", "", "default is a system bucket"},
		{"not found", []string{"nope", "not_found"}, 1, "", "", "bucket nope not found"},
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
			if !strings.Contains(text, `"key": "q4"`) || !strings.Contains(text, `"name": ""`) {
				t.Errorf("template %q", text)
			}
			good := `{"key":"q4","name":"New"}`
			return good, v(good)
		})
		code, _, errOut := runCLI(append(append([]string{}, base...), "q4", "-e")...)
		if code != 0 || got != `{"key":"q4","name":"New"}` {
			t.Errorf("code %d body %s err %q", code, got, errOut)
		}
	})
}
