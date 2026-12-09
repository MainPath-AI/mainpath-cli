package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

func EnsureDockerRunning() error {
	if !executil.CommandExists("docker") {
		output.Error("Required tool 'docker' was not found.")
		os.Exit(1)
	}
	if dockerReady() {
		output.Info("Docker socket reachable")
		return nil
	}
	output.Info("Starting Docker...")
	startDockerDaemon()
	return waitForDocker(120 * time.Second)
}

func dockerReady() bool {
	_, err := executil.RunCapture("", "docker", "info")
	return err == nil
}

func startDockerDaemon() {
	switch {
	case platform.IsMacOS():
		_ = executil.RunInteractive(nil, "open", []string{"-a", "Docker"}, executil.Options{})
	case platform.IsLinux():
		if executil.CommandExists("colima") {
			_, _ = executil.RunCapture("", "colima", "start")
		}
		if executil.CommandExists("systemctl") {
			_, _ = executil.RunCapture("", "systemctl", "--user", "start", "docker-desktop")
		}
	case platform.IsWindows():
		startWindowsDockerDaemon()
	}
}

func startWindowsDockerDaemon() {
	if exe := resolveDockerDesktopExe(); exe != "" {
		_ = executil.RunInteractive(nil, "cmd", []string{"/c", "start", "", exe}, executil.Options{})
		return
	}
	_ = executil.RunInteractive(nil, "powershell.exe", []string{
		"-NoProfile", "-Command", "Start-Process 'Docker Desktop'",
	}, executil.Options{})
}

func resolveDockerDesktopExe() string {
	for _, candidate := range dockerDesktopExeCandidates() {
		if isExistingFile(candidate) {
			return candidate
		}
	}
	return ""
}

func dockerDesktopExeCandidates() []string {
	programFiles := os.Getenv("ProgramFiles")
	if programFiles == "" {
		programFiles = `C:\Program Files`
	}
	return []string{
		filepath.Join(programFiles, "Docker", "Docker", "Docker Desktop.exe"),
		`C:\Program Files\Docker\Docker\Docker Desktop.exe`,
	}
}

func isExistingFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}

func waitForDocker(timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	attempt := 0
	for time.Now().Before(deadline) {
		if dockerReady() {
			output.Info("Docker is ready")
			return nil
		}
		attempt++
		if attempt == 1 || attempt%10 == 0 {
			output.Info("Waiting for Docker socket...")
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("docker daemon did not become ready")
}

func DockerComposeDown(repoRoot string) error {
	compose := filepath.Join(repoRoot, "docker-compose.yml")
	if _, err := os.Stat(compose); os.IsNotExist(err) {
		if _, err2 := os.Stat(filepath.Join(repoRoot, "compose.yml")); os.IsNotExist(err2) {
			return nil
		}
	}
	return executil.RunInteractive(nil, "docker", []string{"compose", "down", "--remove-orphans"}, executil.Options{Dir: repoRoot})
}
