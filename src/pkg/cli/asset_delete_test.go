package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/editor"
)

const missingAssetID = "11111111-1111-1111-1111-111111111111"

func deleteServer(t *testing.T, calls *int) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++
		var body struct{ ID string }
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path != "/v1/asset/delete" || r.Method != http.MethodPost {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		if body.ID == missingAssetID {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"error":{"code":"not_found","message":"asset not found"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"id":"` + body.ID + `","deleted":true}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAssetDelete(t *testing.T) {
	var calls int
	srv := deleteServer(t, &calls)
	base := []string{"--base-url", srv.URL, "--api-key", "pmk_test", "asset", "delete"}
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  []string
		wantErr  []string
	}{
		{"one", []string{testAssetID}, 0, []string{"ID", "Deleted", testAssetID + "  true"}, nil},
		{"one missing", []string{missingAssetID, testAssetID}, 1, []string{testAssetID + "  true"},
			[]string{missingAssetID + ": asset " + missingAssetID + " not found or expired", "1 of 2 deletes failed"}},
		{"json", []string{testAssetID, "-o", "json"}, 0, []string{`"deleted": true`, "["}, nil},
		{"bad id", []string{"nope"}, 1, nil, []string{`ids[0]: "nope" is not an asset id`}},
		{"no ids", nil, 1, nil, []string{"give at least one asset id"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, out, errOut := runCLI(append(append([]string{}, base...), tc.args...)...)
			if code != tc.wantCode {
				t.Fatalf("exit %d, want %d (stderr %q)", code, tc.wantCode, errOut)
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
		stubEditor(t, func(_ context.Context, _, text string, v editor.Validator) (string, error) {
			if !strings.Contains(text, `"ids": []`) || !strings.Contains(text, "cannot be undone") {
				t.Errorf("template %q", text)
			}
			if v(`{"ids":["x"]}`) == nil {
				t.Error("bad id accepted")
			}
			good := `{"ids":["` + testAssetID + `"]}`
			return good, v(good)
		})
		code, out, errOut := runCLI(append(append([]string{}, base...), "-e")...)
		if code != 0 || !strings.Contains(out, testAssetID) {
			t.Errorf("code %d out %q err %q", code, out, errOut)
		}
	})

	t.Run("cancel stops the batch", func(t *testing.T) {
		calls = 0
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		var stdout, stderr bytes.Buffer
		code := Run(ctx, append(append([]string{}, base...), testAssetID, testAssetID), &stdout, &stderr)
		if code != 1 || calls != 0 || strings.Contains(stderr.String(), "deletes failed") {
			t.Errorf("code %d calls %d stderr %q", code, calls, stderr.String())
		}
	})
}
