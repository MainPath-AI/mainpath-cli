package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRunLocalWithBothProjectDirectories(t *testing.T) {
	root := t.TempDir()
	preferred, legacy := filepath.Join(root, MainPathProjectDirectory, "run-local.json"), filepath.Join(root, RunLocalFile)
	for path, id := range map[string]string{legacy: "legacy", preferred: "current"} {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(`{"projectId":"`+id+`"}`), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	assertProject := func(want string) {
		t.Helper()
		settings, err := LoadRunLocal(root)
		if err != nil {
			t.Fatal(err)
		}
		if settings.ProjectID != want {
			t.Errorf("project ID = %q; want %q", settings.ProjectID, want)
		}
	}
	assertProject("current")
	if err := os.Remove(preferred); err != nil {
		t.Fatal(err)
	}
	assertProject("legacy")
}
