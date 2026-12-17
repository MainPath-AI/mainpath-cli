package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/cliinstall"
	"github.com/MainPath-AI/mainpath-cli/internal/cliupdate"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newCLIUpdateCmd(version, build string) *cobra.Command {
	current := cliupdate.CurrentVersion{Version: version, Build: build}

	cmd := &cobra.Command{
		Use:   "cli-update",
		Short: "Check for and install MainPath CLI updates",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "check",
		Short: "Check whether a newer MainPath CLI release is available",
		RunE: func(_ *cobra.Command, _ []string) error {
			if cliinstall.UsesHomebrew() {
				output.Info("This installation is managed by Homebrew. Run: brew outdated mainpath")
				return nil
			}
			manifestURL := os.Getenv("AP_CLI_VERSION_URL")
			manifest, available, err := cliupdate.Check(current, manifestURL)
			if err != nil {
				return err
			}
			if available {
				output.Info("Update available: %s (current %s)", manifest.Label(), current.Label())
				return nil
			}
			output.OK("%s CLI is up to date (%s).", cmdname.Default(), current.Label())
			return nil
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "update-now",
		Short: "Download and install the latest MainPath CLI release",
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := cliupdate.UpdateNow(current, os.Getenv("AP_CLI_VERSION_URL")); err != nil {
				return err
			}
			exe, err := os.Executable()
			if err != nil {
				installAgentPluginBestEffort()
				return nil
			}
			installAgentPluginFromUpdatedBinary(exe)
			return nil
		},
	})

	return cmd
}
