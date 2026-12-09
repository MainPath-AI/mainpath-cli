//go:build windows

package bootstrap

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/androidsdk"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func ensureToolVersionsWindows(repoRoot string, versions []ToolVersion) error {
	refreshWindowsPath()
	for _, tv := range versions {
		switch tv.Plugin {
		case "flutter":
			if err := ensureWindowsFlutter(repoRoot, tv.Version); err != nil {
				return err
			}
		case "java":
			if err := ensureWindowsJava(tv.Version); err != nil {
				return err
			}
		case "nodejs":
			if err := ensureWindowsNodeTooling(tv.Version); err != nil {
				return err
			}
		case "hugo":
			if err := ensureWindowsHugo(tv.Version); err != nil {
				return err
			}
		case "php":
			if err := ensureWindowsPhpTooling(tv.Version); err != nil {
				return err
			}
		default:
			output.Warn("No Windows bootstrap configured for plugin %q", tv.Plugin)
		}
	}
	output.Info("Tool versions ready")
	return nil
}

func installWindowsToolVersion(repoRoot string, tv ToolVersion) error {
	switch tv.Plugin {
	case "flutter", "java", "nodejs", "hugo", "php":
		return ensureToolVersionsWindows(repoRoot, []ToolVersion{tv})
	default:
		if executil.CommandExists(tv.Plugin) {
			return nil
		}
		return fmt.Errorf("no Windows installer for %s", tv.Plugin)
	}
}

