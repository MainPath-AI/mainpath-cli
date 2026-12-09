package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDockerDesktopExe(t *testing.T) {
	t.Run("uses ProgramFiles when exe exists", func(t *testing.T) {
		dir := t.TempDir()
		exeDir := filepath.Join(dir, "Docker", "Docker")
		if err := os.MkdirAll(exeDir, 0o755); err != nil {
			t.Fatal(err)
		}
		exePath := filepath.Join(exeDir, "Docker Desktop.exe")
		if err := os.WriteFile(exePath, []byte("stub"), 0o644); err != nil {
			t.Fatal(err)
		}

		t.Setenv("ProgramFiles", dir)
		got := resolveDockerDesktopExe()
		if got != exePath {
			t.Fatalf("got %q, want %q", got, exePath)
		}
	})

	t.Run("returns empty when not installed", func(t *testing.T) {
		t.Setenv("ProgramFiles", t.TempDir())
		if got := resolveDockerDesktopExe(); got != "" {
			t.Fatalf("got %q, want empty", got)
		}
	})
}
