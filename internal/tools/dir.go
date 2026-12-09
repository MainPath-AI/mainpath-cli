package tools

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

// ManagedDir is where ap installs optional CLI dependencies (e.g. sops).
func ManagedDir() (string, error) {
	if platform.IsWindows() {
		base := os.Getenv("LOCALAPPDATA")
		if base == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			base = filepath.Join(home, "AppData", "Local")
		}
		return filepath.Join(base, "ap", "tools"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "ap", "tools"), nil
}

func EnsureManagedDir() (string, error) {
	dir, err := ManagedDir()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create tools dir %s: %w", dir, err)
	}
	return dir, nil
}
