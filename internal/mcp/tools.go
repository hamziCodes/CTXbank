package mcp

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/hamziCodes/CTXbank/internal/checkpoint"
	"github.com/hamziCodes/CTXbank/internal/core"
)

var (
	ErrLineBudgetExceeded = errors.New("line count budget exceeded (> 150 lines)")
	ErrInvalidFile        = errors.New("invalid or unauthorized memory bank file")
)

// AllowedFiles restricts writes strictly to memory-bank markdown documents.
var AllowedFiles = map[string]bool{
	"activeContext.md":  true,
	"progress.md":       true,
	"decisionLog.md":    true,
	"systemPatterns.md": true,
	"techContext.md":    true,
	"projectbrief.md":   true,
	"productContext.md": true,
}

// ToolReadActiveContext handles read_active_context(session_id).
func ToolReadActiveContext(bankDir, sessionID string) (map[string]interface{}, error) {
	if sessionID == "" {
		sessionID = "default"
	}

	activeChanged, _, activeContent, err := CheckAndAdvanceCursor(bankDir, sessionID, "activeContext.md")
	if err != nil {
		return nil, err
	}

	progressChanged, _, progressContent, err := CheckAndAdvanceCursor(bankDir, sessionID, "progress.md")
	if err != nil {
		return nil, err
	}

	var unchangedFiles []string
	if !activeChanged {
		unchangedFiles = append(unchangedFiles, "activeContext.md")
	}
	if !progressChanged {
		unchangedFiles = append(unchangedFiles, "progress.md")
	}

	if !activeChanged && !progressChanged {
		return map[string]interface{}{
			"unchanged":       true,
			"unchanged_files": unchangedFiles,
		}, nil
	}

	res := map[string]interface{}{
		"unchanged":       false,
		"unchanged_files": unchangedFiles,
	}

	if activeChanged {
		res["activeContext"] = string(activeContent)
	} else {
		// Read content without cursor advancement
		data, _ := os.ReadFile(filepath.Join(bankDir, "activeContext.md"))
		res["activeContext"] = string(data)
	}

	if progressChanged {
		res["progress"] = string(progressContent)
	} else {
		data, _ := os.ReadFile(filepath.Join(bankDir, "progress.md"))
		res["progress"] = string(data)
	}

	return res, nil
}

// ToolReadStaticContext handles read_static_context(session_id, files).
func ToolReadStaticContext(bankDir, sessionID string, requestedFiles []string) (map[string]interface{}, error) {
	if sessionID == "" {
		sessionID = "default"
	}

	if len(requestedFiles) == 0 {
		requestedFiles = []string{"projectbrief.md", "productContext.md", "systemPatterns.md", "techContext.md"}
	}

	result := make(map[string]interface{})
	var unchangedFiles []string

	for _, filename := range requestedFiles {
		clean := filepath.Base(filename)
		if !AllowedFiles[clean] {
			continue
		}
		changed, _, content, err := CheckAndAdvanceCursor(bankDir, sessionID, clean)
		if err != nil {
			return nil, err
		}
		if !changed {
			unchangedFiles = append(unchangedFiles, clean)
		} else {
			result[clean] = string(content)
		}
	}

	result["unchanged_files"] = unchangedFiles
	return result, nil
}

// ToolAppendMemoryDelta handles append_memory_delta(session_id, file, section, content).
func ToolAppendMemoryDelta(bankDir, sessionID, filename, section, content string) (result map[string]interface{}, err error) {
	if strings.TrimSpace(content) == "" {
		return nil, fmt.Errorf("content must not be empty")
	}
	err = core.WithLock(bankDir, func() error {
		result, err = appendDeltaLocked(bankDir, filename, core.OneLine(section), content)
		return err
	})
	return result, err
}

func appendDeltaLocked(bankDir, filename, section, content string) (map[string]interface{}, error) {
	cleanFile := filepath.Base(filename)
	if !AllowedFiles[cleanFile] {
		return nil, fmt.Errorf("%w: %s", ErrInvalidFile, cleanFile)
	}

	targetPath := filepath.Join(bankDir, cleanFile)
	existingBytes, err := os.ReadFile(targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read target file: %w", err)
	}

	existingStr := string(existingBytes)
	existingLines := len(strings.Split(existingStr, "\n"))
	deltaLines := len(strings.Split(content, "\n"))

	// Enforce 150-line budget on activeContext.md
	if cleanFile == "activeContext.md" && (existingLines+deltaLines > 150) {
		return nil, fmt.Errorf("%w: current %d lines + new %d lines exceeds 150 lines limit",
			ErrLineBudgetExceeded, existingLines, deltaLines)
	}

	// Append under the named section. An empty section means "append at
	// the end of the file": building a header of "## " and searching for
	// it would match the prefix of the file's first real heading and
	// corrupt it (the content landed between "## " and "Focus").
	var updated string
	if section == "" {
		updated = strings.TrimRight(existingStr, "\r\n") + "\n" + content
		if !strings.HasSuffix(updated, "\n") {
			updated += "\n"
		}
	} else {
		header := fmt.Sprintf("## %s", section)
		lines := strings.Split(existingStr, "\n")
		found := -1
		for i, l := range lines {
			if strings.TrimRight(l, "\r") == header {
				found = i
				break
			}
		}
		if found >= 0 {
			out := append([]string{}, lines[:found+1]...)
			out = append(out, content)
			out = append(out, lines[found+1:]...)
			updated = strings.Join(out, "\n")
		} else {
			updated = strings.TrimRight(existingStr, "\r\n") + "\n\n" + header + "\n" + content + "\n"
		}
	}

	if err := core.WriteAtomic(targetPath, []byte(updated), 0644); err != nil {
		return nil, fmt.Errorf("failed to write updated content: %w", err)
	}

	_ = core.UpdateFileMeta(bankDir, cleanFile, "")

	return map[string]interface{}{
		"success": true,
		"file":    cleanFile,
		"section": section,
		"lines":   len(strings.Split(updated, "\n")),
	}, nil
}

