//go:build windows

package storage

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	modKernel32      = syscall.NewLazyDLL("kernel32.dll")
	procLockFileEx   = modKernel32.NewProc("LockFileEx")
	procUnlockFileEx = modKernel32.NewProc("UnlockFileEx")
)

const lockfileExclusiveLock = 0x00000002

// lockDataDir acquires an advisory cross-process file lock on Windows using LockFileEx.
func lockDataDir(dir, baseName string) func() {
	if dir == "" || baseName == "" {
		return func() {}
	}
	lockPath := filepath.Join(dir, "."+baseName+".lock")
	f, err := os.OpenFile(lockPath, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}
	}
	var ol syscall.Overlapped
	r1, _, _ := procLockFileEx.Call(
		f.Fd(),
		uintptr(lockfileExclusiveLock),
		0,
		1,
		0,
		uintptr(unsafe.Pointer(&ol)),
	)
	if r1 == 0 {
		_ = f.Close()
		return func() {}
	}
	return func() {
		var uol syscall.Overlapped
		_, _, _ = procUnlockFileEx.Call(
			f.Fd(),
			0,
			1,
			0,
			uintptr(unsafe.Pointer(&uol)),
		)
		_ = f.Close()
	}
}

// syncDir is a no-op on Windows: directory handles cannot be flushed the way
// they can on POSIX systems.
func syncDir(string) {}

// ERROR_DISK_FULL / ERROR_HANDLE_DISK_FULL.
const (
	errorDiskFull       syscall.Errno = 112
	errorHandleDiskFull syscall.Errno = 39
)

// IsNoSpace reports whether err indicates the filesystem ran out of space.
func IsNoSpace(err error) bool {
	return errors.Is(err, errorDiskFull) || errors.Is(err, errorHandleDiskFull) || errors.Is(err, syscall.ENOSPC)
}
