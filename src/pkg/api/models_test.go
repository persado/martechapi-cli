package api

import (
	"encoding/json"
	"testing"
)

func TestJobDone(t *testing.T) {
	tests := []struct {
		status string
		want   bool
	}{
		{JobRunning, false},
		{JobCompleted, true},
		{JobFailed, true},
		{"", false},
		{"queued", false},
	}
	for _, tc := range tests {
		t.Run(tc.status, func(t *testing.T) {
			j := &Job{Status: tc.status}
			if got := j.Done(); got != tc.want {
				t.Errorf("Done() with status %q = %v, want %v", tc.status, got, tc.want)
			}
		})
	}
}

func TestJobUnmarshalByKind(t *testing.T) {
	tests := []struct {
		name         string
		body         string
		wantResult   bool
		wantCreative bool
		wantCreate   bool
	}{
		{"score", `{"kind":"score","result":{"variants":[{"text":"a"}]}}`, true, false, false},
		{"no kind", `{"result":{"variants":[{"text":"a"}]}}`, true, false, false},
		{"creative", `{"kind":"compliance_creative","result":{"assetId":"a1","riskLevel":"Low","riskScore":12}}`, false, true, false},
		{"create", `{"kind":"create","result":{"variants":[{"rank":1,"touchpoints":{"headline":"h","body":"b"}}]}}`, false, false, true},
		{"null result", `{"kind":"compliance_creative","result":null}`, false, false, false},
		{"no result", `{"kind":"score","status":"running"}`, false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var j Job
			if err := json.Unmarshal([]byte(tc.body), &j); err != nil {
				t.Fatal(err)
			}
			if (j.Result != nil) != tc.wantResult || (j.Creative != nil) != tc.wantCreative || (j.Create != nil) != tc.wantCreate {
				t.Errorf("result %v creative %v create %v", j.Result, j.Creative, j.Create)
			}
			if tc.wantCreate {
				if tp := j.Create.Variants[0].Touchpoints; len(tp) != 2 || tp[0] != (TouchpointText{"headline", "h"}) || tp[1] != (TouchpointText{"body", "b"}) {
					t.Errorf("touchpoints out of order: %+v", tp)
				}
			}
			if tc.wantCreative && (j.Creative.AssetID != "a1" || *j.Creative.RiskScore != 12) {
				t.Errorf("creative %+v", j.Creative)
			}
		})
	}
	var j Job
	if err := json.Unmarshal([]byte(`{"kind":"compliance_creative","result":{"riskScore":"x"}}`), &j); err == nil {
		t.Error("bad creative result accepted")
	}
	for _, bad := range []string{`{"kind":"create","result":{"variants":[{"touchpoints":[]}]}}`, `{"kind":"create","result":{"variants":[{"touchpoints":{"a":1}}]}}`} {
		if err := json.Unmarshal([]byte(bad), &j); err == nil {
			t.Errorf("bad touchpoints accepted: %s", bad)
		}
	}
	if err := json.Unmarshal([]byte(`{"kind":1}`), &j); err == nil {
		t.Error("bad job accepted")
	}
}
