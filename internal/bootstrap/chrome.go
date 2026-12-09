package bootstrap

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func ChromeInstalled() bool {
	switch runtime.GOOS {
	case "darwin":
		if _, err := os.Stat("/Applications/Google Chrome.app"); err == nil {
			return true
		}
		out, err := exec.Command("mdfind", "kMDItemCFBundleIdentifier == 'com.google.Chrome'").Output()
		return err == nil && strings.TrimSpace(string(out)) != ""
	case "linux":
		for _, name := range []string{"google-chrome-stable", "google-chrome"} {
			if _, err := exec.LookPath(name); err == nil {
				return true
			}
		}
		return false
	case "windows":
		candidates := []string{
			filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("LOCALAPPDATA"), "Google", "Chrome", "Application", "chrome.exe"),
		}
		for _, candidate := range candidates {
			if candidate == "" {
				continue
			}
			if _, err := os.Stat(candidate); err == nil {
				return true
			}
		}
		if _, err := exec.LookPath("chrome"); err == nil {
			return true
		}
		return false
	default:
		return false
	}
}

func EnsureChrome() error {
	if ChromeInstalled() {
		return nil
	}
	output.Error("Google Chrome is not installed.")
	output.Info("Open MainPath app and install Google Chrome from the developer tools list.")
	return fmt.Errorf("google chrome is not installed")
}
