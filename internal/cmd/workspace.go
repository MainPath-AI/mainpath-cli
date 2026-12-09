package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func newWorkspaceCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspace",
		Short: "Workspace manifest helpers",
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List repositories from workspace.json",
		RunE: func(_ *cobra.Command, _ []string) error {
			rctx, err := repo.DetectFromCWD()
			if err != nil {
				output.Die(2, "%v", err)
			}
			if rctx.Manifest == nil {
				output.Die(1, "workspace.json not found")
			}
			for _, cat := range rctx.Manifest.Categories {
				fmt.Printf("[%s] %s\n", cat.ID, cat.Label)
				for _, r := range cat.Repositories {
					fmt.Printf("  - %s (%s) → %s [%s]\n", r.DisplayName, r.ID, r.RelativePath, r.TechStack.ID)
				}
			}
			return nil
		},
	})
	cmd.AddCommand(&cobra.Command{
		Use:   "info",
		Short: "Show current repository in workspace context",
		RunE: func(_ *cobra.Command, _ []string) error {
			rctx, err := repo.DetectFromCWD()
			if err != nil {
				output.Die(2, "%v", err)
			}
			fmt.Printf("Repo root: %s\n", rctx.Root)
			fmt.Printf("Project: %s (%s)\n", rctx.Config.ProjectID, rctx.Config.DisplayName)
			fmt.Printf("Tech stack: %s\n", rctx.Config.TechStack)
			if rctx.Manifest != nil {
				if found := repo.FindRepoInManifest(rctx.Manifest, rctx.Root); found != nil {
					fmt.Printf("Workspace: %s / %s\n", rctx.Manifest.Project.Name, found.DisplayName)
				}
			}
			return nil
		},
	})
	return cmd
}
