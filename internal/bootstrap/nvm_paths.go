package bootstrap

import (
	"path/filepath"
	"strings"
)

func sanitizeNvmPath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || path == "." || path == ".." {
		return ""
	}

	path = filepath.Clean(path)
	if path == "." || path == ".." {
		return ""
	}
	if !isAbsoluteWindowsPath(path) {
		return ""
	}
	return path
}

func isAbsoluteWindowsPath(path string) bool {
	if path == "" {
		return false
	}
	if strings.HasPrefix(path, `\\`) {
		return true
	}
	if len(path) >= 3 && path[1] == ':' {
		switch path[2] {
		case '\\', '/':
			return true
		}
	}
	return false
}

func nvmVersionDirectoryNames(version string) []string {
	version = strings.TrimSpace(strings.TrimPrefix(version, "v"))
	if version == "" {
		return nil
	}
	return []string{"v" + version, version}
}
