package git

import (
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/precommit"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

type AutoCommitOptions struct {
	WorkDir string
	Message string
}

type upstream struct {
	remote    string
	ref       string
	tracked   bool
	setOnPush bool
	display   string
}

func AutoCommit(opts AutoCommitOptions) error {
	startDir := opts.WorkDir
	if startDir == "" {
		var err error
		startDir, err = os.Getwd()
		if err != nil {
			return err
		}
	}

	root, err := repo.GitRoot(startDir)
	if err != nil {
		return err
	}

	branch, err := currentBranch(root)
	if err != nil {
		return err
	}
	if branch == "HEAD" {
		return fmt.Errorf("detached HEAD: checkout a branch before auto-commit")
	}
	output.Info("Branch: %s", branch)

	if clean, err := isWorkingTreeClean(root); err != nil {
		return err
	} else if clean {
		output.Info("No changes to commit.")
		return nil
	}

	output.Info("Staging all changes...")
	if err := runQuiet(root, "add", "-A"); err != nil {
		return fmt.Errorf("git add failed: %w", err)
	}

	staged, err := listStagedFiles(root)
	if err != nil {
		return err
	}
	if len(staged) == 0 {
		output.Info("No changes to commit.")
		return nil
	}

	rctx, err := repo.Detect(root)
	if err != nil {
		return err
	}
	code, err := precommit.Check(rctx)
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("pre-commit check failed")
	}

	message := strings.TrimSpace(opts.Message)
	if message == "" {
		message = defaultCommitMessage(staged)
	}

	if err := createCommit(root, message); err != nil {
		return err
	}

	sha, subject, err := latestCommitSummary(root)
	if err != nil {
		return err
	}
	output.OK("Commit created: %s %s", sha, subject)

	up, err := resolveUpstream(root, branch)
	if err != nil {
		return err
	}
	output.Info("Pushing to %s...", up.display)

	if err := push(root, up); err == nil {
		output.OK("Push successful")
		return nil
	}

	output.Warn("Push failed. Fetching and merging remote changes...")
	if err := syncWithRemote(root, up); err != nil {
		return err
	}

	output.Info("Retrying push...")
	if err := push(root, up); err != nil {
		return fmt.Errorf("push failed after merge: %w", err)
	}
	output.OK("Push successful after merge")
	return nil
}

func currentBranch(root string) (string, error) {
	branch, err := run(root, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", fmt.Errorf("could not determine current branch: %w", err)
	}
	return strings.TrimSpace(branch), nil
}

func isWorkingTreeClean(root string) (bool, error) {
	status, err := run(root, "status", "--porcelain")
	if err != nil {
		return false, fmt.Errorf("git status failed: %w", err)
	}
	return strings.TrimSpace(status) == "", nil
}

func listStagedFiles(root string) ([]string, error) {
	out, err := run(root, "diff", "--cached", "--name-only")
	if err != nil {
		return nil, fmt.Errorf("git diff --cached failed: %w", err)
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func defaultCommitMessage(files []string) string {
	ts := time.Now().UTC().Format("2006-01-02 15:04 UTC")
	if len(files) == 1 {
		return fmt.Sprintf("chore: update %s (%s)", files[0], ts)
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("chore: auto-commit (%s)\n\n", ts))
	for _, f := range files {
		b.WriteString("- ")
		b.WriteString(f)
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func createCommit(root, message string) error {
	parts := strings.SplitN(message, "\n\n", 2)
	args := []string{"commit"}
	if len(parts) == 2 && strings.TrimSpace(parts[1]) != "" {
		args = append(args, "-m", strings.TrimSpace(parts[0]), "-m", strings.TrimSpace(parts[1]))
	} else {
		args = append(args, "-m", strings.TrimSpace(parts[0]))
	}
	if err := runQuiet(root, args...); err != nil {
		return fmt.Errorf("git commit failed: %w", err)
	}
	return nil
}

func latestCommitSummary(root string) (sha, subject string, err error) {
	out, err := run(root, "log", "-1", "--pretty=format:%h\t%s")
	if err != nil {
		return "", "", err
	}
	parts := strings.SplitN(out, "\t", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("unexpected git log output: %q", out)
	}
	return parts[0], parts[1], nil
}

func resolveUpstream(root, branch string) (*upstream, error) {
	out, err := run(root, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}")
	if err == nil && strings.TrimSpace(out) != "" {
		remote, ref, ok := strings.Cut(strings.TrimSpace(out), "/")
		if ok && remote != "" && ref != "" {
			return &upstream{
				remote:  remote,
				ref:     ref,
				tracked: true,
				display: remote + "/" + ref,
			}, nil
		}
	}

	remotes, err := run(root, "remote")
	if err != nil {
		return nil, fmt.Errorf("could not list git remotes: %w", err)
	}
	hasOrigin := false
	for _, remote := range strings.Fields(remotes) {
		if remote == "origin" {
			hasOrigin = true
			break
		}
	}
	if !hasOrigin {
		return nil, fmt.Errorf("no upstream configured and remote %q not found", "origin")
	}
	return &upstream{
		remote:    "origin",
		ref:       branch,
		setOnPush: true,
		display:   "origin/" + branch,
	}, nil
}

func push(root string, up *upstream) error {
	switch {
	case up.setOnPush:
		return runQuiet(root, "push", "-u", up.remote, up.ref)
	case up.tracked:
		return runQuiet(root, "push")
	default:
		return runQuiet(root, "push", up.remote, up.ref)
	}
}

func syncWithRemote(root string, up *upstream) error {
	if err := runQuiet(root, "fetch", up.remote); err != nil {
		return fmt.Errorf("git fetch failed: %w", err)
	}

	pullArgs := []string{"pull", "--no-rebase"}
	if !up.tracked {
		pullArgs = append(pullArgs, up.remote, up.ref)
	}
	if err := runQuiet(root, pullArgs...); err != nil {
		conflicts, conflictErr := listConflictFiles(root)
		if conflictErr != nil {
			return fmt.Errorf("git pull failed: %w", err)
		}
		if len(conflicts) > 0 {
			return formatMergeConflictError(conflicts)
		}
		return fmt.Errorf("git pull failed: %w", err)
	}
	return nil
}

func listConflictFiles(root string) ([]string, error) {
	out, err := run(root, "diff", "--name-only", "--diff-filter=U")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, line)
		}
	}
	return files, nil
}

func formatMergeConflictError(files []string) error {
	var b strings.Builder
	b.WriteString("merge conflicts detected; resolve these files manually:\n")
	for _, f := range files {
		b.WriteString("  - ")
		b.WriteString(f)
		b.WriteString("\n")
	}
	b.WriteString("\nAfter resolving conflicts, run: git add <files> && git commit")
	return fmt.Errorf("%s", strings.TrimRight(b.String(), "\n"))
}
