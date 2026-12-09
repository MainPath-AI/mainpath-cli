package backendcheck

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckOK(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "package.json"), `{}`)
	mustWrite(t, filepath.Join(root, "src", "main.ts"), `void 0;`)
	if issues := Check(root); len(issues) != 0 {
		t.Fatalf("issues: %#v", issues)
	}
}

func TestCheckMissing(t *testing.T) {
	root := t.TempDir()
	issues := Check(root)
	if len(issues) != 2 {
		t.Fatalf("want 2 issues, got %#v", issues)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
