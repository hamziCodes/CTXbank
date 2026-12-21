package core

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const (
	lockStaleAfter = 30 * time.Second
	lockTimeout    = 20 * time.Second
)

// EnsureStateDir creates memory-bank/.state/ with its own .gitignore, so the
// dashboard token and checkpoints stay out of git even when the repository
// .gitignore was never touched (MCP or `ctx ui` can create the bank).
func EnsureStateDir(bankDir string) (string, error) {
	dir := filepath.Join(bankDir, StateDirname)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", fmt.Errorf("failed to create %s: %w", dir, err)
	}
	ignore := filepath.Join(dir, ".gitignore")
	if f, err := os.OpenFile(ignore, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644); err == nil {
		_, _ = f.WriteString("*\n")
		_ = f.Close()
	}
	return dir, nil
}

// WithLock runs fn while holding an exclusive cross-process lock on the bank.
// Every read-modify-write of bank files must go through it: CLI, MCP server and
// dashboard are separate processes that share the same files.
// The lock is not reentrant.
func WithLock(bankDir string, fn func() error) error {
	dir, err := EnsureStateDir(bankDir)
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "lock")
	deadline := time.Now().Add(lockTimeout)
	for wait := time.Millisecond; ; {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err == nil {
			_ = f.Close()
			break
		}
		// A crashed process leaves the file behind; reclaim it once stale.
		if info, statErr := os.Stat(path); statErr == nil && time.Since(info.ModTime()) > lockStaleAfter {
			_ = os.Remove(path)
			continue
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("memory bank is locked by another process (delete %s if none is running): %w", path, err)
		}
		time.Sleep(wait)
		if wait < 40*time.Millisecond {
			wait *= 2
		}
	}
	defer os.Remove(path)
	return fn()
}
