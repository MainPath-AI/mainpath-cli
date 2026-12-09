package projectclone

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/agentinstall"
	"github.com/MainPath-AI/mainpath-cli/internal/git"
)

func SetupProject(projectPath string, repositories []RepositoryResult, progress func(string)) ([]string, error) {
	var warnings []string

	progress("Richte Git Pre-Commit Hooks ein...")
	for _, repo := range repositories {
		if repo.Action == ActionSkipped {
			continue
		}
		repoRoot := filepath.Join(projectPath, filepath.FromSlash(repo.Path))
		if !git.GitDirExists(repoRoot) {
			continue
		}
		if err := git.ConfigureRepoHooksPath(repoRoot); err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: hooks: %v", repo.Path, err))
		}
	}

	progress("Richte lokale Konfigurations-Links ein...")
	if err := linkLocalConfigurationEntries(projectPath, progress); err != nil {
		return warnings, err
	}

	progress("Richte KI-Agent-Skills ein...")
	if _, err := agentinstall.Install(); err != nil {
		warnings = append(warnings, fmt.Sprintf("agent plugin: %v", err))
	}

	return warnings, nil
}

func linkLocalConfigurationEntries(projectPath string, progress func(string)) error {
	localConfigurationPath := filepath.Join(projectPath, localConfigurationDir)
	info, err := os.Stat(localConfigurationPath)
	if err != nil {
		if os.IsNotExist(err) {
			progress(localConfigurationDir + " nicht gefunden – Links werden übersprungen.")
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", localConfigurationPath)
	}

	removeObsoleteProjectConfigurationLinks(projectPath, progress)

	entries, err := os.ReadDir(localConfigurationPath)
	if err != nil {
		return err
	}

	sort.Slice(entries, func(i, j int) bool {
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	found := 0
	for _, entry := range entries {
		name := entry.Name()
		if name == "" {
			continue
		}
		if _, skip := localConfigurationSkipEntries[name]; skip {
			continue
		}
		found++

		targetIsDirectory := entry.IsDir()
		linked, err := createProjectConfigurationLink(projectPath, name, targetIsDirectory)
		if err != nil {
			return err
		}
		if !linked {
			return fmt.Errorf("%s existiert bereits und ist kein Link", filepath.Join(projectPath, name))
		}
		progress(fmt.Sprintf("OK %s -> %s%c%s", name, localConfigurationDir, os.PathSeparator, name))
	}

	if found == 0 {
		progress("Keine Einträge in " + localConfigurationDir + " gefunden.")
	}
	return nil
}

func removeObsoleteProjectConfigurationLinks(projectPath string, progress func(string)) {
	for _, name := range obsoleteProjectConfigurationLinks {
		linkPath := filepath.Join(projectPath, name)
		info, err := os.Lstat(linkPath)
		if err != nil {
			continue
		}
		if info.Mode()&fs.ModeSymlink == 0 {
			continue
		}
		if err := os.Remove(linkPath); err != nil {
			progress(fmt.Sprintf("Veralteter Link %s konnte nicht entfernt werden: %v", name, err))
			continue
		}
		progress("Entfernt: veralteter Link " + name)
	}
}

func createProjectConfigurationLink(projectPath, entryName string, targetIsDirectory bool) (bool, error) {
	linkPath := filepath.Join(projectPath, entryName)
	relativeTarget := filepath.Join(localConfigurationDir, entryName)
	absoluteTarget := filepath.Join(projectPath, relativeTarget)

	removed, err := removeExistingConfigurationLink(linkPath)
	if err != nil {
		return false, err
	}
	if !removed {
		return false, nil
	}

	if runtime.GOOS == "windows" {
		return createWindowsConfigurationLink(linkPath, absoluteTarget, targetIsDirectory)
	}

	if err := os.Symlink(relativeTarget, linkPath); err != nil {
		return false, err
	}
	return true, nil
}

func removeExistingConfigurationLink(linkPath string) (bool, error) {
	info, err := os.Lstat(linkPath)
	if err != nil {
		if os.IsNotExist(err) {
			return true, nil
		}
		return false, err
	}

	if info.Mode()&fs.ModeSymlink != 0 {
		if err := os.Remove(linkPath); err != nil {
			return false, err
		}
		return true, nil
	}

	if runtime.GOOS == "windows" {
		if info.IsDir() {
			cmd := exec.Command("cmd", "/c", "rmdir", linkPath)
			if err := cmd.Run(); err != nil {
				return false, nil
			}
			return true, nil
		}
		if err := os.Remove(linkPath); err != nil {
			return false, err
		}
		return true, nil
	}

	return false, nil
}

func createWindowsConfigurationLink(linkPath, absoluteTarget string, targetIsDirectory bool) (bool, error) {
	if targetIsDirectory {
		if exitCode := runWindowsMklink(linkPath, absoluteTarget, "/J"); exitCode == 0 {
			return true, nil
		}
		if exitCode := runWindowsMklink(linkPath, absoluteTarget, "/D"); exitCode == 0 {
			return true, nil
		}
		return false, fmt.Errorf("directory link could not be created for %s", linkPath)
	}

	if exitCode := runWindowsMklink(linkPath, absoluteTarget, "/H"); exitCode == 0 {
		return true, nil
	}
	if exitCode := runWindowsMklink(linkPath, absoluteTarget, ""); exitCode == 0 {
		return true, nil
	}
	return false, fmt.Errorf("file link could not be created for %s", linkPath)
}

func runWindowsMklink(linkPath, absoluteTarget, linkType string) int {
	args := []string{"/c", "mklink"}
	if linkType != "" {
		args = append(args, linkType)
	}
	args = append(args, linkPath, absoluteTarget)
	cmd := exec.Command("cmd", args...)
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		return 1
	}
	return 0
}