// milestoneStatus maps the words agents send to a checkbox mark.
var milestoneStatus = map[string]string{
	"x": "x", "done": "x", "completed": "x", "complete": "x",
	"/": "/", "in_progress": "/", "in-progress": "/", "active": "/",
	"": " ", " ": " ", "todo": " ", "pending": " ", "open": " ",
}

// ToolUpdateMilestone handles update_milestone(session_id, milestone, status, next_steps).
func ToolUpdateMilestone(bankDir, sessionID, milestone, status string, nextSteps []string) (map[string]interface{}, error) {
	milestone = core.OneLine(milestone)
	if milestone == "" {
		return nil, fmt.Errorf("milestone must not be empty")
	}
	mark, ok := milestoneStatus[strings.ToLower(strings.TrimSpace(status))]
	if !ok {
		return nil, fmt.Errorf("unknown status %q: use done, in_progress or todo", status)
	}
	err := core.WithLock(bankDir, func() error {
		return updateMilestoneLocked(bankDir, milestone, mark, nextSteps)
	})
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"success":   true,
		"milestone": milestone,
		"status":    mark,
	}, nil
}

func updateMilestoneLocked(bankDir, milestone, mark string, nextSteps []string) error {
	progressPath := filepath.Join(bankDir, "progress.md")
	data, err := os.ReadFile(progressPath)
	if err != nil {
		return fmt.Errorf("failed to read progress.md: %w", err)
	}

	// Match the milestone whatever its current mark is.
	line := regexp.MustCompile(`^(\s*- )\[[^\]]*\] ` + regexp.QuoteMeta(milestone) + `(\r?)$`)
	lines := strings.Split(string(data), "\n")
	updated := false
	for i, l := range lines {
		if m := line.FindStringSubmatch(l); m != nil {
			lines[i] = fmt.Sprintf("%s[%s] %s%s", m[1], mark, milestone, m[2])
			updated = true
			break
		}
	}
	newProgress := strings.Join(lines, "\n")
	if !updated {
		newProgress = strings.TrimRight(newProgress, "\r\n") + fmt.Sprintf("\n- [%s] %s\n", mark, milestone)
	}
	if err := core.WriteAtomic(progressPath, []byte(newProgress), 0644); err != nil {
		return err
	}
	_ = core.UpdateFileMeta(bankDir, "progress.md", "")

	if len(nextSteps) == 0 {
		return nil
	}
	activePath := filepath.Join(bankDir, "activeContext.md")
	activeData, err := os.ReadFile(activePath)
	if err != nil {
		return fmt.Errorf("milestone saved, next steps not written: %w", err)
	}
	block := []string{"## Next steps", ""}
	for i, step := range nextSteps {
		block = append(block, fmt.Sprintf("%d. %s", i+1, core.OneLine(step)))
	}
	block = append(block, "")

	var out []string
	skipping, written := false, false
	for _, l := range strings.Split(strings.ReplaceAll(string(activeData), "\r\n", "\n"), "\n") {
		if strings.HasPrefix(l, "## Next steps") {
			out = append(out, block...)
			skipping, written = true, true
			continue
		}
		if strings.HasPrefix(l, "## ") {
			skipping = false
		}
		if !skipping {
			out = append(out, l)
		}
	}
	text := strings.TrimRight(strings.Join(out, "\n"), "\n")
	if !written {
		text += "\n\n" + strings.TrimRight(strings.Join(block, "\n"), "\n")
	}
	if err := core.WriteAtomic(activePath, []byte(text+"\n"), 0644); err != nil {
		return err
	}
	_ = core.UpdateFileMeta(bankDir, "activeContext.md", "")
	return nil
}

// ToolReportManualChanges handles report_manual_changes(session_id, files, description).
func ToolReportManualChanges(bankDir, repoDir, sessionID string, files []string, description string) (map[string]interface{}, error) {
	if core.OneLine(description) == "" {
		return nil, fmt.Errorf("description must not be empty")
	}
	decisionPath := filepath.Join(bankDir, "decisionLog.md")
	entry := fmt.Sprintf("\n## [AGENT-HANDOFF] Mid-Task Manual Changes\n- **Files:** %s\n- **Description:** %s\n",
		core.OneLine(strings.Join(files, ", ")), core.OneLine(description))

	err := core.WithLock(bankDir, func() error {
		existing, err := os.ReadFile(decisionPath)
		if err != nil {
			existing = []byte("# Decision Log\n")
		}
		if err := core.WriteAtomic(decisionPath, append(existing, entry...), 0644); err != nil {
			return err
		}
		_ = core.UpdateFileMeta(bankDir, "decisionLog.md", "")
		return nil
	})
	if err != nil {
		return nil, err
	}

	ckpt, err := checkpoint.CreateSnapshot(bankDir, repoDir, "", nil, []string{description})
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"success":       true,
		"checkpoint_id": ckpt.ID,
		"description":   description,
	}, nil
}

// ToolRequestCheckpoint handles request_checkpoint(session_id, focus).
func ToolRequestCheckpoint(bankDir, repoDir, sessionID, focus string) (map[string]interface{}, error) {
	ckpt, err := checkpoint.CreateSnapshot(bankDir, repoDir, focus, nil, nil)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"success":       true,
		"checkpoint_id": ckpt.ID,
		"branch":        ckpt.Branch,
		"dirty_count":   len(ckpt.DirtyFiles),
	}, nil
}
