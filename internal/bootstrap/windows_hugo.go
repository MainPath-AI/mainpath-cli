//go:build windows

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

func ensureWindowsHugo(version string) error {
	tag, edition, err := parseHugoToolVersion(version)
	if err != nil {
		return fmt.Errorf("hugo version %q: %w", version, err)
	}
	dest := windowsHugoCachePath(tag, edition)
	if dest == "" {
		return fmt.Errorf("cannot resolve the hvm cache directory")
	}
	// hvm deletes version directories when schema.json is missing. The toolbox
	// stores hvm.exe in this same directory, so the schema file must be created
	// without removing siblings.
	if err := writeHvmCacheSchema(windowsHvmCacheDir()); err != nil {
		return err
	}
	label := strings.TrimPrefix(tag, "v") + "/" + edition
	if fileExists(dest) {
		output.Info("hugo %s is already installed", label)
		return nil
	}
	// hvm use lists every Hugo tag through the unauthenticated GitHub API
	// (60 requests per hour per IP) and only then stores hugo.exe in its cache.
	// The release asset URL does not use that API, and a failure used to be ignored.
	output.Info("Installing hugo %s...", label)
	if err := installHugoRelease(dest, tag, edition, "windows", runtime.GOARCH); err != nil {
		output.Warn("Direct Hugo download failed (%v).", err)
		if hvmErr := runWindowsHvmUse(tag, edition); hvmErr != nil {
			return fmt.Errorf("install hugo %s: %v; hvm use: %w", label, err, hvmErr)
		}
		if !fileExists(dest) {
			return fmt.Errorf("hvm use %s finished, but %s is missing", label, dest)
		}
	}
	output.Info("hugo %s is ready", label)
	return nil
}

func resolveWindowsHugo(repoRoot string) (string, error) {
	if version := toolVersion(repoRoot, "hugo"); version != "" {
		tag, edition, err := parseHugoToolVersion(version)
		if err == nil {
			if dest := windowsHugoCachePath(tag, edition); fileExists(dest) {
				return dest, nil
			}
		}
	}
	if dest := windowsHvmDefaultHugo(); fileExists(dest) {
		return dest, nil
	}
	return resolveWindowsExecutable("hugo")
}

func windowsHvmCacheDir() string {
	// hvm uses os.UserCacheDir()/hvm. On Windows that is %LOCALAPPDATA%\hvm,
	// which is also where the MainPath toolbox stores hvm.exe.
	if dir, err := os.UserCacheDir(); err == nil && strings.TrimSpace(dir) != "" {
		return filepath.Join(dir, "hvm")
	}
	if local := windowsLocalAppData(); local != "" {
		return filepath.Join(local, "hvm")
	}
	return ""
}

func windowsHugoCachePath(tag, edition string) string {
	cacheDir := windowsHvmCacheDir()
	if cacheDir == "" {
		return ""
	}
	return hugoCacheExecPath(cacheDir, tag, edition, "windows")
}

func windowsHvmDefaultHugo() string {
	cacheDir := windowsHvmCacheDir()
	if cacheDir == "" {
		return ""
	}
	return filepath.Join(cacheDir, "default", "hugo.exe")
}

func toolVersion(repoRoot, plugin string) string {
	versions, err := parseToolVersions(filepath.Join(repoRoot, ".tool-versions"))
	if err != nil {
		return ""
	}
	for _, tv := range versions {
		if tv.Plugin == plugin {
			return tv.Version
		}
	}
	return ""
}

func runWindowsHvmUse(tag, edition string) error {
	exe, err := resolveWindowsExecutable("hvm")
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "ap-hvm-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)

	cmd := exec.Command(exe, "use", tag+"/"+edition)
	cmd.Dir = dir
	cmd.Stdin = strings.NewReader("")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if extra := hvmGitHubTokenEnv(); len(extra) > 0 {
		cmd.Env = append(os.Environ(), extra...)
	}
	return cmd.Run()
}

func hvmGitHubTokenEnv() []string {
	if strings.TrimSpace(os.Getenv("HVM_GITHUB_TOKEN")) != "" || strings.TrimSpace(os.Getenv("HVM_GITHUBTOKEN")) != "" {
		return nil
	}
	for _, key := range []string{"GITHUB_TOKEN", "GH_TOKEN"} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			return []string{"HVM_GITHUB_TOKEN=" + value}
		}
	}
	return nil
}
