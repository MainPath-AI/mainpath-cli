package cmd

import (
	"context"
	"fmt"
	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/spf13/cobra"
)

func newPlatformProjectsRolloutCmd() *cobra.Command {
	var projectRef, repo, version, env string
	var confirm bool
	cmd := &cobra.Command{Use: "rollout", Short: "Roll out an explicit tested version and wait for deployment", RunE: func(cmd *cobra.Command, _ []string) error {
		if !confirm {
			return fmt.Errorf("rollout requires --confirm after the user requested publication")
		}
		client := requirePlatformClient()
		project := requireResolvedProject(client, projectRef)
		rollout, err := client.RolloutProject(project.ID, env, apapi.RolloutRequest{RepositoryName: repo, Version: version})
		if err != nil {
			return err
		}
		status, err := client.WaitForDeployment(context.Background(), project.ID, rollout)
		if err != nil {
			return err
		}
		return printJSON(map[string]any{"rollout": rollout, "pipeline": status})
	}}
	addPipelineRepoFlags(cmd, &projectRef, &repo)
	cmd.Flags().StringVar(&version, "version", "", "Explicit version already tested on Dev")
	cmd.Flags().StringVar(&env, "environment", "prod", "dev or prod")
	cmd.Flags().BoolVar(&confirm, "confirm", false, "Confirm the requested rollout")
	return cmd
}
