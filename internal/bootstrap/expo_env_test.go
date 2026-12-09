package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestApplyExpoEnvFiles(t *testing.T) {
	dir := t.TempDir()
	envPath := filepath.Join(dir, "env", "local.generated.env")
	if err := os.MkdirAll(filepath.Dir(envPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(envPath, []byte("BACKEND_URL=http://localhost:3000\n# comment\nEXPO_PUBLIC_CUSTOM=keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := ApplyExpoEnvFiles(dir, []string{"env/local.generated.env"}); err != nil {
		t.Fatal(err)
	}
	if got := os.Getenv("EXPO_PUBLIC_BACKEND_URL"); got != "http://localhost:3000" {
		t.Fatalf("EXPO_PUBLIC_BACKEND_URL = %q", got)
	}
	if got := os.Getenv("EXPO_PUBLIC_CUSTOM"); got != "keep" {
		t.Fatalf("EXPO_PUBLIC_CUSTOM = %q", got)
	}
}
