package checkpoint

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/hamziCodes/CTXbank/internal/core"
	"github.com/hamziCodes/CTXbank/internal/git"
	"github.com/hamziCodes/CTXbank/pkg/types"
)

// GenerateID produces a deterministic, human-readable monotonic checkpoint identifier.
func GenerateID(t time.Time) string {
	return fmt.Sprintf("ckpt_%s", t.UTC().Format("20060102_150405"))
}

// CheckpointDir returns the directory path for storing checkpoint snapshots.
func CheckpointDir(bankDir string) string {
	return filepath.Join(bankDir, core.StateDirname, "checkpoints")
}

// uniqueCheckpointID guards against same-second collisions (e.g. an MCP
// request_checkpoint racing a manual `ctx pause`): it appends a monotonic
// suffix until the snapshot path is free. Checkpoints must never silently
// overwrite each other.
func uniqueCheckpointID(bankDir, baseID string) string {
	ckptID := baseID
	for n := 2; ; n++ {
		ckptPath := filepath.Join(CheckpointDir(bankDir), fmt.Sprintf("%s.json", ckptID))
		if _, err := os.Stat(ckptPath); os.IsNotExist(err) {
			return ckptID
		}
		ckptID = fmt.Sprintf("%s-%d", baseID, n)
	}
}

// CreateSnapshot captures current git and workspace state and writes it atomically to disk.
//
// An empty focus keeps whatever activeContext.md already says: only an explicit
// focus replaces the "## Focus" section.
func CreateSnapshot(bankDir, repoDir string, focus string, nextSteps []string, manualEdits []string) (*types.Checkpoint, error) {
	if err := git.ValidateRepoSafety(repoDir); err != nil {
		return nil, fmt.Errorf("safety check failed: %w", err)
	}
	var ckpt *types.Checkpoint
	err := core.WithLock(bankDir, func() error {
		var err error
		ckpt, err = createSnapshotLocked(bankDir, repoDir, focus, nextSteps, manualEdits)
		return err
	})
	if err != nil {
		return nil, err
	}
	return ckpt, nil
}

func createSnapshotLocked(bankDir, repoDir, focus string, nextSteps, manualEdits []string) (*types.Checkpoint, error) {
	now := time.Now().UTC()
	ckptID := uniqueCheckpointID(bankDir, GenerateID(now))

	branch, _ := git.GetCurrentBranch(repoDir)
	headHash, headMsg, _ := git.GetHeadCommit(repoDir)
	dirtyFiles, _ := git.GetStatus(repoDir)
	diffStat, _ := git.GetDiffStat(repoDir)

	recorded := focus
	if recorded == "" {
		if data, err := os.ReadFile(filepath.Join(bankDir, "activeContext.md")); err == nil {
			recorded = core.Section(string(data), "Focus")
		}
	}

	ckpt := &types.Checkpoint{
		ID:            ckptID,
		Timestamp:     now,
		Branch:        branch,
		HeadCommit:    headHash,
		CommitMessage: headMsg,
		DirtyFiles:    dirtyFiles,
		DiffStat:      diffStat,
		ActiveFocus:   recorded,
		NextSteps:     nextSteps,
		ManualEdits:   manualEdits,
	}

	ckptPath := filepath.Join(CheckpointDir(bankDir), fmt.Sprintf("%s.json", ckptID))
	data, err := json.MarshalIndent(ckpt, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to serialize checkpoint: %w", err)
	}
	data = append(data, '\n')

	if err := core.WriteAtomic(ckptPath, data, 0644); err != nil {
		return nil, fmt.Errorf("failed to write checkpoint snapshot: %w", err)
	}

	// Close the pause -> resume loop: resume/status/list/dashboard all read
	// Focus/Recent/Next steps from activeContext.md. A missing file is left
	// alone; the snapshot above is already safe on disk.
	view := *ckpt
	view.ActiveFocus = focus
	if err := updateActiveContext(bankDir, &view); err != nil {
		return nil, fmt.Errorf("checkpoint %s saved, but activeContext.md was not updated: %w", ckptID, err)
	}

	// Update manifest file references. A corrupt or missing manifest (fresh
	// clone) is rebuilt from the files on disk.
	manifest, err := core.LoadManifest(bankDir)
	if err != nil || manifest == nil {
		manifest = types.NewManifest()
	}
	for _, name := range core.BankFiles {
		if _, ok := manifest.Files[name]; !ok {
			if _, statErr := os.Stat(filepath.Join(bankDir, name)); statErr == nil {
				manifest.Files[name] = types.FileMeta{}
			}
		}
	}
	for filename := range manifest.Files {
		hashStr, bytesCount, err := core.ComputeFileHash(filepath.Join(bankDir, filename))
		if err != nil {
			continue
		}
		meta := manifest.Files[filename]
		meta.SHA256 = hashStr
		meta.Bytes = bytesCount
		meta.LastCheckpoint = ckptID
		meta.UpdatedAt = now
		manifest.Files[filename] = meta
	}
	_ = core.SaveManifest(bankDir, manifest)

	return ckpt, nil
}

