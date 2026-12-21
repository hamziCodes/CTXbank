package audit

import (
	"strings"
	"testing"

	"github.com/hamziCodes/CTXbank/internal/core"
)

func TestMergeAuditKeepsHandWrittenText(t *testing.T) {
	first := mergeAudit("techContext.md", "# Mine\nkeep me\n", "gen one\n")
	second := mergeAudit("techContext.md", first+"\nand me\n", "gen two\n")
	for _, want := range []string{"keep me", "and me", "gen two"} {
		if !strings.Contains(second, want) {
			t.Errorf("lost %q:\n%s", want, second)
		}
	}
	if strings.Contains(second, "gen one") {
		t.Errorf("stale block kept:\n%s", second)
	}
	fresh := mergeAudit("techContext.md", core.DefaultTemplate("techContext.md"), "gen\n")
	if strings.Contains(fresh, "TODO") {
		t.Errorf("template not replaced:\n%s", fresh)
	}
}
