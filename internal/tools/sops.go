package tools

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"

	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

const DefaultSopsVersion = "3.9.4"

func SopsBinaryName() string {
	if platform.IsWindows() {
		return "sops.exe"
	}
	return "sops"
}

func ManagedSopsPath() (string, error) {
	dir, err := ManagedDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, SopsBinaryName()), nil
}

// ResolveSopsPath returns an executable sops path from PATH or ap's managed tools dir.
func ResolveSopsPath() (string, error) {
	if path, err := executil.LookPath("sops"); err == nil {
		return path, nil
	}
	managed, err := ManagedSopsPath()
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(managed); err == nil && !info.IsDir() {
		return managed, nil
	}
	return "", fmt.Errorf("sops not found")
}

// EnsureSops installs sops when missing. prompt=true asks the user on a TTY before installing.
func EnsureSops(prompt bool) error {
	if _, err := ResolveSopsPath(); err == nil {
		return nil
	}

	plan := installPlanDescription()
	if !prompt {
		return fmt.Errorf("tool 'sops' is required but not installed (%s); run: %s", plan, cmdname.Run("tools ensure-sops"))
	}
	if !IsInteractiveTerminal(os.Stdin) {
		return fmt.Errorf(
			"tool 'sops' is required but not installed (%s); run in a terminal: mp tools ensure-sops",
			plan,
		)
	}

	output.Warn("Tool 'sops' is required for GitOps secrets but was not found.")
	output.Info("Install method: %s", plan)
	accepted, err := PromptYesNo(os.Stderr, os.Stdin, "Install sops now?")
	if err != nil {
		return fmt.Errorf("read confirmation: %w", err)
	}
	if !accepted {
		return fmt.Errorf("sops is required; installation declined")
	}

	return finishSopsInstall()
}

func finishSopsInstall() error {
	if err := InstallSops(); err != nil {
		return err
	}
	if _, err := ResolveSopsPath(); err != nil {
		return fmt.Errorf("sops still not available after install: %w", err)
	}
	output.OK("sops is ready.")
	return nil
}

// InstallSopsIfMissing installs sops without prompting (for --yes / IDE integrations).
func InstallSopsIfMissing() error {
	if _, err := ResolveSopsPath(); err == nil {
		return nil
	}
	output.Info("Installing missing tool: sops (%s)", installPlanDescription())
	return finishSopsInstall()
}

func installPlanDescription() string {
	switch {
	case platform.IsMacOS() && executil.CommandExists("brew"):
		return "Homebrew (brew install sops)"
	case platform.IsWindows():
		return fmt.Sprintf("download sops %s for Windows into %%LOCALAPPDATA%%\\ap\\tools", DefaultSopsVersion)
	default:
		return fmt.Sprintf("download sops %s binary into ~/.local/share/ap/tools", DefaultSopsVersion)
	}
}

func InstallSops() error {
	if platform.IsMacOS() && executil.CommandExists("brew") {
		output.Info("Running: brew install sops")
		if err := executil.RunInteractive(nil, "brew", []string{"install", "sops"}, executil.Options{}); err != nil {
			return fmt.Errorf("brew install sops: %w", err)
		}
		if _, err := ResolveSopsPath(); err == nil {
			return nil
		}
		output.Warn("brew install finished but sops is still missing; trying direct download...")
	}
	return installSopsBinary()
}

func installSopsBinary() error {
	dir, err := EnsureManagedDir()
	if err != nil {
		return err
	}
	dest := filepath.Join(dir, SopsBinaryName())
	url, err := sopsReleaseURL()
	if err != nil {
		return err
	}
	output.Info("Downloading %s", url)
	if err := downloadFile(url, dest); err != nil {
		return err
	}
	if !platform.IsWindows() {
		if err := os.Chmod(dest, 0o755); err != nil {
			return fmt.Errorf("chmod sops: %w", err)
		}
	}
	output.Info("Installed sops to %s", dest)
	if _, err := executil.LookPath("sops"); err != nil {
		output.Warn("Add %s to your PATH or restart the terminal so `sops` is found globally.", dir)
	}
	return nil
}

func sopsReleaseURL() (string, error) {
	arch := runtime.GOARCH
	switch runtime.GOOS {
	case "darwin":
		if arch != "arm64" {
			arch = "amd64"
		}
		return fmt.Sprintf(
			"https://github.com/getsops/sops/releases/download/v%s/sops-v%s.darwin.%s",
			DefaultSopsVersion,
			DefaultSopsVersion,
			arch,
		), nil
	case "linux":
		if arch != "arm64" {
			arch = "amd64"
		}
		return fmt.Sprintf(
			"https://github.com/getsops/sops/releases/download/v%s/sops-v%s.linux.%s",
			DefaultSopsVersion,
			DefaultSopsVersion,
			arch,
		), nil
	case "windows":
		return fmt.Sprintf(
			"https://github.com/getsops/sops/releases/download/v%s/sops-v%s.exe",
			DefaultSopsVersion,
			DefaultSopsVersion,
		), nil
	default:
		return "", fmt.Errorf("unsupported OS for automatic sops install: %s", runtime.GOOS)
	}
}

func downloadFile(url, dest string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}

	tmp := dest + ".download"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return closeErr
	}
	if err := os.Rename(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}
