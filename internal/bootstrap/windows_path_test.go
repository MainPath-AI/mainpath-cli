//go:build windows

package bootstrap

import (
	"os"
	"strings"
	"sync"
	"testing"
)

func TestRefreshWindowsPathDoesNotGrowUnbounded(t *testing.T) {
	original := os.Getenv("PATH")
	t.Cleanup(func() {
		_ = os.Setenv("PATH", original)
		windowsPathBaseOnce = sync.Once{}
		windowsPathBase = ""
		windowsPathFront = nil
	})

	windowsPathBaseOnce = sync.Once{}
	windowsPathBase = ""
	windowsPathFront = nil
	_ = os.Setenv("PATH", `C:\Windows\system32;C:\nvm4w\nodejs`)

	refreshWindowsPath()
	first := os.Getenv("PATH")
	for i := 0; i < 20; i++ {
		refreshWindowsPath()
	}
	second := os.Getenv("PATH")
	if first != second {
		t.Fatalf("PATH changed after repeated refresh: len %d -> %d", len(first), len(second))
	}
	if len(second) > 6000 {
		t.Fatalf("PATH unexpectedly large: %d", len(second))
	}
	if !strings.Contains(strings.ToLower(second), "nodejs") {
		t.Fatalf("expected nodejs path in PATH, got %q", second)
	}
}
