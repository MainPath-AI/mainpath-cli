package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/git"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/precommit"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func newGitCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "git",
		Short: "Git helpers for MainPath repositories",
	}

	var commitMessage string
	autoCommit := &cobra.Command{
		Use:   "auto-commit",
		Short: "Stage all changes, commit, and push the current branch",
		Long: `Stage all changed files in the repository, create a commit, and push to the upstream branch.

If the remote branch has newer commits, ap attempts a merge (git pull --no-rebase) before retrying the push.
When merge conflicts occur, the conflicting files are listed and the command exits without pushing.`,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := git.AutoCommit(git.AutoCommitOptions{Message: commitMessage}); err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
	autoCommit.Flags().StringVarP(&commitMessage, "message", "m", "", "Commit message (default: generated from staged files)")

	preCommit := &cobra.Command{
		Use:   "pre-commit",
		Short: "Checks for edits to platform-managed files",
	}
	check := &cobra.Command{
		Use:   "check",
		Short: "Verify staged files do not modify protected paths and npm lockfiles exist",
		RunE: func(_ *cobra.Command, _ []string) error {
			rctx, err := repo.DetectFromCWD()
			if err != nil {
				output.Die(2, "%v", err)
			}
			code, err := precommit.Check(rctx)
			if err != nil {
				return err
			}
			if code != 0 {
				os.Exit(code)
			}
			return nil
		},
	}
	preCommit.AddCommand(check)

	hooks := &cobra.Command{
		Use:   "hooks",
		Short: "Manage git hooks for MainPath repositories",
	}
	installHooks := &cobra.Command{
		Use:   "install",
		Short: "Install the pre-commit hook that runs " + cmdname.Run("git pre-commit check"),
		RunE: func(_ *cobra.Command, _ []string) error {
			rctx, err := repo.DetectFromCWD()
			if err != nil {
				output.Die(2, "%v", err)
			}
			if err := git.InstallPreCommitHook(); err != nil {
				return err
			}
			if err := git.ConfigureRepoHooksPath(rctx.Root); err != nil {
				return err
			}
			output.OK("Pre-commit hook installed for %s", rctx.Root)
			return nil
		},
	}
	hooks.AddCommand(installHooks)

	cmd.AddCommand(autoCommit)
	cmd.AddCommand(preCommit)
	cmd.AddCommand(hooks)
	return cmd
}
