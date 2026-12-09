//go:build !windows

package confirm

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

// asdfRelease is the last bash release whose install layout matches the CLI.
const asdfRelease = "v0.15.0"

// EnsureAsdf installs asdf when a project pins tool versions and asdf is missing.
func EnsureAsdf() error {
	bootstrap.ConfigureAsdfPath()
	if executil.CommandExists("asdf") {
		return nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	root := filepath.Join(home, ".asdf")
	bin := filepath.Join(root, "bin")
	asdfBin := filepath.Join(bin, "asdf")
	if _, err := os.Stat(asdfBin); err != nil {
		if info, statErr := os.Stat(root); statErr == nil && info.IsDir() {
			return fmt.Errorf("asdf directory exists but asdf is not installed")
		}
		if !executil.CommandExists("git") {
			return fmt.Errorf("git is required to install asdf")
		}
		output.Info("Installing asdf...")
		if err := executil.RunLogged(context.Background(), "git", []string{
			"clone", "--depth", "1", "--branch", asdfRelease,
			"https://github.com/asdf-vm/asdf.git", root,
		}, executil.Options{}); err != nil {
			return fmt.Errorf("install asdf: %w", err)
		}
	}
	bootstrap.ConfigureAsdfPath()
	if !executil.CommandExists("asdf") {
		return fmt.Errorf("asdf is not installed")
	}
	return nil
}
