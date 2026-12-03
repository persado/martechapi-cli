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
	}{
		{"score", `{"kind":"score","result":{"variants":[{"text":"a"}]}}`, true, false},
		{"no kind", `{"result":{"variants":[{"text":"a"}]}}`, true, false},
		{"creative", `{"kind":"compliance_creative","result":{"assetId":"a1","riskLevel":"Low","riskScore":12}}`, false, true},
		{"create", `{"kind":"create","result":{"variants":[{"text":"a"}]}}`, false, false},
		{"null result", `{"kind":"compliance_creative","result":null}`, false, false},
		{"no result", `{"kind":"score","status":"running"}`, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var j Job
			if err := json.Unmarshal([]byte(tc.body), &j); err != nil {
				t.Fatal(err)
			}
			if (j.Result != nil) != tc.wantResult || (j.Creative != nil) != tc.wantCreative {
				t.Errorf("result %v creative %v", j.Result, j.Creative)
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
	if err := json.Unmarshal([]byte(`{"kind":1}`), &j); err == nil {
		t.Error("bad job accepted")
	}
}
