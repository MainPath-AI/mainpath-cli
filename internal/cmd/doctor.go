package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/agentinstall"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/confirm"
)

func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:          "doctor",
		Short:        "Check this project's required tools on this computer",
		SilenceUsage: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			checkAgentPlugin()
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			return confirm.Inspect(cwd)
		},
	}
}

func checkAgentPlugin() {
	status, err := agentinstall.Status()
	if err != nil {
		fmt.Fprintf(os.Stderr, "  ❌ agent plugin (%v)\n", err)
		return
	}
	missing := false
	for _, target := range status.Targets {
		if target.Name == "cursor-plugin" && target.Action != "present" {
			missing = true
		}
	}
	if missing {
		if _, err := agentinstall.Install(); err != nil {
			fmt.Fprintf(os.Stderr, "  ❌ agent plugin (run: %s)\n", cmdname.Run("agent install"))
			return
		}
		fmt.Fprintf(os.Stderr, "  ✅ agent plugin %s (installed)\n", status.Version)
		return
	}
	fmt.Fprintf(os.Stderr, "  ✅ agent plugin %s\n", status.Version)
}
