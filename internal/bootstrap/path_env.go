package bootstrap

import (
	"path/filepath"
	"strings"
)

func splitWindowsPathEnv(path string) []string {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	if looksLikeUnixPathList(path) {
		return convertUnixPathList(path)
	}
	parts := strings.Split(path, ";")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if converted := convertUnixPathEntry(part); converted != "" {
			out = append(out, converted)
			continue
		}
		out = append(out, filepath.Clean(part))
	}
	return out
}

func looksLikeUnixPathList(path string) bool {
	if strings.Contains(path, ";") {
		return false
	}
	lower := strings.ToLower(path)
	return strings.Contains(lower, "/c/") ||
		strings.Contains(lower, "/d/") ||
		strings.HasPrefix(lower, "/mingw") ||
		strings.HasPrefix(lower, "/usr/") ||
		strings.HasPrefix(lower, "/bin")
}

func convertUnixPathList(path string) []string {
	parts := strings.Split(path, ":")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if converted := convertUnixPathEntry(part); converted != "" {
			out = append(out, converted)
		}
	}
	return out
}

func convertUnixPathEntry(entry string) string {
	entry = strings.TrimSpace(entry)
	if entry == "" {
		return ""
	}
	// Git Bash / MSYS style: /c/Users/...
	// Always emit Windows separators — these helpers run in CI on Linux too
	// (go test ./...), while the converted values are consumed on Windows hosts.
	if len(entry) >= 3 && entry[0] == '/' && isAlphaByte(entry[1]) && entry[2] == '/' {
		drive := strings.ToUpper(string(entry[1]))
		rest := strings.ReplaceAll(entry[3:], "/", `\`)
		for strings.Contains(rest, `\\`) {
			rest = strings.ReplaceAll(rest, `\\`, `\`)
		}
		rest = strings.Trim(rest, `\`)
		if rest == "" {
			return drive + `:\`
		}
		return drive + `:\` + rest
	}
	return ""
}

func isAlphaByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

func uniquePathEntries(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		value = filepath.Clean(value)
		key := strings.ToLower(value)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}
