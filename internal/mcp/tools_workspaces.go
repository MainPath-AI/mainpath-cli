package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

type workspaceCreateInput struct {
	Flavor      string   `json:"flavor" jsonschema:"one of: ubuntu; macos and windows are coming soon"`
	Location    string   `json:"location,omitempty" jsonschema:"one of: cologne, ovh. cologne is Proxmox, ovh is OVHcloud DE1"`
	Scope       string   `json:"scope,omitempty" jsonschema:"one of: project, user"`
	ProjectID   string   `json:"projectId,omitempty"`
	ProjectIDs  []string `json:"projectIds,omitempty"`
	UserID      string   `json:"userId,omitempty"`
	Description string   `json:"description,omitempty"`
}

type workspaceUpdateInput struct {
	WorkspaceID string `json:"workspaceId"`
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	DesktopPort *int   `json:"desktopPort,omitempty"`
	VMStarted   *bool  `json:"vmStarted,omitempty"`
}

type workspaceDeleteInput struct {
	WorkspaceID string `json:"workspaceId"`
	Confirm     bool   `json:"confirm"`
}

func registerWorkspaceTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "platform_workspaces_list", Description: "List cloud workspaces in the current organization. Admins see every workspace in that organization."}, handleWorkspacesList)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_workspaces_get", Description: "Get workspace details and connection info."}, handleWorkspacesGet)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_workspaces_create", Description: "Create a cloud workspace. Returns workspace + provisioning status."}, handleWorkspacesCreate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_workspaces_update", Description: "Update a cloud workspace."}, handleWorkspacesUpdate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_workspaces_delete", Description: "Delete a cloud workspace. Requires confirm=true."}, handleWorkspacesDelete)
}

func handleWorkspacesList(_ context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	workspaces, err := client.ListOrganizationWorkspaces()
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(workspaces)
}

func handleWorkspacesGet(_ context.Context, _ *mcp.CallToolRequest, in workspaceIDOnly) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	ws, err := client.GetWorkspace(in.WorkspaceID)
	if err != nil {
		return toolError(err)
	}
	connection, err := client.GetWorkspaceConnection(in.WorkspaceID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"workspace": ws, "connection": connection})
}

func handleWorkspacesCreate(_ context.Context, _ *mcp.CallToolRequest, in workspaceCreateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	userID := in.UserID
	if userID == "" {
		profile, err := auth.GetMe(client.Credentials())
		if err != nil {
			return toolError(err)
		}
		userID = profile.ID
	}
	if err := apapi.ComingSoonWorkspaceFlavor(in.Flavor); err != nil {
		return toolError(err)
	}
	normalizedLocation, err := apapi.NormalizeWorkspaceLocation(in.Location)
	if err != nil {
		return toolError(err)
	}
	req := apapi.WorkspaceCreateRequest{UserID: userID, Flavor: in.Flavor}
	if normalizedLocation != "" {
		req.Location = &normalizedLocation
	}
	if in.ProjectID != "" {
		req.ProjectID = &in.ProjectID
	}
	if in.Scope != "" {
		req.Scope = &in.Scope
	}
	if in.Description != "" {
		req.Description = &in.Description
	}
	if len(in.ProjectIDs) > 0 {
		req.ProjectIDs = in.ProjectIDs
	}
	result, err := client.CreateWorkspace(req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectWorkspace, result.Workspace.ID, result.Workspace.Name, provisioning.PhaseCreating, result.Sync)
	return toolSuccess(map[string]any{"workspace": result.Workspace, "provisioning": status})
}

func handleWorkspacesUpdate(_ context.Context, _ *mcp.CallToolRequest, in workspaceUpdateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.WorkspaceUpdateRequest{}
	if in.Name != "" {
		req.Name = &in.Name
	}
	if in.Description != "" {
		req.Description = &in.Description
	}
	req.DesktopPort = in.DesktopPort
	req.VMStarted = in.VMStarted
	result, err := client.UpdateWorkspace(in.WorkspaceID, req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectWorkspace, result.Workspace.ID, result.Workspace.Name, provisioning.PhaseUpdating, result.Sync)
	return toolSuccess(map[string]any{"workspace": result.Workspace, "provisioning": status})
}

func handleWorkspacesDelete(_ context.Context, _ *mcp.CallToolRequest, in workspaceDeleteInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "delete workspace"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	sync, err := client.DeleteWorkspace(in.WorkspaceID)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectWorkspace, in.WorkspaceID, "", provisioning.PhaseDeleting, sync)
	return toolSuccess(map[string]any{"deleted": true, "workspaceId": in.WorkspaceID, "provisioning": status})
}
