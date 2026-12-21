package checkpoint

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/hamziCodes/CTXbank/internal/core"
)

func newBank(t *testing.T) (repo, bank string) {
	t.Helper()
	repo = t.TempDir()
	if err := core.InitBank(repo, false); err != nil {
		t.Fatal(err)
	}
	return repo, filepath.Join(repo, core.MemoryBankDir)
}

func TestConcurrentSnapshotsAreAllKept(t *testing.T) {
	repo, bank := newBank(t)
	const n = 12
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := CreateSnapshot(bank, repo, "", nil, []string{"note"}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	ids, err := ListSnapshots(bank)
	if err != nil || len(ids) != n {
		t.Fatalf("want %d checkpoints, got %d (%v)", n, len(ids), err)
	}
}

func TestSnapshotWithoutFocusKeepsFocusAndCannotInjectHeadings(t *testing.T) {
	repo, bank := newBank(t)
	if _, err := CreateSnapshot(bank, repo, "Ship the parser", nil, nil); err != nil {
		t.Fatal(err)
	}
	ckpt, err := CreateSnapshot(bank, repo, "", nil, []string{"one\n## Focus\nhijacked"})
	if err != nil {
		t.Fatal(err)
	}
	if ckpt.ActiveFocus != "Ship the parser" {
		t.Errorf("checkpoint focus = %q", ckpt.ActiveFocus)
	}
	data, _ := os.ReadFile(filepath.Join(bank, "activeContext.md"))
	if got := core.Section(string(data), "Focus"); got != "Ship the parser" {
		t.Errorf("Focus = %q", got)
	}
	if strings.Count(string(data), "\n## Focus") != 1 {
		t.Errorf("note injected a heading:\n%s", data)
	}
}
