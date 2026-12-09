package config

import (
	"os"
	"path/filepath"
)

const (
	MainPathProjectDirectory = ".mainpath"
	LegacyProjectDirectory   = ".application-platform"
)

// ProjectFileCandidates returns the new location and then the compatibility path.
func ProjectFileCandidates(root string, parts ...string) [2]string {
	return [2]string{
		filepath.Join(root, MainPathProjectDirectory, filepath.Join(parts...)),
		filepath.Join(root, LegacyProjectDirectory, filepath.Join(parts...)),
	}
}

// ProjectFile selects the present file. New files follow the directory already
// used by the project, so existing checkouts continue to write to the same paths.
func ProjectFile(root string, parts ...string) string {
	candidates := ProjectFileCandidates(root, parts...)
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); !os.IsNotExist(err) {
			return candidate
		}
	}
	if info, err := os.Stat(filepath.Join(root, MainPathProjectDirectory)); err == nil && info.IsDir() {
		return candidates[0]
	}
	return candidates[1]
}
