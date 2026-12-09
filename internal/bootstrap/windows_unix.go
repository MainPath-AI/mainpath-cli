//go:build !windows

package bootstrap

import "fmt"

func ensureToolVersionsWindows(_ string, versions []ToolVersion) error {
	return ensureToolVersionsUnix(versions)
}

func installWindowsToolVersion(_ string, tv ToolVersion) error {
	if tv.Plugin == "" {
		return fmt.Errorf("tool plugin is required")
	}
	return installUnixToolVersion(tv)
}

func EnsureWindowsDeveloperMode() error {
	return nil
}

func execWindowsTool(repoRoot, tool string, args ...string) error {
	return ExecTool(repoRoot, tool, args...)
}
