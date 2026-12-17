package cliinstall

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestHomebrewExecutableSurvivesUpgrade(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Homebrew uses Unix symlinks")
	}
	prefix := t.TempDir()
	opt := filepath.Join(prefix, "opt", "mainpath")
	stable := filepath.Join(opt, "bin", "mainpath")
	if err := os.Mkdir(filepath.Dir(opt), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, version := range []string{"0.45.0", "0.46.0"} {
		keg := filepath.Join(prefix, "Cellar", "mainpath", version)
		exe := filepath.Join(keg, "bin", "mainpath")
		if err := os.MkdirAll(filepath.Dir(exe), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(exe, []byte(version), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Remove(opt); err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		if err := os.Symlink(keg, opt); err != nil {
			t.Fatal(err)
		}
		want, err := filepath.EvalSymlinks(filepath.Dir(filepath.Dir(opt)))
		if err != nil {
			t.Fatal(err)
		}
		if got := HomebrewExecutable(exe); got != filepath.Join(want, "opt", "mainpath", "bin", "mainpath") {
			t.Fatalf("stable path for %s: %q", version, got)
		}
		if got, err := os.ReadFile(stable); err != nil || string(got) != version {
			t.Fatalf("stable executable after upgrade = %q, %v", got, err)
		}
	}
	other := filepath.Join(prefix, "mainpath")
	if err := os.WriteFile(other, nil, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := HomebrewExecutable(other); got != "" {
		t.Fatalf("standalone install was classified as Homebrew: %q", got)
	}
}
