//go:build windows

package bootstrap

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	windowsPathBaseOnce sync.Once
	windowsPathBase     string
	windowsPathFront    []string
)

func captureWindowsPathBase() {
	windowsPathBaseOnce.Do(func() {
		windowsPathBase = strings.Join(uniquePathEntries(splitWindowsPathEnv(os.Getenv("PATH"))), ";")
	})
}

func rebuildWindowsPath(front []string, prefixes []string) string {
	captureWindowsPathBase()
	merged := make([]string, 0, len(front)+len(prefixes)+8)
	merged = append(merged, front...)
	merged = append(merged, prefixes...)
	merged = append(merged, splitWindowsPathEnv(windowsPathBase)...)
	return strings.Join(uniquePathEntries(merged), ";")
}

func rememberWindowsPathFront(dir string) {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return
	}
	windowsPathFront = uniquePathEntries(append([]string{filepath.Clean(dir)}, windowsPathFront...))
}
