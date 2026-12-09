package cmd

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/homepagecontent"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func newHomepageCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "homepage",
		Short: "Homepage content helpers",
	}

	validate := &cobra.Command{
		Use:   "validate",
		Short: "Validate homepage content configuration files",
		RunE: func(_ *cobra.Command, _ []string) error {
			root, err := repo.GitRoot(mustGetwd())
			if err != nil {
				output.Die(2, "%v", err)
			}
			if !homepagecontent.HasConfig(root) {
				output.Die(1, "keine Homepage-Content-Konfiguration unter %s gefunden", homepagecontent.ConfigPath)
			}
			issues := homepagecontent.Validate(root)
			if len(issues) == 0 {
				output.OK("Homepage-Content-Konfiguration ist gültig.")
				return nil
			}
			output.Error("Homepage-Content-Validierung fehlgeschlagen:")
			homepagecontent.ReportIssues(issues)
			os.Exit(1)
			return nil
		},
	}

	cmd.AddCommand(validate)
	cmd.AddCommand(newWhitelabelGroupCmd("homepage"))
	return cmd
}

func mustGetwd() string {
	cwd, err := os.Getwd()
	if err != nil {
		output.Die(2, "%v", err)
	}
	return cwd
}
