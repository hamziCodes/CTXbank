package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/hamziCodes/CTXbank/internal/checkpoint"
	"github.com/hamziCodes/CTXbank/internal/core"
	"github.com/hamziCodes/CTXbank/internal/git"
)

var blankRuns = regexp.MustCompile(`\n{3,}`)

// readBankText returns a bank file without template comments. ok is false when
// the file is missing or is not text (corrupted).
func readBankText(bankDir, name string) (text string, ok bool, problem string) {
	data, err := os.ReadFile(filepath.Join(bankDir, name))
	if err != nil {
		return "", false, name + " is missing"
	}
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return "", false, name + " is not readable text (corrupted?). Restore it from git."
	}
	text = core.StripComments(strings.ReplaceAll(string(data), "\r\n", "\n"))
	text = strings.TrimSpace(blankRuns.ReplaceAllString(text, "\n\n"))
	if text == "" {
		return "", false, name + " is empty"
	}
	return text, true, ""
}

// buildResumeBrief assembles what a fresh agent needs to pick the work up:
// repository state, the last checkpoint, active context, milestones and recent
// decisions. It fails only when activeContext.md is unusable.
func buildResumeBrief(bankDir, repoDir string) (string, error) {
	active, ok, problem := readBankText(bankDir, "activeContext.md")
	if !ok {
		return "", fmt.Errorf("%s", problem)
	}

	var b strings.Builder
	var warnings []string
	b.WriteString("=== CTXbank Pickup Brief ===\n")

	if head, msg, err := git.GetHeadCommit(repoDir); err == nil && head != "" {
		branch, _ := git.GetCurrentBranch(repoDir)
		fmt.Fprintf(&b, "\nBranch: %s @ %.8s %s\n", branch, head, msg)
	}
	if dirty, err := git.GetStatus(repoDir); err == nil && len(dirty) > 0 {
		fmt.Fprintf(&b, "Uncommitted: %d file(s)\n", len(dirty))
		for i, f := range dirty {
			if i == 10 {
				fmt.Fprintf(&b, "  ... and %d more\n", len(dirty)-i)
				break
			}
			fmt.Fprintf(&b, "  %s%s %s\n", f.StagingStatus, f.WorktreeStatus, f.Path)
		}
	}
	if ids, err := checkpoint.ListSnapshots(bankDir); err == nil && len(ids) > 0 {
		last := ids[len(ids)-1]
		if c, err := checkpoint.LoadSnapshot(bankDir, last); err == nil {
			fmt.Fprintf(&b, "Last checkpoint: %s (%s)\n", c.ID, c.Timestamp.Local().Format("2006-01-02 15:04"))
		} else {
			warnings = append(warnings, "latest checkpoint "+last+" is unreadable")
		}
	}

	fmt.Fprintf(&b, "\n%s\n", active)
	for _, name := range []string{"Focus", "Next steps"} {
		if core.Section(active, name) == "" {
			warnings = append(warnings, "activeContext.md has no \""+name+"\" filled in")
		}
	}

	if progress, ok, problem := readBankText(bankDir, "progress.md"); ok {
		var items []string
		for _, l := range strings.Split(progress, "\n") {
			t := strings.TrimSpace(l)
			// Skip the unfilled template bullet ("- [ ] M1:").
			if strings.HasPrefix(t, "- [") && !strings.HasSuffix(t, "M1:") {
				items = append(items, t)
			}
		}
		if len(items) > 0 {
			if len(items) > 15 {
				items = items[len(items)-15:]
			}
			fmt.Fprintf(&b, "\n## Milestones\n%s\n", strings.Join(items, "\n"))
		}
	} else {
		warnings = append(warnings, problem)
	}

	if log, ok, problem := readBankText(bankDir, "decisionLog.md"); ok {
		blocks := strings.Split("\n"+log, "\n## ")[1:]
		if len(blocks) > 3 {
			blocks = blocks[len(blocks)-3:]
		}
		if len(blocks) > 0 {
			b.WriteString("\n## Recent decisions\n")
			for _, block := range blocks {
				fmt.Fprintf(&b, "- %s\n", strings.ReplaceAll(strings.TrimSpace(block), "\n", "\n  "))
			}
		}
	} else {
		warnings = append(warnings, problem)
	}

	if len(warnings) > 0 {
		b.WriteString("\n## Warnings\n")
		for _, w := range warnings {
			fmt.Fprintf(&b, "- %s\n", w)
		}
	}
	return b.String(), nil
}
