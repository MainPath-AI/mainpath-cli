package bootstrap

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

// EnsureFlutterGitSafe lets the current user run Flutter when the SDK checkout
// belongs to another account. Git otherwise stops with "dubious ownership".
func EnsureFlutterGitSafe() {
	for _, dir := range flutterSDKCandidates() {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
			continue
		}
		EnsureGitSafeDirectory(dir)
	}
}

func EnsureGitSafeDirectory(dir string) {
	dir = filepath.Clean(strings.TrimSpace(dir))
	if dir == "" || dir == "." {
		return
	}
	if _, err := os.Stat(filepath.Join(dir, ".git")); err != nil {
		return
	}
	if configuredSafeDirectories()[dir] {
		return
	}
	output.Info("Marking %s as a safe Git directory", dir)
	if _, err := executil.RunCapture("", "git", "config", "--global", "--add", "safe.directory", dir); err != nil {
		output.Warn("Could not mark %s as a safe Git directory.", dir)
	}
}

func flutterSDKCandidates() []string {
	bin, _ := exec.LookPath("flutter")
	data := os.Getenv("ASDF_DATA_DIR")
	if data == "" {
		if home, err := os.UserHomeDir(); err == nil {
			data = filepath.Join(home, ".asdf")
		}
	}
	return flutterSDKCandidatesFrom(bin, data)
}

func flutterSDKCandidatesFrom(flutterBin, asdfData string) []string {
	var out []string
	seen := map[string]struct{}{}
	add := func(dir string) {
		dir = filepath.Clean(strings.TrimSpace(dir))
		if resolved, err := filepath.EvalSymlinks(dir); err == nil {
			dir = resolved
		}
		if dir == "" || dir == "." || dir == filepath.Clean(asdfData) {
			return
		}
		if _, ok := seen[dir]; ok {
			return
		}
		seen[dir] = struct{}{}
		out = append(out, dir)
	}
	if flutterBin != "" {
		resolved := flutterBin
		if target, err := filepath.EvalSymlinks(flutterBin); err == nil {
			resolved = target
		}
		add(filepath.Dir(filepath.Dir(resolved)))
	}
	if asdfData != "" {
		matches, _ := filepath.Glob(filepath.Join(asdfData, "installs", "flutter", "*"))
		for _, match := range matches {
			add(match)
		}
	}
	return out
}

func configuredSafeDirectories() map[string]bool {
	out, err := executil.RunCapture("", "git", "config", "--global", "--get-all", "safe.directory")
	found := map[string]bool{}
	if err != nil && strings.TrimSpace(out) == "" {
		return found
	}
	for _, line := range strings.Split(out, "\n") {
		line = filepath.Clean(strings.TrimSpace(line))
		if line != "" && line != "." {
			found[line] = true
		}
	}
	return found
}
