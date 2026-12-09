package mcp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

type pipelinesListInput struct {
	ProjectID      string `json:"projectId" jsonschema:"project id, slug, or org/slug"`
	RepositoryName string `json:"repositoryName"`
	SHA            string `json:"sha,omitempty" jsonschema:"optional commit SHA filter"`
}

type pipelinesGetInput struct {
	ProjectID      string `json:"projectId"`
	RepositoryName string `json:"repositoryName"`
	PipelineID     int    `json:"pipelineId"`
}

type pipelinesWaitInput struct {
	ProjectID      string `json:"projectId"`
	RepositoryName string `json:"repositoryName"`
	SHA            string `json:"sha" jsonschema:"commit SHA that was pushed"`
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty" jsonschema:"default 1200 (20 minutes)"`
}

type pipelinesJobLogInput struct {
	ProjectID      string `json:"projectId"`
	RepositoryName string `json:"repositoryName"`
	JobID          int    `json:"jobId"`
}

type agentReportInput struct {
	Subject        string `json:"subject"`
	Message        string `json:"message"`
	ProjectID      string `json:"projectId,omitempty"`
	RepositoryName string `json:"repositoryName,omitempty"`
	CommitSHA      string `json:"commitSha,omitempty"`
	PipelineURL    string `json:"pipelineUrl,omitempty"`
	Category       string `json:"category,omitempty" jsonschema:"generated-file|unsupported-stack|pipeline-infra|permissions|other"`
}

func registerPipelineTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_pipelines_list",
		Description: "List CI runs for a MainPath repository. Pass sha to filter to one commit.",
	}, handlePipelinesList)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_pipelines_get",
		Description: "Get one pipeline and its jobs for a MainPath repository.",
	}, handlePipelinesGet)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_pipelines_wait",
		Description: "Block until the pipeline for a commit SHA leaves pending/running (default timeout 20m). A green run for an older SHA does not count. Use after every push.",
	}, handlePipelinesWait)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_pipelines_job_log",
		Description: "Read a redacted, truncated job log. Use after platform_pipelines_wait returns failed or canceled.",
	}, handlePipelinesJobLog)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_agent_report",
		Description: "Report a MainPath blocker to platform operators (generated files, missing permission, unsupported stack, infra pipeline). Do not report ordinary test failures you can fix.",
	}, handleAgentReport)
}

func handlePipelinesList(_ context.Context, _ *mcp.CallToolRequest, in pipelinesListInput) (*mcp.CallToolResult, any, error) {
	client, project, repo, err := requirePipelineRepo(in.ProjectID, in.RepositoryName)
	if err != nil {
		return toolError(err)
	}
	out, err := client.ListRepositoryPipelines(project.ID, repo, in.SHA)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(out)
}

func handlePipelinesGet(_ context.Context, _ *mcp.CallToolRequest, in pipelinesGetInput) (*mcp.CallToolResult, any, error) {
	if in.PipelineID <= 0 {
		return toolError(fmt.Errorf("pipelineId is required"))
	}
	client, project, repo, err := requirePipelineRepo(in.ProjectID, in.RepositoryName)
	if err != nil {
		return toolError(err)
	}
	out, err := client.GetRepositoryPipeline(project.ID, repo, in.PipelineID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(out)
}

func handlePipelinesWait(ctx context.Context, _ *mcp.CallToolRequest, in pipelinesWaitInput) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.SHA) == "" {
		return toolError(fmt.Errorf("sha is required"))
	}
	client, project, repo, err := requirePipelineRepo(in.ProjectID, in.RepositoryName)
	if err != nil {
		return toolError(err)
	}
	timeout := 20 * time.Minute
	if in.TimeoutSeconds > 0 {
		timeout = time.Duration(in.TimeoutSeconds) * time.Second
	}
	out, err := client.WaitForRepositoryPipeline(ctx, project.ID, repo, in.SHA, timeout)
	if err != nil {
		if out != nil {
			return toolSuccess(map[string]any{
				"error":    err.Error(),
				"pipeline": out,
			})
		}
		return toolError(err)
	}
	return toolSuccess(out)
}

func handlePipelinesJobLog(_ context.Context, _ *mcp.CallToolRequest, in pipelinesJobLogInput) (*mcp.CallToolResult, any, error) {
	if in.JobID <= 0 {
		return toolError(fmt.Errorf("jobId is required"))
	}
	client, project, repo, err := requirePipelineRepo(in.ProjectID, in.RepositoryName)
	if err != nil {
		return toolError(err)
	}
	out, err := client.GetRepositoryJobLog(project.ID, repo, in.JobID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(out)
}

func handleAgentReport(_ context.Context, _ *mcp.CallToolRequest, in agentReportInput) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.Subject) == "" || strings.TrimSpace(in.Message) == "" {
		return toolError(fmt.Errorf("subject and message are required"))
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	out, err := client.CreateAgentReport(apapi.AgentReportRequest{
		Subject:        in.Subject,
		Message:        in.Message,
		ProjectID:      in.ProjectID,
		RepositoryName: in.RepositoryName,
		CommitSHA:      in.CommitSHA,
		PipelineURL:    in.PipelineURL,
		Category:       in.Category,
	})
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(out)
}

func requirePipelineRepo(projectRef, repositoryName string) (*apapi.Client, *apapi.Project, string, error) {
	repo := strings.TrimSpace(repositoryName)
	if repo == "" {
		return nil, nil, "", fmt.Errorf("repositoryName is required")
	}
	client, err := requireClient()
	if err != nil {
		return nil, nil, "", err
	}
	project, err := client.ResolveProject(projectRef)
	if err != nil {
		return nil, nil, "", err
	}
	return client, project, repo, nil
}
