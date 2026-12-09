//go:build windows

package projectimport

import (
	"os"

	"golang.org/x/sys/windows"
)

func lockImport(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}

func syncJournalDir(path string) error { return nil }
