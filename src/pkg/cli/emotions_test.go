package cli

import (
	"strings"
	"testing"
)

func TestNewEmotionsCmd(t *testing.T) {
	code, out, _ := runCLI("emotions", "--help")
	for _, sub := range []string{"list", "detect", "score"} {
		if code != 0 || !strings.Contains(out, sub) {
			t.Errorf("emotions help lacks %q:\n%s", sub, out)
		}
	}
}
