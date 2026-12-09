package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSetupLoginRestoresLegacyFileIfProfileSwitchFails(t *testing.T) {
	for _, existing := range []bool{false, true} {
		dir := t.TempDir()
		legacy := filepath.Join(dir, "legacy")
		next := filepath.Join(dir, "next")
		backup := ""
		if existing {
			backup = filepath.Join(dir, "backup")
			for _, path := range []string{legacy, backup} {
				if err := os.WriteFile(path, []byte("previous"), 0600); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := os.WriteFile(next, []byte("replacement"), 0600); err != nil {
			t.Fatal(err)
		}
		err := switchLoginFiles(legacy, next, backup, filepath.Join(dir, "accounts"), filepath.Join(dir, "missing"))
		if err == nil {
			t.Fatal("accepted incomplete switch")
		}
		value, err := os.ReadFile(legacy)
		if existing && (err != nil || string(value) != "previous") || !existing && !os.IsNotExist(err) {
			t.Fatal("incomplete switch left stale credential")
		}
	}
}
