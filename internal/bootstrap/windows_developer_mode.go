//go:build windows

package bootstrap

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

const windowsDeveloperModeValue = "AllowDevelopmentWithoutDevLicense"

func EnsureWindowsDeveloperMode() error {
	return ensureWindowsDeveloperMode()
}

func ensureWindowsDeveloperMode() error {
	if windowsDeveloperModeEnabled() {
		return nil
	}
	output.Info("Windows Developer Mode is off. FVM needs it to link the Flutter SDK.")
	if windowsEnableDeveloperModeDirect() && windowsDeveloperModeEnabled() {
		output.Info("Windows Developer Mode is now enabled.")
		return nil
	}
	output.Info("Requesting administrator permission to enable Windows Developer Mode...")
	_ = windowsEnableDeveloperModeElevated()
	if windowsDeveloperModeEnabled() {
		output.Info("Windows Developer Mode is now enabled.")
		return nil
	}
	return fmt.Errorf("Windows Developer Mode is still off. Enable it under Settings > System > For developers, then run this command again")
}

func windowsDeveloperModeEnabled() bool {
	cmd := exec.Command("reg.exe", "query", `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock`, "/v", windowsDeveloperModeValue)
	out, err := cmd.CombinedOutput()
	if err != nil && len(out) == 0 {
		return false
	}
	return registryDwordIsOne(string(out), windowsDeveloperModeValue)
}

func windowsEnableDeveloperModeDirect() bool {
	cmd := exec.Command(
		"reg.exe", "add", `HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock`,
		"/t", "REG_DWORD", "/f", "/v", windowsDeveloperModeValue, "/d", "1",
	)
	// A non-elevated reg add prints "Access is denied". The elevated retry
	// below is the path that actually changes the key.
	return cmd.Run() == nil
}

func windowsEnableDeveloperModeElevated() error {
	script := `$p = Start-Process -FilePath reg.exe -Verb RunAs -Wait -PassThru -ArgumentList @('add','HKLM\SOFTWARE\Microsoft\Windows\CurrentVersion\AppModelUnlock','/t','REG_DWORD','/f','/v','AllowDevelopmentWithoutDevLicense','/d','1'); if ($null -eq $p) { exit 1 }; exit $p.ExitCode`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", script)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
