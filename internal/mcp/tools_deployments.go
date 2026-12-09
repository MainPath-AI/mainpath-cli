package mcp

import (
	"context"
	"fmt"
	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type deploymentsInput struct {
	ProjectID string `json:"projectId"`
}
type rolloutInput struct {
	ProjectID      string `json:"projectId"`
	RepositoryName string `json:"repositoryName"`
	Version        string `json:"version" jsonschema:"explicit version already tested on Dev"`
	Environment    string `json:"environment" jsonschema:"dev or prod"`
	Confirm        bool   `json:"confirm" jsonschema:"true only when the user requested this rollout"`
}

func registerDeploymentTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "platform_projects_deployments", Description: "Read configured Dev and Prod versions and addresses. This is desired state, not proof of live availability."}, handleDeployments)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_projects_rollout", Description: "Roll out an explicit tested version to dev or prod and wait for the deployment pipeline. Requires user authorization and confirm=true. Verify the returned environment address separately. Never submits store releases."}, handleRollout)
}
func handleDeployments(_ context.Context, _ *mcp.CallToolRequest, in deploymentsInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	out, err := client.ProjectDeployments(project.ID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(out)
}
func handleRollout(ctx context.Context, _ *mcp.CallToolRequest, in rolloutInput) (*mcp.CallToolResult, any, error) {
	if !in.Confirm {
		return toolError(fmt.Errorf("rollout requires confirm=true and user authorization"))
	}
	client, project, repo, err := requirePipelineRepo(in.ProjectID, in.RepositoryName)
	if err != nil {
		return toolError(err)
	}
	out, err := client.RolloutProject(project.ID, in.Environment, apapi.RolloutRequest{RepositoryName: repo, Version: in.Version})
	if err != nil {
		return toolError(err)
	}
	status, err := client.WaitForDeployment(ctx, project.ID, out)
	if err != nil {
		return toolError(err)
	}
	env, err := client.ProjectDeployments(project.ID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"rollout": out, "pipeline": status, "deployments": env})
}
