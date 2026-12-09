package configdir

import (
	"os"
	"path/filepath"
)

// Dir is the MainPath config directory. Existing installs keep working via
// ~/.config/application-platform until that directory is the only one present.
func Dir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	primary := filepath.Join(home, ".config", "mainpath")
	legacy := filepath.Join(home, ".config", "application-platform")
	if isDir(primary) {
		return primary, nil
	}
	if isDir(legacy) {
		return legacy, nil
	}
	return primary, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
