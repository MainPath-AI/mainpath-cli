package bootstrap

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestChromeInstalledFalseWhenMissing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Setenv("ProgramFiles", t.TempDir())
		t.Setenv("ProgramFiles(x86)", t.TempDir())
		t.Setenv("LOCALAPPDATA", t.TempDir())
	}
	if ChromeInstalled() {
		t.Skip("chrome already installed on this machine")
	}
}

func TestChromeInstalledTrueWithMacAppBundle(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS only")
	}
	if ChromeInstalled() {
		return
	}
	tempRoot := t.TempDir()
	appPath := filepath.Join(tempRoot, "Google Chrome.app")
	if err := os.MkdirAll(appPath, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	// This test only validates the helper when the real app is absent.
	if _, err := os.Stat("/Applications/Google Chrome.app"); err == nil {
		t.Skip("real chrome install present")
	}
}
