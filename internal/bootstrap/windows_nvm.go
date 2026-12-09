//go:build windows

package bootstrap

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func readNvmSettings(nvmHome string) map[string]string {
	settings := map[string]string{}
	if nvmHome == "" {
		return settings
	}

	file, err := os.Open(filepath.Join(nvmHome, "settings.txt"))
	if err != nil {
		return settings
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		sep := strings.Index(line, ":")
		if sep <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(line[:sep]))
		value := strings.TrimSpace(line[sep+1:])
		if key != "" && value != "" {
			settings[key] = value
		}
	}
	return settings
}

func ensureWindowsNvmConfigured() {
	nvmHome := windowsNvmHome()
	if nvmHome == "" {
		return
	}
	_ = os.Setenv("NVM_HOME", nvmHome)

	settings := readNvmSettings(nvmHome)
	symlink := sanitizeNvmPath(settings["path"])
	if symlink == "" {
		symlink = sanitizeNvmPath(os.Getenv("NVM_SYMLINK"))
	}
	if symlink == "" {
		symlink = filepath.Join(windowsProgramFiles(), "nodejs")
	}
	_ = os.Setenv("NVM_SYMLINK", symlink)
}

func runWindowsNvm(args ...string) error {
	ensureWindowsNvmConfigured()
	exe, err := resolveWindowsExecutable("nvm")
	if err != nil {
		return err
	}
	cmd := exec.Command(exe, args...)
	cmd.Env = os.Environ()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func activateWindowsNodeVersion(version string) {
	nvmHome := windowsNvmHome()
	if nvmHome == "" {
		return
	}
	for _, folder := range nvmVersionDirectoryNames(version) {
		versionDir := filepath.Join(nvmHome, folder)
		if dirExists(versionDir) {
			prependWindowsPath(versionDir)
			return
		}
	}
}

func prependWindowsPath(dir string) {
	rememberWindowsPathFront(dir)
	refreshWindowsPath()
}

func ensureWindowsNodeTooling(version string) error {
	ensureWindowsNvmConfigured()

	if err := runWindowsNvm("install", version); err != nil {
		return err
	}
	if err := runWindowsNvm("use", version); err != nil {
		output.Warn("nvm use %s failed (%v); using version directory directly", version, err)
	}
	activateWindowsNodeVersion(version)
	refreshWindowsPath()

	if _, err := resolveWindowsExecutable("npm"); err != nil {
		return fmt.Errorf("npm not found after activating nodejs %s: %w", version, err)
	}
	return nil
}

func nvmInstalledVersionDirectories() []string {
	nvmHome := windowsNvmHome()
	if nvmHome == "" {
		return nil
	}
	entries, err := os.ReadDir(nvmHome)
	if err != nil {
		return nil
	}
	var dirs []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasPrefix(strings.ToLower(name), "v") && strings.Contains(name, ".") {
			dirs = append(dirs, filepath.Join(nvmHome, name))
		}
	}
	return dirs
}
