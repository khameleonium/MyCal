//go:build !windows

package storage

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// lockDataDir acquires an advisory cross-process file lock for the given
// calendar base name inside dir so concurrent CLI/TUI/Web saves never race.
func lockDataDir(dir, baseName string) func() {
	if dir == "" || baseName == "" {
		return func() {}
	}
	lockPath := filepath.Join(dir, "."+baseName+".lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		_ = f.Close()
		return func() {}
	}
	return func() {
		_ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
		_ = f.Close()
	}
}

// syncDir flushes a directory entry so a freshly renamed file survives a crash.
func syncDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	defer d.Close()
	_ = d.Sync()
}

// IsNoSpace reports whether err indicates the filesystem ran out of space.
func IsNoSpace(err error) bool {
	return errors.Is(err, syscall.ENOSPC)
}
