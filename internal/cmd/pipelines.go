package cmd

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newPipelinesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pipelines",
		Short: "Inspect CI runs of a MainPath repository",
	}
	cmd.AddCommand(newPipelinesListCmd())
	cmd.AddCommand(newPipelinesGetCmd())
	cmd.AddCommand(newPipelinesWaitCmd())
	cmd.AddCommand(newPipelinesLogCmd())
	return cmd
}

func newPipelinesListCmd() *cobra.Command {
	var projectRef, repo, sha string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List pipelines for a repository",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			project := requireResolvedProject(client, projectRef)
			out, err := client.ListRepositoryPipelines(project.ID, repo, sha)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(out)
			}
			if out.Unavailable {
				output.Warn("GitLab pipelines are unavailable.")
			}
			for _, pipeline := range out.Pipelines {
				fmt.Printf("%d\t%s\t%s\t%s\n", pipeline.ID, pipeline.Status, pipeline.SHA, pipeline.Ref)
			}
			return nil
		},
	}
	addPipelineRepoFlags(cmd, &projectRef, &repo)
	cmd.Flags().StringVar(&sha, "sha", "", "Filter by commit SHA")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPipelinesGetCmd() *cobra.Command {
	var projectRef, repo string
	var pipelineID int
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get one pipeline and its jobs",
		RunE: func(_ *cobra.Command, _ []string) error {
			if pipelineID <= 0 {
				output.Die(1, "--id is required")
			}
			client := requirePlatformClient()
			project := requireResolvedProject(client, projectRef)
			out, err := client.GetRepositoryPipeline(project.ID, repo, pipelineID)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(out)
			}
			fmt.Printf("%d %s %s\n", out.Pipeline.ID, out.Pipeline.Status, out.Pipeline.SHA)
			for _, job := range out.Jobs {
				fmt.Printf("  %d\t%s\t%s\n", job.ID, job.Status, job.Name)
			}
			return nil
		},
	}
	addPipelineRepoFlags(cmd, &projectRef, &repo)
	cmd.Flags().IntVar(&pipelineID, "id", 0, "Pipeline id")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPipelinesWaitCmd() *cobra.Command {
	var projectRef, repo, sha string
	var timeout time.Duration
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "wait",
		Short: "Wait until the pipeline for a commit leaves pending/running",
		RunE: func(_ *cobra.Command, _ []string) error {
			if strings.TrimSpace(sha) == "" {
				output.Die(1, "--sha is required")
			}
			client := requirePlatformClient()
			project := requireResolvedProject(client, projectRef)
			out, err := client.WaitForRepositoryPipeline(context.Background(), project.ID, repo, sha, timeout)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(out)
			}
			fmt.Printf("%d\t%s\t%s\n", out.Pipeline.ID, out.Pipeline.Status, out.Pipeline.SHA)
			if out.Pipeline.Status != "success" {
				output.Die(1, "pipeline ended with status %s", out.Pipeline.Status)
			}
			return nil
		},
	}
	addPipelineRepoFlags(cmd, &projectRef, &repo)
	cmd.Flags().StringVar(&sha, "sha", "", "Commit SHA")
	cmd.Flags().DurationVar(&timeout, "timeout", 20*time.Minute, "How long to wait")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPipelinesLogCmd() *cobra.Command {
	var projectRef, repo string
	var jobID int
	cmd := &cobra.Command{
		Use:   "log",
		Short: "Print a (redacted, truncated) job log",
		RunE: func(_ *cobra.Command, _ []string) error {
			if jobID <= 0 {
				output.Die(1, "--job is required")
			}
			client := requirePlatformClient()
			project := requireResolvedProject(client, projectRef)
			out, err := client.GetRepositoryJobLog(project.ID, repo, jobID)
			if err != nil {
				output.Die(1, "%v", err)
			}
			fmt.Print(out.Trace)
			if !strings.HasSuffix(out.Trace, "\n") {
				fmt.Println()
			}
			return nil
		},
	}
	addPipelineRepoFlags(cmd, &projectRef, &repo)
	cmd.Flags().IntVar(&jobID, "job", 0, "Job id")
	return cmd
}

func addPipelineRepoFlags(cmd *cobra.Command, projectRef, repo *string) {
	cmd.Flags().StringVar(projectRef, "project", "", "Project id or slug")
	cmd.Flags().StringVar(repo, "repo", "", "Repository name")
	_ = cmd.MarkFlagRequired("project")
	_ = cmd.MarkFlagRequired("repo")
}

func requireResolvedProject(client *apapi.Client, ref string) *apapi.Project {
	project, err := client.ResolveProject(ref)
	if err != nil {
		output.Die(1, "%v", err)
	}
	return project
}