// updateActiveContext reflects a checkpoint into memory-bank/activeContext.md:
// the title stamp, the Focus section (only when ActiveFocus is set), the Recent
// bullet list (newest first, capped at 3) and Next steps when carried. Missing
// sections are appended; other sections are preserved verbatim.
func updateActiveContext(bankDir string, ckpt *types.Checkpoint) error {
	path := filepath.Join(bankDir, "activeContext.md")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	text := string(data)
	crlf := strings.Contains(text, "\r\n")
	text = strings.ReplaceAll(text, "\r\n", "\n")

	type section struct {
		heading string // "" for the preamble (title block)
		body    []string
	}
	var sections []section
	cur := section{}
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "## ") {
			sections = append(sections, cur)
			cur = section{heading: line}
			continue
		}
		cur.body = append(cur.body, line)
	}
	sections = append(sections, cur)

	has := func(prefix string) bool {
		for _, s := range sections {
			if strings.HasPrefix(s.heading, prefix) {
				return true
			}
		}
		return false
	}
	add := func(heading string) {
		last := &sections[len(sections)-1]
		if n := len(last.body); n == 0 || last.body[n-1] != "" {
			last.body = append(last.body, "")
		}
		sections = append(sections, section{heading: heading, body: []string{""}})
	}

	focus := core.OneLine(ckpt.ActiveFocus)
	note := focus
	if len(ckpt.ManualEdits) > 0 && core.OneLine(ckpt.ManualEdits[0]) != "" {
		note = core.OneLine(ckpt.ManualEdits[0])
	}
	if note == "" {
		note = "checkpoint"
	}
	newBullet := fmt.Sprintf("- %s: %s", ckpt.ID, note)

	if focus != "" && !has("## Focus") {
		add("## Focus")
	}
	if !has("## Recent") {
		add("## Recent (last 3 checkpoints)")
	}
	if len(ckpt.NextSteps) > 0 && !has("## Next steps") {
		add("## Next steps")
	}

	for i, sec := range sections {
		switch {
		case sec.heading == "":
			for j, l := range sec.body {
				if strings.HasPrefix(l, "# ") {
					sec.body[j] = fmt.Sprintf("# Active Context — updated %s", ckpt.ID)
					break
				}
			}
		case strings.HasPrefix(sec.heading, "## Focus"):
			if focus != "" {
				sec.body = []string{"", focus, ""}
			}
		case strings.HasPrefix(sec.heading, "## Recent"):
			var kept []string
			for _, l := range sec.body {
				t := strings.TrimSpace(l)
				if strings.HasPrefix(t, "- ") && t != "- Initialized memory bank layout." && !strings.HasPrefix(t, "- "+ckpt.ID+":") {
					kept = append(kept, t)
				}
			}
			bullets := append([]string{newBullet}, kept...)
			if len(bullets) > 3 {
				bullets = bullets[:3]
			}
			sec.body = append([]string{""}, bullets...)
			sec.body = append(sec.body, "")
		case strings.HasPrefix(sec.heading, "## Next steps"):
			if len(ckpt.NextSteps) > 0 {
				sec.body = []string{""}
				for n, step := range ckpt.NextSteps {
					sec.body = append(sec.body, fmt.Sprintf("%d. %s", n+1, core.OneLine(step)))
				}
				sec.body = append(sec.body, "")
			}
		}
		sections[i] = sec
	}

	var out []string
	for _, sec := range sections {
		if sec.heading != "" {
			out = append(out, sec.heading)
		}
		out = append(out, sec.body...)
	}
	// Trim trailing blank lines, keep exactly one final newline.
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	result := strings.Join(out, "\n") + "\n"
	if crlf {
		result = strings.ReplaceAll(result, "\n", "\r\n")
	}
	return core.WriteAtomic(path, []byte(result), 0644)
}

// LoadSnapshot reads a specific checkpoint snapshot from disk.
func LoadSnapshot(bankDir, ckptID string) (*types.Checkpoint, error) {
	path := filepath.Join(CheckpointDir(bankDir), fmt.Sprintf("%s.json", ckptID))
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read checkpoint at %s: %w", path, err)
	}

	var ckpt types.Checkpoint
	if err := json.Unmarshal(data, &ckpt); err != nil {
		return nil, fmt.Errorf("failed to parse checkpoint JSON: %w", err)
	}
	return &ckpt, nil
}

// ListSnapshots returns all stored checkpoint IDs ordered chronologically.
func ListSnapshots(bankDir string) ([]string, error) {
	dir := CheckpointDir(bankDir)
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var ids []string
	for _, entry := range entries {
		if !entry.IsDir() && filepath.Ext(entry.Name()) == ".json" {
			name := entry.Name()
			id := name[:len(name)-len(".json")]
			ids = append(ids, id)
		}
	}
	// ckpt_<date>_<time>[-n]: order by timestamp, then numeric suffix.
	sort.Slice(ids, func(i, j int) bool {
		bi, ni := splitID(ids[i])
		bj, nj := splitID(ids[j])
		if bi != bj {
			return bi < bj
		}
		return ni < nj
	})
	return ids, nil
}

func splitID(id string) (string, int) {
	if i := strings.LastIndex(id, "-"); i >= 0 {
		if n, err := strconv.Atoi(id[i+1:]); err == nil {
			return id[:i], n
		}
	}
	return id, 1
}
