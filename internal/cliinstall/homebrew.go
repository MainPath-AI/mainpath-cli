package cliinstall

import (
	"os"
	"path/filepath"
)

// HomebrewExecutable returns the stable executable path for a MainPath keg.
// A versioned Cellar path disappears when Homebrew cleans up after an upgrade.
func HomebrewExecutable(executable string) string {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return ""
	}
	bin := filepath.Dir(resolved)
	version := filepath.Dir(bin)
	formula := filepath.Dir(version)
	cellar := filepath.Dir(formula)
	if filepath.Base(resolved) != "mainpath" || filepath.Base(bin) != "bin" ||
		filepath.Base(formula) != "mainpath" || filepath.Base(cellar) != "Cellar" {
		return ""
	}
	return filepath.Join(filepath.Dir(cellar), "opt", "mainpath", "bin", "mainpath")
}

func UsesHomebrew() bool {
	executable, err := os.Executable()
	return err == nil && HomebrewExecutable(executable) != ""
}
