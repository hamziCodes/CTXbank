package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hamziCodes/CTXbank/internal/core"
)

func TestResumeBrief(t *testing.T) {
	repo := t.TempDir()
	if err := core.InitBank(repo, false); err != nil {
		t.Fatal(err)
	}
	bank := filepath.Join(repo, core.MemoryBankDir)
	brief, err := buildResumeBrief(bank, repo)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(brief, "<!--") || !strings.Contains(brief, "Recent decisions") || !strings.Contains(brief, `no "Focus" filled in`) {
		t.Fatalf("unexpected brief:\n%s", brief)
	}
	_ = os.WriteFile(filepath.Join(bank, "activeContext.md"), []byte{0, 1, 0xff}, 0644)
	if _, err := buildResumeBrief(bank, repo); err == nil {
		t.Fatal("corrupted file was accepted")
	}
}
