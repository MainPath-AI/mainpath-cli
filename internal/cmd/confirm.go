package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/confirm"
)

func newConfirmCmd() *cobra.Command {
	var project, setupAttempt string
	cmd := &cobra.Command{
		Use:   "confirm",
		Short: "Install the tools this project needs and report them",
		Long: `Installs only the tools pinned by this project and sends the progress
to MainPath. Run it inside the cloned project after mp init --full.`,
		RunE: func(_ *cobra.Command, _ []string) error {
			ensureCurrentCLI()
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			return confirm.Run(confirm.Options{
				StartDir: cwd,
				Project:  strings.TrimSpace(project),
				Resolve:  resolveSetupProject,
				Report: func(projectID string, report confirm.Report) error {
					return reportSetupTools(projectID, strings.TrimSpace(setupAttempt), report)
				},
			})
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "Project id or slug when the workspace does not name it")
	cmd.Flags().StringVar(&setupAttempt, "setup-attempt", "", "Get Started setup attempt to confirm")
	return cmd
}

func resolveSetupProject(ref string) (string, error) {
	client, err := signedInClient()
	if err != nil {
		return "", err
	}
	project, err := client.ResolveProject(ref)
	if err != nil {
		return "", err
	}
	return project.ID, nil
}

func reportSetupTools(projectID, setupAttempt string, report confirm.Report) error {
	client, err := signedInClient()
	if err != nil {
		return err
	}
	body := apapi.SetupToolsReport{AttemptID: setupAttempt, Ready: report.Ready, Tools: make([]apapi.SetupToolStatus, len(report.Tools))}
	for i, tool := range report.Tools {
		body.Tools[i] = apapi.SetupToolStatus{ID: tool.ID, Name: tool.Name, Status: tool.Status}
	}
	return client.ReportSetupTools(projectID, body)
}

func signedInClient() (*apapi.Client, error) {
	creds, err := auth.ResolveCommandCredentials()
	if err != nil {
		return nil, err
	}
	if creds == nil || strings.TrimSpace(auth.AuthToken(creds)) == "" {
		return nil, fmt.Errorf("not signed in")
	}
	return apapi.NewClient(creds), nil
}
