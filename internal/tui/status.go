package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/hamziCodes/CTXbank/pkg/types"
)

// StatusCardData contains all fields needed to render the status card.
type StatusCardData struct {
	ProjectName string
	Branch      string
	DirtyCount  int
	IdleTime    time.Duration
	Focus       string
	NextStep    string
	TestsPass   bool
}

// RenderStatusCard formats the status card into a string according to CTXbank §3.2.
func RenderStatusCard(data StatusCardData) string {
	box := GetBox()

	// Widths are counted in runes so multi-byte text does not skew the box.
	const inner = 61
	row := func(s string) string {
		r := []rune(s)
		if len(r) > inner {
			s = string(r[:inner-3]) + "..."
			r = []rune(s)
		}
		return box.Vertical + s + strings.Repeat(" ", inner-len(r)) + box.Vertical
	}

	header := []rune(fmt.Sprintf(" %s · %s ", data.ProjectName, data.Branch))
	if len(header) > inner-2 {
		header = append(header[:inner-6], []rune("... ")...)
	}
	topBorder := box.TopLeft + string(header) + strings.Repeat(box.Horizontal, inner-len(header)) + box.TopRight

	// Line 1: indicators
	var dirtyBadge string
	if data.DirtyCount > 0 {
		dirtyBadge = fmt.Sprintf("%s %d files dirty", box.Bullet, data.DirtyCount)
	} else {
		dirtyBadge = fmt.Sprintf("%s working tree clean", box.Check)
	}

	idleDays := int(data.IdleTime.Hours() / 24)
	idleStr := fmt.Sprintf("idle %dd", idleDays)
	if idleDays == 0 {
		hours := int(data.IdleTime.Hours())
		if hours == 0 {
			idleStr = "idle <1h"
		} else {
			idleStr = fmt.Sprintf("idle %dh", hours)
		}
	}

	line1 := row(fmt.Sprintf(" %s   %s", dirtyBadge, idleStr))
	line2 := row(" Focus: " + data.Focus)
	line3 := row(" Next:  " + data.NextStep)
	bottomBorder := box.BottomLeft + strings.Repeat(box.Horizontal, inner) + box.BottomRight

	return strings.Join([]string{topBorder, line1, line2, line3, bottomBorder}, "\n")
}

// FormatCheckpointSummary formats a brief string for CLI output.
func FormatCheckpointSummary(ckpt *types.Checkpoint) string {
	return fmt.Sprintf("Snapshot created: %s (Branch: %s, Dirty files: %d)", ckpt.ID, ckpt.Branch, len(ckpt.DirtyFiles))
}