func execWindowsTool(repoRoot, tool string, args ...string) error {
	refreshWindowsPath()
	exe, err := ResolveTool(repoRoot, tool)
	if err != nil {
		output.Error("Required tool %q was not found.", tool)
		if tool == "hugo" {
			output.Info("Hugo is taken from the hvm cache for the version in .tool-versions, not from PATH.")
		}
		os.Exit(1)
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = repoRoot
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func ResolveExecutable(tool string) (string, error) {
	return resolveWindowsExecutable(tool)
}

func ResolveTool(repoRoot, tool string) (string, error) {
	refreshWindowsPath()
	switch tool {
	case "hugo":
		return resolveWindowsHugo(repoRoot)
	case "flutter":
		return resolveWindowsFlutter(repoRoot)
	default:
		return resolveWindowsExecutable(tool)
	}
}

func CommandExists(tool string) bool {
	_, err := ResolveExecutable(tool)
	return err == nil
}

func refreshWindowsPath() {
	// Rebuild from a captured base PATH so repeated resolve/exec calls cannot
	// balloon PATH past the ~8191 char Windows limit (breaks cmd.exe "node").
	ensureWindowsNvmEnv()
	extra := windowsPathPrefixes()
	_ = os.Setenv("PATH", rebuildWindowsPath(windowsPathFront, extra))
	if sdk := androidsdk.Home(); sdk != "" {
		_ = os.Setenv("ANDROID_HOME", sdk)
		_ = os.Setenv("ANDROID_SDK_ROOT", sdk)
	}
}

func windowsPathPrefixes() []string {
	pf := windowsProgramFiles()
	pf86 := windowsProgramFilesX86()
	local := windowsLocalAppData()
	appdata := windowsAppData()

	// Node/nvm first: npm lifecycle scripts invoke bare `node` via cmd.exe.
	extra := []string{}
	if nvmSymlink := windowsNvmSymlink(); nvmSymlink != "" {
		extra = append(extra, nvmSymlink)
	}
	if nvmHome := windowsNvmHome(); nvmHome != "" {
		extra = append(extra, nvmHome)
	}
	extra = append(extra,
		filepath.Join(pf, "nodejs"),
		filepath.Join(pf, "nvm"),
		filepath.Join(pf86, "nodejs"),
		filepath.Join(pf, "Dart", "dart-sdk", "bin"),
		`C:\tools\dart-sdk\bin`,
		filepath.Join(pf, "Git", "cmd"),
		filepath.Join(pf, "Git", "bin"),
		filepath.Join(pf, "Git", "usr", "bin"),
		filepath.Join(pf, "CMake", "bin"),
		filepath.Join(pf, "nuget"),
		filepath.Join(pf, "Docker", "Docker", "resources", "bin"),
	)
	extra = append(extra, windowsDartSdkBinCandidates()...)

	if local != "" {
		extra = append(extra,
			filepath.Join(local, "ap-cli"),
			filepath.Join(local, "hvm"),
			filepath.Join(local, "hvm", "default"),
			filepath.Join(local, "Microsoft", "WinGet", "Links"),
			filepath.Join(local, "Pub", "Cache", "bin"),
			filepath.Join(local, "nvm"),
			filepath.Join(local, "ap", "tools"),
		)
	}
	if appdata != "" {
		extra = append(extra,
			filepath.Join(appdata, "npm"),
			filepath.Join(appdata, "nvm"),
		)
	}
	if pvmBin := windowsPvmBin(); pvmBin != "" {
		extra = append(extra, pvmBin)
	}
	home := windowsUserProfile()
	if home != "" {
		extra = append(extra,
			filepath.Join(home, "fvm", "default", "bin"),
			filepath.Join(home, "scoop", "shims"),
		)
	}
	if choco := windowsChocolateyBin(); choco != "" {
		extra = append(extra, choco)
	}
	if scoop := strings.TrimSpace(os.Getenv("SCOOP")); scoop != "" {
		extra = append(extra, filepath.Join(scoop, "shims"))
	}
	if sdkPrefixes := androidsdk.PathPrefixes(); len(sdkPrefixes) > 0 {
		extra = append(extra, sdkPrefixes...)
	}

	return uniquePathEntries(extra)
}

func uniqueStrings(values []string) []string {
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

func ensureWindowsNvmEnv() {
	ensureWindowsNvmConfigured()
}

func windowsProgramFiles() string {
	if v := os.Getenv("ProgramFiles"); v != "" {
		return v
	}
	return `C:\Program Files`
}

func windowsProgramFilesX86() string {
	if v := os.Getenv("ProgramFiles(x86)"); v != "" {
		return v
	}
	return `C:\Program Files (x86)`
}

func windowsLocalAppData() string {
	if v := os.Getenv("LOCALAPPDATA"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "AppData", "Local")
}

func windowsAppData() string {
	if v := os.Getenv("APPDATA"); v != "" {
		return v
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "AppData", "Roaming")
}

func windowsNvmHome() string {
	if v := sanitizeNvmPath(os.Getenv("NVM_HOME")); v != "" && dirExists(v) {
		return v
	}
	local := windowsLocalAppData()
	appdata := windowsAppData()
	pf := windowsProgramFiles()
	candidates := []string{
		filepath.Join(appdata, "nvm"),
		filepath.Join(local, "nvm"),
		filepath.Join(pf, "nvm"),
	}
	for _, candidate := range candidates {
		if dirExists(candidate) {
			settings := readNvmSettings(candidate)
			if root := sanitizeNvmPath(settings["root"]); root != "" && dirExists(root) {
				return root
			}
			return candidate
		}
	}
	return ""
}

func windowsNvmSymlink() string {
	nvmHome := windowsNvmHome()
	if nvmHome != "" {
		settings := readNvmSettings(nvmHome)
		if symlink := sanitizeNvmPath(settings["path"]); symlink != "" {
			return symlink
		}
	}
	if v := sanitizeNvmPath(os.Getenv("NVM_SYMLINK")); v != "" {
		return v
	}
	return filepath.Join(windowsProgramFiles(), "nodejs")
}

func resolveWindowsExecutable(tool string) (string, error) {
	refreshWindowsPath()
	// Prefer explicit install locations before PATH lookups. On Windows, PATH can
	// surface Chocolatey shims or pub-global wrappers that are less reliable than
	// the known install roots (and vice versa depending on tool).
	for _, candidate := range windowsKnownExecutableCandidates(tool) {
		if fileExists(candidate) {
			return candidate, nil
		}
	}
	if p, err := exec.LookPath(tool); err == nil {
		return p, nil
	}
	for _, suffix := range []string{".cmd", ".bat", ".exe"} {
		if p, err := exec.LookPath(tool + suffix); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("not found: %s", tool)
}

func windowsKnownExecutableCandidates(tool string) []string {
	local := windowsLocalAppData()
	appdata := windowsAppData()
	pf := windowsProgramFiles()
	pf86 := windowsProgramFilesX86()

	switch tool {
	case "nvm":
		var candidates []string
		if v := strings.TrimSpace(os.Getenv("NVM_HOME")); v != "" {
			candidates = append(candidates, filepath.Join(v, "nvm.exe"))
		}
		candidates = append(candidates,
			filepath.Join(local, "nvm", "nvm.exe"),
			filepath.Join(appdata, "nvm", "nvm.exe"),
			filepath.Join(pf, "nvm", "nvm.exe"),
		)
		return candidates
	case "node":
		var candidates []string
		if v := sanitizeNvmPath(os.Getenv("NVM_SYMLINK")); v != "" {
			candidates = append(candidates, filepath.Join(v, "node.exe"))
		}
		candidates = append(candidates,
			filepath.Join(pf, "nodejs", "node.exe"),
			filepath.Join(pf86, "nodejs", "node.exe"),
			filepath.Join(local, "nvm", "nodejs", "node.exe"),
		)
		for _, versionDir := range nvmInstalledVersionDirectories() {
			candidates = append(candidates, filepath.Join(versionDir, "node.exe"))
		}
		return candidates
	case "npm":
		var candidates []string
		if v := sanitizeNvmPath(os.Getenv("NVM_SYMLINK")); v != "" {
			candidates = append(candidates, filepath.Join(v, "npm.cmd"))
		}
		candidates = append(candidates,
			filepath.Join(pf, "nodejs", "npm.cmd"),
			filepath.Join(appdata, "npm", "npm.cmd"),
		)
		for _, versionDir := range nvmInstalledVersionDirectories() {
			candidates = append(candidates, filepath.Join(versionDir, "npm.cmd"))
		}
		return candidates
	case "dart":
		candidates := []string{
			filepath.Join(pf, "Dart", "dart-sdk", "bin", "dart.exe"),
			`C:\tools\dart-sdk\bin\dart.exe`,
		}
		candidates = append(candidates, windowsDartSdkBinCandidates()...)
		for i, bin := range candidates {
			if filepath.Base(bin) != "dart.exe" && filepath.Base(bin) != "dart.bat" && filepath.Base(bin) != "dart" {
				candidates[i] = filepath.Join(bin, "dart.exe")
			}
		}
		return candidates
	case "fvm":
		// Prefer Chocolatey/Scoop shims when present; pub-global fvm.bat can fail with
		// mismatched Dart kernel binaries on Windows.
		candidates := []string{}
		if choco := windowsChocolateyBin(); choco != "" {
			candidates = append(candidates,
				filepath.Join(choco, "fvm.exe"),
				filepath.Join(choco, "fvm.bat"),
				filepath.Join(choco, "fvm.cmd"),
			)
		}
		candidates = append(candidates,
			filepath.Join(local, "Pub", "Cache", "bin", "fvm.bat"),
			filepath.Join(local, "Pub", "Cache", "bin", "fvm.cmd"),
			filepath.Join(local, "Pub", "Cache", "bin", "fvm"),
			filepath.Join(local, "Pub", "Cache", "bin", "fvm.exe"),
		)
		home := windowsUserProfile()
		if home != "" {
			candidates = append(candidates,
				filepath.Join(home, "scoop", "shims", "fvm.exe"),
				filepath.Join(home, "scoop", "shims", "fvm"),
			)
		}
		return candidates
	case "flutter":
		home := windowsUserProfile()
		candidates := []string{}
		if home != "" {
			candidates = append(candidates,
				filepath.Join(home, "fvm", "default", "bin", "flutter.bat"),
				filepath.Join(home, "fvm", "default", "bin", "flutter.cmd"),
				filepath.Join(home, "fvm", "default", "bin", "flutter.exe"),
			)
		}
		return candidates
	case "hvm":
		return []string{filepath.Join(local, "hvm", "hvm.exe")}
	case "pvm":
		return []string{filepath.Join(windowsPvmBin(), "pvm.exe")}
	case "php":
		bin := windowsPvmBin()
		return []string{
			filepath.Join(bin, "php.bat"),
			filepath.Join(bin, "php"),
			filepath.Join(bin, "php.exe"),
		}
	case "composer":
		bin := windowsPvmBin()
		return []string{
			filepath.Join(bin, "composer.bat"),
			filepath.Join(bin, "composer"),
			filepath.Join(bin, "composer.phar"),
		}
	case "ap":
		return []string{filepath.Join(local, "ap-cli", "ap.exe")}
	default:
		return nil
	}
}

func windowsUserProfile() string {
	if v := strings.TrimSpace(os.Getenv("USERPROFILE")); v != "" {
		return v
	}
	return strings.TrimSpace(os.Getenv("HOME"))
}

func windowsChocolateyBin() string {
	if v := strings.TrimSpace(os.Getenv("ChocolateyInstall")); v != "" {
		return filepath.Join(v, "bin")
	}
	if programData := strings.TrimSpace(os.Getenv("ProgramData")); programData != "" {
		return filepath.Join(programData, "chocolatey", "bin")
	}
	return `C:\ProgramData\chocolatey\bin`
}

func windowsDartSdkBinCandidates() []string {
	var bins []string
	local := windowsLocalAppData()
	if local != "" {
		packages := filepath.Join(local, "Microsoft", "WinGet", "Packages")
		if entries, err := os.ReadDir(packages); err == nil {
			for _, entry := range entries {
				if !entry.IsDir() {
					continue
				}
				name := strings.ToLower(entry.Name())
				if !strings.Contains(name, "dart") {
					continue
				}
				candidate := filepath.Join(packages, entry.Name(), "dart-sdk", "bin")
				if dirExists(candidate) {
					bins = append(bins, candidate)
				}
			}
		}
	}
	home := windowsUserProfile()
	if home != "" {
		candidate := filepath.Join(home, "fvm", "default", "bin")
		if dirExists(candidate) {
			bins = append(bins, candidate)
		}
	}
	return bins
}

func runWindowsTool(tool string, args ...string) error {
	return runWindowsToolIn("", tool, args...)
}

func runWindowsToolIn(dir, tool string, args ...string) error {
	exe, err := resolveWindowsExecutable(tool)
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, args...)
	if dir != "" {
		cmd.Dir = dir
	}
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func dirExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
