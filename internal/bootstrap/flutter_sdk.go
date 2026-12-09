package bootstrap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var dartFlutterSdkPathPattern = regexp.MustCompile(`"dart\.flutterSdkPath"\s*:\s*"([^"]+)"`)

// flutterExecutableCandidates lists Flutter binaries for a project.
// FVM 3+ pins the SDK at .fvm/versions/<version>. The legacy path is
// .fvm/flutter_sdk. The VS Code Dart extension only injects that SDK into
// new terminals, so ap must invoke the binary itself.
func flutterExecutableCandidates(repoRoot string, cacheHomes []string) []string {
	var candidates []string
	addBin := func(dir string) {
		dir = strings.TrimSpace(dir)
		if dir == "" {
			return
		}
		for _, name := range []string{"flutter.bat", "flutter.cmd", "flutter.exe", "flutter"} {
			candidates = append(candidates, filepath.Join(dir, name))
		}
	}

	addBin(filepath.Join(repoRoot, ".fvm", "flutter_sdk", "bin"))
	if sdk := vscodeFlutterSDKPath(repoRoot); sdk != "" {
		addBin(filepath.Join(sdk, "bin"))
	}
	for _, version := range pinnedFlutterVersions(repoRoot) {
		addBin(filepath.Join(repoRoot, ".fvm", "versions", version, "bin"))
	}
	if entries, err := os.ReadDir(filepath.Join(repoRoot, ".fvm", "versions")); err == nil {
		for _, entry := range entries {
			name := entry.Name()
			if name == "" || strings.HasPrefix(name, ".") {
				continue
			}
			addBin(filepath.Join(repoRoot, ".fvm", "versions", name, "bin"))
		}
	}
	for _, home := range cacheHomes {
		for _, version := range pinnedFlutterVersions(repoRoot) {
			addBin(filepath.Join(home, "versions", version, "bin"))
		}
		addBin(filepath.Join(home, "default", "bin"))
	}
	return uniqueNonEmpty(candidates)
}

func firstExistingPath(candidates []string) (string, bool) {
	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() {
			return candidate, true
		}
	}
	return "", false
}

func pinnedFlutterVersions(repoRoot string) []string {
	var versions []string
	add := func(version string) {
		version = strings.TrimSpace(version)
		if version == "" {
			return
		}
		versions = append(versions, version)
		if normalized := normalizeFvmFlutterVersion(version); normalized != version {
			versions = append(versions, normalized)
		}
	}

	if raw, err := os.ReadFile(filepath.Join(repoRoot, ".fvm", "version")); err == nil {
		add(string(raw))
	}
	add(jsonStringField(filepath.Join(repoRoot, ".fvmrc"), "flutter"))
	add(jsonStringField(filepath.Join(repoRoot, ".fvm", "fvm_config.json"), "flutterSdkVersion"))
	add(toolVersionsPlugin(repoRoot, "flutter"))
	return uniqueNonEmpty(versions)
}

func vscodeFlutterSDKPath(repoRoot string) string {
	settingsPath := filepath.Join(repoRoot, ".vscode", "settings.json")
	raw, err := os.ReadFile(settingsPath)
	if err != nil {
		return ""
	}
	match := dartFlutterSdkPathPattern.FindSubmatch(raw)
	if len(match) < 2 {
		return ""
	}
	sdk := strings.TrimSpace(string(match[1]))
	sdk = strings.ReplaceAll(sdk, "/", string(filepath.Separator))
	if sdk == "" {
		return ""
	}
	if !filepath.IsAbs(sdk) {
		sdk = filepath.Join(repoRoot, sdk)
	}
	return sdk
}

func jsonStringField(path, field string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return ""
	}
	value, _ := payload[field].(string)
	return strings.TrimSpace(value)
}

func toolVersionsPlugin(repoRoot, plugin string) string {
	raw, err := os.ReadFile(filepath.Join(repoRoot, ".tool-versions"))
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(raw), "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 2 && fields[0] == plugin {
			return fields[1]
		}
	}
	return ""
}

func uniqueNonEmpty(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	var unique []string
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	return unique
}
