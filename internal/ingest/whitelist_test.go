package ingest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCommitRefusesPathsOutsideTheBank(t *testing.T) {
	root := t.TempDir()
	bank := filepath.Join(root, "repo", "memory-bank")
	err := CommitIngestion(bank, filepath.Join(root, "repo"), &IngestionProposal{TargetFile: "../../escaped.md"})
	if err == nil {
		t.Fatal("traversal target was accepted")
	}
	if _, statErr := os.Stat(filepath.Join(root, "escaped.md")); statErr == nil {
		t.Fatal("file written outside the bank")
	}
}
