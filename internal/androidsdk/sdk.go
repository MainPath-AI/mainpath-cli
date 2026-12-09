package androidsdk

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

func Home() string {
	for _, key := range []string{"ANDROID_HOME", "ANDROID_SDK_ROOT"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			if dirExists(value) {
				return value
			}
		}
	}

	if platform.IsWindows() {
		if local := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); local != "" {
			candidate := filepath.Join(local, "Android", "Sdk")
			if dirExists(candidate) {
				return candidate
			}
		}
	}

	home := strings.TrimSpace(os.Getenv("HOME"))
	if home == "" {
		if userHome, err := os.UserHomeDir(); err == nil {
			home = userHome
		}
	}
	for _, candidate := range []string{
		filepath.Join(home, "Library", "Android", "sdk"),
		filepath.Join(home, "Android", "Sdk"),
	} {
		if dirExists(candidate) {
			return candidate
		}
	}
	return ""
}

func ConfigureEnv() string {
	// Always resolve JAVA_HOME first — macOS /usr/bin/java is a stub without it,
	// and Android cmdline-tools fail with "Unable to locate a Java Runtime".
	ensureJavaHomeEnv()
	sdk := Home()
	if sdk == "" {
		return ""
	}
	os.Setenv("ANDROID_HOME", sdk)
	os.Setenv("ANDROID_SDK_ROOT", sdk)

	prefixes := PathPrefixes()
	if len(prefixes) == 0 {
		return sdk
	}
	sep := ":"
	if platform.IsWindows() {
		sep = ";"
	}
	path := os.Getenv("PATH")
	existing := strings.Split(path, sep)
	seen := make(map[string]struct{}, len(existing)+len(prefixes))
	for _, part := range existing {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		seen[strings.ToLower(part)] = struct{}{}
	}
	var missing []string
	for _, prefix := range prefixes {
		key := strings.ToLower(strings.TrimSpace(prefix))
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		missing = append(missing, prefix)
	}
	if len(missing) == 0 {
		return sdk
	}
	os.Setenv("PATH", strings.Join(missing, sep)+sep+path)
	return sdk
}

func ensureJavaHomeEnv() {
	javaHome := JavaHome()
	if javaHome == "" {
		return
	}
	os.Setenv("JAVA_HOME", javaHome)
	javaBin := filepath.Join(javaHome, "bin")
	sep := ":"
	if platform.IsWindows() {
		sep = ";"
	}
	path := os.Getenv("PATH")
	if !strings.Contains(sep+path+sep, sep+javaBin+sep) {
		os.Setenv("PATH", javaBin+sep+path)
	}
}

// JavaHome resolves a usable JDK for Android cmdline-tools (sdkmanager/avdmanager).
// On macOS, /usr/bin/java is only a stub unless JAVA_HOME points at a real runtime.
func JavaHome() string {
	if value := strings.TrimSpace(os.Getenv("JAVA_HOME")); validJavaHome(value) {
		return value
	}
	if home := javaHomeFromAsdf(); home != "" {
		return home
	}
	if home := javaHomeFromLibexec(); home != "" {
		return home
	}
	if home := javaHomeFromPath(); home != "" {
		return home
	}
	return ""
}

func validJavaHome(path string) bool {
	if path == "" {
		return false
	}
	javaName := "java"
	if platform.IsWindows() {
		javaName = "java.exe"
	}
	return fileExists(filepath.Join(path, "bin", javaName))
}

func javaHomeFromAsdf() string {
	dataDir := strings.TrimSpace(os.Getenv("ASDF_DATA_DIR"))
	if dataDir == "" {
		home := strings.TrimSpace(os.Getenv("HOME"))
		if home == "" {
			if userHome, err := os.UserHomeDir(); err == nil {
				home = userHome
			}
		}
		if home == "" {
			return ""
		}
		dataDir = filepath.Join(home, ".asdf")
	}
	if out, err := executil.RunCapture("", "asdf", "where", "java"); err == nil {
		if home := strings.TrimSpace(out); validJavaHome(home) {
			return home
		}
	}
	installs := filepath.Join(dataDir, "installs", "java")
	entries, err := os.ReadDir(installs)
	if err != nil {
		return ""
	}
	var candidates []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		candidate := filepath.Join(installs, entry.Name())
		if validJavaHome(candidate) {
			candidates = append(candidates, candidate)
		}
	}
	if len(candidates) == 0 {
		return ""
	}
	// Prefer newer lexicographic openjdk-* names when no version is selected.
	best := candidates[0]
	for _, candidate := range candidates[1:] {
		if candidate > best {
			best = candidate
		}
	}
	return best
}

func javaHomeFromLibexec() string {
	if !platform.IsMacOS() {
		return ""
	}
	out, err := executil.RunCapture("", "/usr/libexec/java_home", "-v", "17+")
	if err != nil {
		out, err = executil.RunCapture("", "/usr/libexec/java_home")
	}
	if err != nil {
		return ""
	}
	home := strings.TrimSpace(out)
	if validJavaHome(home) {
		return home
	}
	return ""
}

func javaHomeFromPath() string {
	javaName := "java"
	if platform.IsWindows() {
		javaName = "java.exe"
	}
	path, err := executil.LookPath(javaName)
	if err != nil {
		return ""
	}
	// Ignore macOS stub that only prints "Unable to locate a Java Runtime".
	if path == "/usr/bin/java" && !platform.IsWindows() {
		return ""
	}
	resolved := path
	if target, err := filepath.EvalSymlinks(path); err == nil && target != "" {
		resolved = target
	}
	home := filepath.Clean(filepath.Join(filepath.Dir(resolved), ".."))
	if validJavaHome(home) {
		return home
	}
	return ""
}

func PathPrefixes() []string {
	sdk := Home()
	if sdk == "" {
		return nil
	}
	return []string{
		filepath.Join(sdk, "emulator"),
		filepath.Join(sdk, "platform-tools"),
		filepath.Join(sdk, "cmdline-tools", "latest", "bin"),
		filepath.Join(sdk, "cmdline-tools", "current", "bin"),
	}
}

func ResolveAdb() (string, error) {
	ConfigureEnv()
	if path, err := executil.LookPath("adb"); err == nil {
		return path, nil
	}
	sdk := Home()
	if sdk == "" {
		return "", fmt.Errorf("android SDK not found")
	}
	name := "adb"
	if platform.IsWindows() {
		name = "adb.exe"
	}
	candidate := filepath.Join(sdk, "platform-tools", name)
	if fileExists(candidate) {
		return candidate, nil
	}
	return "", fmt.Errorf("adb not found in Android SDK")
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

func DefaultABI() string {
	switch runtime.GOARCH {
	case "arm64":
		return "arm64-v8a"
	default:
		return "x86_64"
	}
}
