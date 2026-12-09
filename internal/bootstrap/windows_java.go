//go:build windows

package bootstrap

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func ensureWindowsJava(version string) error {
	major, err := parseJavaToolVersion(version)
	if err != nil {
		return fmt.Errorf("java version %q: %w", version, err)
	}
	if home := windowsResolveJdk(major); home != "" {
		activateWindowsJdk(home)
		output.Info("java %s is already installed", major)
		return nil
	}
	packageID, err := microsoftOpenJdkPackageID(major)
	if err != nil {
		return err
	}
	output.Info("Installing OpenJDK %s...", major)
	if err := windowsWingetInstall(packageID); err != nil {
		return fmt.Errorf("winget install %s: %w", packageID, err)
	}
	home := windowsResolveJdk(major)
	if home == "" {
		return fmt.Errorf("OpenJDK %s was installed, but its home directory was not found", major)
	}
	activateWindowsJdk(home)
	output.Info("java %s is ready", major)
	return nil
}

func activateWindowsJdk(home string) {
	_ = os.Setenv("JAVA_HOME", home)
	rememberWindowsPathFront(filepath.Join(home, "bin"))
	refreshWindowsPath()
	if err := setWindowsUserEnv("JAVA_HOME", home); err != nil {
		output.Warn("Could not store JAVA_HOME for new terminals (%v).", err)
	}
}

func windowsResolveJdk(major string) string {
	if home := strings.TrimSpace(os.Getenv("JAVA_HOME")); windowsJavaHomeMatches(home, major) {
		return home
	}
	homes := windowsJdkHomes(major)
	if len(homes) == 0 {
		return ""
	}
	return homes[len(homes)-1]
}

func windowsJavaHomeMatches(home, major string) bool {
	if home == "" || !fileExists(filepath.Join(home, "bin", "java.exe")) {
		return false
	}
	if jdkDirectoryMatchesMajor(filepath.Base(home), major) {
		return true
	}
	data, err := os.ReadFile(filepath.Join(home, "release"))
	if err != nil {
		return false
	}
	return javaReleaseMajor(string(data)) == major
}

func windowsJdkHomes(major string) []string {
	roots := []string{
		filepath.Join(windowsProgramFiles(), "Microsoft"),
		filepath.Join(windowsProgramFiles(), "Eclipse Adoptium"),
		filepath.Join(windowsProgramFiles(), "Java"),
		filepath.Join(windowsProgramFiles(), "Zulu"),
		filepath.Join(windowsLocalAppData(), "Programs", "Eclipse Adoptium"),
	}
	var homes []string
	for _, root := range roots {
		entries, err := os.ReadDir(root)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() || !jdkDirectoryMatchesMajor(entry.Name(), major) {
				continue
			}
			home := filepath.Join(root, entry.Name())
			if fileExists(filepath.Join(home, "bin", "java.exe")) {
				homes = append(homes, home)
			}
		}
	}
	sort.Strings(homes)
	return homes
}

func windowsWingetInstall(packageID string) error {
	exe, err := exec.LookPath("winget")
	if err != nil {
		return fmt.Errorf("winget was not found")
	}
	cmd := exec.Command(
		exe, "install", "--id", packageID, "-e",
		"--accept-source-agreements", "--accept-package-agreements",
	)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	err = cmd.Run()
	if err == nil {
		return nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && wingetAlreadyInstalled(exitErr.ExitCode()) {
		return nil
	}
	return err
}

func setWindowsUserEnv(name, value string) error {
	script := fmt.Sprintf(
		`[Environment]::SetEnvironmentVariable('%s','%s','User')`,
		strings.ReplaceAll(name, "'", "''"),
		strings.ReplaceAll(value, "'", "''"),
	)
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", script)
	return cmd.Run()
}
