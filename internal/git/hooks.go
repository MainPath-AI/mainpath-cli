package git

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/MainPath-AI/mainpath-cli/internal/configdir"
)

const preCommitHookContent = `#!/bin/sh
set -e
if command -v mainpath >/dev/null 2>&1; then
  exec mainpath git pre-commit check
fi
if command -v mp >/dev/null 2>&1; then
  exec mp git pre-commit check
fi
if command -v ap >/dev/null 2>&1; then
  exec ap git pre-commit check
fi
echo "MainPath CLI is not installed." >&2
exit 1
`

func PlatformGitHooksDir() (string, error) {
	root, err := configdir.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "git-hooks"), nil
}

func InstallPreCommitHook() error {
	dir, err := PlatformGitHooksDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create hooks directory: %w", err)
	}

	hookPath := filepath.Join(dir, "pre-commit")
	if err := os.WriteFile(hookPath, []byte(preCommitHookContent), 0o755); err != nil {
		return fmt.Errorf("write pre-commit hook: %w", err)
	}
	return nil
}

func ConfigureRepoHooksPath(repoRoot string) error {
	dir, err := PlatformGitHooksDir()
	if err != nil {
		return err
	}
	if err := InstallPreCommitHook(); err != nil {
		return err
	}
	if err := runQuiet(repoRoot, "config", "core.hooksPath", dir); err != nil {
		return fmt.Errorf("set core.hooksPath: %w", err)
	}
	return nil
}
