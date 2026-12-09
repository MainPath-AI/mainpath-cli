//go:build windows

package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

const windowsPhpDefaultExtensions = "curl,fileinfo,mbstring,openssl,pdo_mysql,zip,intl"

func windowsPvmRoot() string {
	if v := strings.TrimSpace(os.Getenv("PVM_INSTALL")); v != "" {
		return v
	}
	home := windowsUserProfile()
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".pvm")
}

func windowsPvmBin() string {
	root := windowsPvmRoot()
	if root == "" {
		return ""
	}
	return filepath.Join(root, "bin")
}

func activateWindowsPvmBin() {
	if bin := windowsPvmBin(); bin != "" && dirExists(bin) {
		prependWindowsPath(bin)
	}
}

func ensureWindowsPhpTooling(version string) error {
	refreshWindowsPath()
	if _, err := resolveWindowsExecutable("pvm"); err != nil {
		return fmt.Errorf("pvm not found. Open MainPath app and install PVM: %w", err)
	}
	if err := runWindowsTool("pvm", "install", version); err != nil {
		return err
	}
	if err := runWindowsTool("pvm", "use", version); err != nil {
		return fmt.Errorf("pvm use %s: %w", version, err)
	}
	activateWindowsPvmBin()
	if err := runWindowsTool("pvm", "extensions", "enable", windowsPhpDefaultExtensions); err != nil {
		output.Warn("Could not enable Laravel PHP extensions via pvm (%v)", err)
	}
	refreshWindowsPath()
	if _, err := resolveWindowsExecutable("php"); err != nil {
		return fmt.Errorf("php not found after activating %s: %w", version, err)
	}
	return nil
}
