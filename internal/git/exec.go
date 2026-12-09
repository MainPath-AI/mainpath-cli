package git

import (
	"fmt"
	"os/exec"
	"strings"
)

func run(dir string, args ...string) (stdout string, err error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	stdout = strings.TrimSpace(string(out))
	if err != nil {
		if stdout != "" {
			return stdout, fmt.Errorf("%w: %s", err, stdout)
		}
		return "", err
	}
	return stdout, nil
}

func runQuiet(dir string, args ...string) error {
	_, err := run(dir, args...)
	return err
}

func HasLocalChanges(repoRoot string) (bool, error) {
	out, err := run(repoRoot, "status", "--porcelain", "--untracked-files=no")
	if err != nil {
		return false, err
	}
	return strings.TrimSpace(out) != "", nil
}

func SetRemoteURL(repoRoot, remoteURL string) error {
	return runQuiet(repoRoot, "remote", "set-url", "origin", remoteURL)
}

func FetchOrigin(repoRoot string) error {
	return runQuiet(repoRoot, "fetch", "origin")
}

func CheckoutBranch(repoRoot, branch string) error {
	return runQuiet(repoRoot, "checkout", branch)
}

func PullFFOnly(repoRoot, branch string) error {
	return runQuiet(repoRoot, "pull", "--ff-only", "origin", branch)
}

func CloneBranch(repoRoot, branch, remoteURL, targetPath string) error {
	return runQuiet(repoRoot, "clone", "-b", branch, remoteURL, targetPath)
}

func GitDirExists(path string) bool {
	_, err := run(path, "rev-parse", "--git-dir")
	return err == nil
}
