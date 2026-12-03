package cli

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/persado/martechapi-cli/src/pkg/api"
)

// bucketServer answers the bucket routes; a body containing a code in
// errCodes gets that error, and every request body is stored in *got.
func bucketServer(t *testing.T, got *string) *httptest.Server {
	t.Helper()
	errStatus := map[string]int{"not_found": 404, "bucket_exists": 409, "bucket_limit_reached": 409, "bucket_protected": 403, "bucket_not_empty": 409}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		*got = string(b)
		w.Header().Set("Content-Type", "application/json")
		for code, status := range errStatus {
			if strings.Contains(*got, code) {
				w.WriteHeader(status)
				_, _ = fmt.Fprintf(w, `{"error":{"code":%q,"message":"refused"}}`, code)
				return
			}
		}
		switch r.URL.Path {
		case "/v1/asset/buckets":
			_, _ = w.Write([]byte(`{"buckets":[{"key":"default","name":"Default","system":true},{"key":"q4","name":"Q4 briefs","system":false}],"maxUserBuckets":20}`))
		case "/v1/asset/buckets/create", "/v1/asset/buckets/rename":
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"key":"q4","name":"Q4 briefs","system":false}`))
		case "/v1/asset/buckets/delete":
			_, _ = w.Write([]byte(`{"key":"q4","deleted":true}`))
		default:
			t.Errorf("path %s", r.URL.Path)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestAssetBucketList(t *testing.T) {
	var got string
	srv := bucketServer(t, &got)
	code, out, errOut := runCLI("--base-url", srv.URL, "--api-key", "pmk_test", "asset", "bucket", "list")
	if code != 0 {
		t.Fatalf("exit %d: %s", code, errOut)
	}
	want := "Key Name System\ndefault Default true\nq4 Q4 briefs false"
	if normalizeLines(out) != want {
		t.Errorf("stdout:\n%s\nwant:\n%s", normalizeLines(out), want)
	}
	if !strings.Contains(errOut, "Own buckets: 1 of 20") {
		t.Errorf("stderr %q", errOut)
	}
	code, out, _ = runCLI("--base-url", srv.URL, "--api-key", "pmk_test", "asset", "bucket", "list", "-o", "json")
	if code != 0 || !strings.Contains(out, `"maxUserBuckets": 20`) {
		t.Errorf("json: code %d out %s", code, out)
	}
}

func TestNewAssetBucketCmd(t *testing.T) {
	code, out, _ := runCLI("asset", "bucket", "--help")
	for _, sub := range []string{"list", "create", "rename", "delete"} {
		if code != 0 || !strings.Contains(out, sub) {
			t.Errorf("bucket help lacks %q:\n%s", sub, out)
		}
	}
}

func TestBucketErr(t *testing.T) {
	other := errors.New("boom")
	if bucketErr("q4", other) != other {
		t.Error("non-API error changed")
	}
	for code, want := range map[string]string{
		"not_found":            "bucket q4 not found; list your buckets",
		"bucket_exists":        "bucket key q4 is taken",
		"bucket_limit_reached": "delete one with: persadomapicli asset bucket delete KEY",
		"bucket_protected":     "q4 is a system bucket",
		"bucket_not_empty":     "asset list --bucket q4",
		"rate_limited":         "refused (HTTP 429, rate_limited)",
	} {
		err := bucketErr("q4", &api.Error{Status: 429, Code: code, Message: "refused"})
		if !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v lacks %q", code, err, want)
		}
	}
}
