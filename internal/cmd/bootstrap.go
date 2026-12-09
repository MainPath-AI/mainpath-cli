package cmd

import (
	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func newBootstrapCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "bootstrap",
		Short: "Ensure tool versions from .tool-versions without starting the app",
		RunE: func(_ *cobra.Command, _ []string) error {
			rctx, err := repo.DetectFromCWD()
			if err != nil {
				output.Die(2, "%v", err)
			}
			if rctx.Config.Backend != nil && rctx.Config.Backend.NeedsDocker {
				if err := bootstrap.EnsureDockerRunning(); err != nil {
					return err
				}
			}
			return bootstrap.EnsureToolVersions(rctx.Root)
		},
	}
}
