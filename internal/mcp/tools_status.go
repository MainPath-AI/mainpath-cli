package mcp

import (
	"context"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

type statusInput struct {
	Subject  string `json:"subject" jsonschema:"one of: project, workspace, organization, server, gitlab_access"`
	EntityID string `json:"entityId"`
}

type watchInput struct {
	Subject             string `json:"subject" jsonschema:"one of: project, workspace, organization, server, gitlab_access"`
	EntityID            string `json:"entityId"`
	TimeoutSeconds      int    `json:"timeoutSeconds,omitempty"`
	PollIntervalSeconds int    `json:"pollIntervalSeconds,omitempty"`
}

func registerStatusWatchTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_status",
		Description: "Get user-facing setup status for a project, workspace, organization, server, or access change. Never returns internal infrastructure terms.",
	}, handleStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_watch",
		Description: "Block until setup finishes (default poll every 5s, timeout 30m). Use after create/update/delete. Returns only user-facing status fields.",
	}, handleWatch)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_status",
		Description: "Convenience wrapper for platform_status with subject=project.",
	}, handleProjectStatus)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_workspaces_status",
		Description: "Convenience wrapper for platform_status with subject=workspace.",
	}, handleWorkspaceStatus)
}

type projectIDOnly struct {
	ProjectID string `json:"projectId"`
}

type workspaceIDOnly struct {
	WorkspaceID string `json:"workspaceId"`
}

func handleStatus(ctx context.Context, _ *mcp.CallToolRequest, in statusInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	subject := provisioning.Subject(in.Subject)
	status, err := provisioning.ResolveStatus(ctx, client, subject, in.EntityID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(status)
}

func handleWatch(ctx context.Context, _ *mcp.CallToolRequest, in watchInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	interval := provisioning.DefaultInterval
	timeout := provisioning.DefaultTimeout
	if in.PollIntervalSeconds > 0 {
		interval = time.Duration(in.PollIntervalSeconds) * time.Second
	}
	if in.TimeoutSeconds > 0 {
		timeout = time.Duration(in.TimeoutSeconds) * time.Second
	}
	subject := provisioning.Subject(in.Subject)
	status, err := provisioning.Watch(ctx, func(ctx context.Context) (provisioning.Status, error) {
		return provisioning.ResolveStatus(ctx, client, subject, in.EntityID)
	}, provisioning.WatchOptions{Interval: interval, Timeout: timeout})
	if err != nil {
		return toolError(fmt.Errorf("%v", err))
	}
	return toolSuccess(status)
}

func handleProjectStatus(ctx context.Context, _ *mcp.CallToolRequest, in projectIDOnly) (*mcp.CallToolResult, any, error) {
	return handleStatus(ctx, nil, statusInput{Subject: string(provisioning.SubjectProject), EntityID: in.ProjectID})
}

func handleWorkspaceStatus(ctx context.Context, _ *mcp.CallToolRequest, in workspaceIDOnly) (*mcp.CallToolResult, any, error) {
	return handleStatus(ctx, nil, statusInput{Subject: string(provisioning.SubjectWorkspace), EntityID: in.WorkspaceID})
}
