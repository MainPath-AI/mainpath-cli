package cmd

import (
	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/tools"
)

func newToolsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tools",
		Short: "Install optional developer tools used by ap",
	}
	cmd.AddCommand(newToolsEnsureSopsCmd())
	return cmd
}

func newToolsEnsureSopsCmd() *cobra.Command {
	var yes bool
	var check bool
	cmd := &cobra.Command{
		Use:   "ensure-sops",
		Short: "Ensure the sops binary is available for GitOps secrets",
		RunE: func(_ *cobra.Command, _ []string) error {
			if check {
				if _, err := tools.ResolveSopsPath(); err != nil {
					output.Die(1, "sops is not installed")
				}
				output.OK("sops is available")
				return nil
			}
			var err error
			if yes {
				err = tools.InstallSopsIfMissing()
			} else {
				err = tools.EnsureSops(true)
			}
			if err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Install without confirmation prompt")
	cmd.Flags().BoolVar(&check, "check", false, "Only check availability (exit 1 if missing)")
	return cmd
}
