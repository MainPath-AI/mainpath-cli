package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/backendcheck"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newBackendCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "backend",
		Short: "Backend project helpers",
	}

	check := &cobra.Command{
		Use:   "check",
		Short: "Validate NestJS backend project layout (package.json, src/main.ts)",
		RunE: func(_ *cobra.Command, _ []string) error {
			root, err := backendcheck.ResolveRoot(mustGetwd())
			if err != nil {
				output.Die(2, "%v", err)
			}
			output.Info("Backend check in %s", root)
			issues := backendcheck.Check(root)
			if len(issues) == 0 {
				output.OK("Backend-Layout ist gültig.")
				return nil
			}
			output.Error("Backend-Check fehlgeschlagen:")
			backendcheck.ReportIssues(issues)
			os.Exit(1)
			return nil
		},
	}

	cmd.AddCommand(check)
	cmd.AddCommand(newWhitelabelGroupCmd("backend"))
	return cmd
}
