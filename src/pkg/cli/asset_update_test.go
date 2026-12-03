package cli

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/api"
	"github.com/persado/martechapi-cli/src/pkg/editor"
)

func TestAssetUpdate(t *testing.T) {
	var gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		if r.URL.Path != "/v1/asset/update" || r.Method != http.MethodPost {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		if strings.Contains(gotBody, missingAssetID) {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"asset not found"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"` + testAssetID + `","filename":"b.pdf","mimeType":"application/pdf","size":12,"path":"c/b.pdf","bucket":"q4","visibility":"public"}`))
	}))
	defer srv.Close()
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "asset", "update"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantBody string
		wantOut  string
		wantErr  string
	}{
		{"path", []string{testAssetID, "--path", "c/b.pdf"}, 0, `{"id":"` + testAssetID + `","path":"c/b.pdf"}`, "c/b.pdf", ""},
		{"root", []string{testAssetID, "--path", ""}, 0, `{"id":"` + testAssetID + `","path":""}`, "q4", ""},
		{"bucket visibility", []string{testAssetID, "--bucket", "q4", "--visibility", "public"}, 0, `{"id":"` + testAssetID + `","bucket":"q4","visibility":"public"}`, "public", ""},
		{"json", []string{testAssetID, "--bucket", "q4", "-o", "json"}, 0, "", `"bucket": "q4"`, ""},
		{"nothing", []string{testAssetID}, 1, "", "", "at least one of path, bucket and visibility"},
		{"bad visibility", []string{testAssetID, "--visibility", "open"}, 1, "", "", "visibility"},
		{"not found", []string{missingAssetID, "--bucket", "q4"}, 1, "", "", "asset " + missingAssetID + " not found or expired"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gotBody = ""
			code, out, errOut := runCLI(append(append([]string{}, base...), tc.args...)...)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
			}
			if tc.wantBody != "" && gotBody != tc.wantBody {
				t.Errorf("body %s, want %s", gotBody, tc.wantBody)
			}
			if !strings.Contains(out, tc.wantOut) {
				t.Errorf("stdout lacks %q:\n%s", tc.wantOut, out)
			}
			if !strings.Contains(errOut, tc.wantErr) {
				t.Errorf("stderr lacks %q:\n%s", tc.wantErr, errOut)
			}
		})
	}

	t.Run("edit", func(t *testing.T) {
		stubEditor(t, func(_ context.Context, _, text string, v editor.Validator) (string, error) {
			if !strings.Contains(text, `"path": null`) || !strings.Contains(text, `"bucket": "q4"`) {
				t.Errorf("template %q", text)
			}
			if v(`{"id":"`+testAssetID+`"}`) == nil {
				t.Error("empty update accepted")
			}
			good := `{"id":"` + testAssetID + `","path":""}`
			return good, v(good)
		})
		code, _, errOut := runCLI(append(append([]string{}, base...), testAssetID, "--bucket", "q4", "-e")...)
		if code != 0 || gotBody != `{"id":"`+testAssetID+`","path":""}` {
			t.Errorf("code %d body %s err %q", code, gotBody, errOut)
		}
	})
}

func TestAssetUpdateTemplatePath(t *testing.T) {
	p := "a/b"
	if got := assetUpdateTemplate(&api.AssetUpdate{ID: testAssetID, Path: &p}); !strings.Contains(got, `"path": "a/b"`) {
		t.Errorf("template %q", got)
	}
}
