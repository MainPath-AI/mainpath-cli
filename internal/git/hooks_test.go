package git

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallPreCommitHook(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if err := InstallPreCommitHook(); err != nil {
		t.Fatalf("InstallPreCommitHook() error: %v", err)
	}

	dir, err := PlatformGitHooksDir()
	if err != nil {
		t.Fatalf("PlatformGitHooksDir() error: %v", err)
	}

	hookPath := filepath.Join(dir, "pre-commit")
	data, err := os.ReadFile(hookPath)
	if err != nil {
		t.Fatalf("read hook: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "mainpath git pre-commit check") || !strings.Contains(content, "mp git pre-commit check") || !strings.Contains(content, "ap git pre-commit check") {
		t.Fatalf("unexpected hook content: %q", content)
	}
}
