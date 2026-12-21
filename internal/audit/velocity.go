package audit

import (
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/hamziCodes/CTXbank/internal/core"
)

// PathVelocity tracks change frequency for a given path.
type PathVelocity struct {
	Path        string `json:"path"`
	CommitCount int    `json:"commit_count"`
}

// ScanGitVelocity analyzes commit history over the last 90 days to discover hot subsystems.
func ScanGitVelocity(repoDir string) ([]PathVelocity, error) {
	// \x01 marks each commit so a directory counts once per commit.
	cmd := exec.Command("git", "log", "--since=90 days ago", "--name-only", "--format=%x01")
	cmd.Dir = repoDir

	out, err := cmd.Output()
	if err != nil {
		// If git log fails (e.g. no commits), return empty list gracefully
		return nil, nil
	}

	frequency := make(map[string]int)
	for _, commit := range strings.Split(string(out), "\x01") {
		seen := make(map[string]bool)
		for _, l := range strings.Split(commit, "\n") {
			norm := filepath.ToSlash(strings.TrimSpace(l))
			if norm == "" || strings.HasPrefix(norm, core.MemoryBankDir+"/") {
				continue
			}
			seen[norm] = true
			if dir := path.Dir(norm); dir != "." {
				seen[dir] = true
			}
		}
		for p := range seen {
			frequency[p]++
		}
	}

	var results []PathVelocity
	for p, count := range frequency {
		results = append(results, PathVelocity{Path: p, CommitCount: count})
	}

	// Sort descending by commit count
	sort.Slice(results, func(i, j int) bool {
		if results[i].CommitCount != results[j].CommitCount {
			return results[i].CommitCount > results[j].CommitCount
		}
		return results[i].Path < results[j].Path
	})

	if len(results) > 15 {
		results = results[:15]
	}

	return results, nil
}
