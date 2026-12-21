package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestForceInitBacksUpAndPlainInitRestoresMissing(t *testing.T) {
	repo := t.TempDir()
	if err := InitBank(repo, false); err != nil {
		t.Fatal(err)
	}
	bank := filepath.Join(repo, MemoryBankDir)
	brief := filepath.Join(bank, "projectbrief.md")
	_ = os.WriteFile(brief, []byte("hand written"), 0644)

	backup, err := InitBankWithBackup(repo, true)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(backup, "projectbrief.md")); string(got) != "hand written" {
		t.Fatalf("backup missing, got %q in %q", got, backup)
	}

	_ = os.Remove(filepath.Join(bank, "activeContext.md"))
	if err := InitBank(repo, false); err != nil {
		t.Fatalf("restore of a missing file failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(bank, "activeContext.md")); err != nil {
		t.Fatal(err)
	}
	if err := InitBank(repo, false); err == nil {
		t.Fatal("expected an error for a complete bank")
	}
}
