package bootstrap

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// ApplyExpoEnvFiles loads env/*.env files and exports EXPO_PUBLIC_* variables.
func ApplyExpoEnvFiles(repoRoot string, envFiles []string) error {
	for _, rel := range envFiles {
		path := rel
		if !filepath.IsAbs(path) {
			path = filepath.Join(repoRoot, rel)
		}
		if err := applyExpoEnvFile(path); err != nil {
			return err
		}
	}
	return nil
}

func applyExpoEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("open %s: %w", path, err)
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if key == "" {
			continue
		}
		envKey := key
		if !strings.HasPrefix(key, "EXPO_PUBLIC_") {
			envKey = "EXPO_PUBLIC_" + key
		}
		if err := os.Setenv(envKey, value); err != nil {
			return fmt.Errorf("set %s: %w", envKey, err)
		}
	}
	return scanner.Err()
}
