package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestEmotionsList(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/emotions" {
			t.Errorf("request %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"families":[{"key":"fear","name":"Fear","description":"Action.","emotions":["urgency","regret"]}],
"emotions":[{"emotion":"urgency","family":"fear","definition":"Time pressure.","cues":["Now.","Today."],"performanceNotes":[]},
{"emotion":"regret","family":"fear","definition":"Loss.","cues":[],"performanceNotes":[]}]}`))
	}))
	defer srv.Close()
	code, out, errOut := runCLI("--base-url", srv.URL, "--api-key", "pmk_test", "emotions", "list")
	want := "Family Name Emotions Description\nfear Fear urgency, regret Action.\n\nEmotion Family Definition Cues\nurgency fear Time pressure. Now. | Today.\nregret fear Loss. -"
	if code != 0 || normalizeLines(out) != want {
		t.Errorf("code %d err %q stdout:\n%s\nwant:\n%s", code, errOut, normalizeLines(out), want)
	}
	code, out, _ = runCLI("--base-url", srv.URL, "--api-key", "pmk_test", "emotions", "list", "-o", "json")
	if code != 0 || !strings.Contains(out, `"family": "fear"`) {
		t.Errorf("json: code %d out %s", code, out)
	}
}
