//go:build windows

package bootstrap

import (
	"fmt"
	"path/filepath"
)

func ensureWindowsFlutter(repoRoot, version string) error {
	if err := ensureWindowsDeveloperMode(); err != nil {
		return err
	}
	flutterVersion := normalizeFvmFlutterVersion(version)
	if err := runWindowsToolIn(repoRoot, "fvm", "install", flutterVersion); err != nil {
		return err
	}
	// --force skips FVM's interactive version prompt. The project symlink is
	// still created, and that step needs Developer Mode (Windows error 1314).
	if err := runWindowsToolIn(repoRoot, "fvm", "use", flutterVersion, "--force"); err != nil {
		return fmt.Errorf("fvm use %s: %w", flutterVersion, err)
	}
	return nil
}

func resolveWindowsFlutter(repoRoot string) (string, error) {
	var cacheHomes []string
	if local := windowsLocalAppData(); local != "" {
		cacheHomes = append(cacheHomes, filepath.Join(local, "fvm"))
	}
	if home := windowsUserProfile(); home != "" {
		cacheHomes = append(cacheHomes, filepath.Join(home, "fvm"))
	}
	if found, ok := firstExistingPath(flutterExecutableCandidates(repoRoot, cacheHomes)); ok {
		return found, nil
	}
	return resolveWindowsExecutable("flutter")
}
