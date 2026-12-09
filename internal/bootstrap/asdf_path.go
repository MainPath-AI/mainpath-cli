package bootstrap

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Agent processes often start without the shell initialization that exposes
// the installed asdf binary and its shims. Use those directories in this
// process and its children without editing the user's shell profile.
func ConfigureAsdfPath() {
	if runtime.GOOS == "windows" {
		return
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return
	}
	asdf := os.Getenv("ASDF_DIR")
	if asdf == "" {
		asdf = filepath.Join(home, ".asdf")
	}
	data := os.Getenv("ASDF_DATA_DIR")
	if data == "" {
		data = filepath.Join(home, ".asdf")
	}
	entries := filepath.SplitList(os.Getenv("PATH"))
	var missing []string
	for _, dir := range []string{filepath.Join(data, "shims"), filepath.Join(asdf, "bin")} {
		if slices.Contains(entries, dir) {
			continue
		}
		if info, err := os.Stat(dir); err == nil && info.IsDir() {
			missing = append(missing, dir)
		}
	}
	if len(missing) > 0 {
		_ = os.Setenv("PATH", strings.Join(append(missing, entries...), string(os.PathListSeparator)))
	}
}
