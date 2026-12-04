package cli

import (
	"strings"
	"testing"
)

func TestNewComplianceCmd(t *testing.T) {
	code, out, _ := runCLI("compliance", "--help")
	for _, sub := range []string{"text", "creative", "not legal advice"} {
		if code != 0 || !strings.Contains(out, sub) {
			t.Errorf("compliance help lacks %q:\n%s", sub, out)
		}
	}
}
