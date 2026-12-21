package mcp

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamziCodes/CTXbank/internal/core"
)

func TestUpdateMilestoneInPlace(t *testing.T) {
	repo := t.TempDir()
	if err := core.InitBank(repo, false); err != nil {
		t.Fatal(err)
	}
	bank := filepath.Join(repo, core.MemoryBankDir)
	for _, status := range []string{"todo", "in_progress", "done"} {
		if _, err := ToolUpdateMilestone(bank, "s", "Parser", status, nil); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(filepath.Join(bank, "progress.md"))
	if strings.Count(string(data), "Parser") != 1 || !strings.Contains(string(data), "- [x] Parser\n") {
		t.Fatalf("unexpected progress.md:\n%s", data)
	}
	if _, err := ToolUpdateMilestone(bank, "s", "", "done", nil); err == nil {
		t.Error("empty milestone accepted")
	}
	if _, err := ToolUpdateMilestone(bank, "s", "Parser", "banana", nil); err == nil {
		t.Error("unknown status accepted")
	}
}
