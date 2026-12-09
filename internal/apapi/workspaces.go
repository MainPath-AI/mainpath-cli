package apapi

import (
	"fmt"
	"net/url"
)

type WorkspaceMutationResult struct {
	Workspace Workspace   `json:"workspace"`
	Sync      *GitlabSync `json:"-"`
}

func (c *Client) ListWorkspaces() ([]Workspace, error) {
	var out []Workspace
	if err := c.do("GET", "/my/workspaces", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) ListOrganizationWorkspaces() ([]Workspace, error) {
	var out []Workspace
	if err := c.do("GET", c.organizationPath("workspaces"), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) GetWorkspace(workspaceID string) (*Workspace, error) {
	workspaces, err := c.ListWorkspaces()
	if err != nil {
		return nil, err
	}
	for i := range workspaces {
		if workspaces[i].ID == workspaceID {
			return &workspaces[i], nil
		}
	}
	return nil, fmt.Errorf("workspace %q not found", workspaceID)
}

func (c *Client) GetWorkspaceConnection(workspaceID string) (*WorkspaceConnection, error) {
	var out WorkspaceConnection
	path := fmt.Sprintf("/my/workspaces/%s/connection", url.PathEscape(workspaceID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateWorkspace(req WorkspaceCreateRequest) (*WorkspaceMutationResult, error) {
	var out struct {
		Workspace Workspace  `json:"workspace"`
		Sync      GitlabSync `json:"sync"`
	}
	if err := c.do("POST", c.organizationPath("workspaces/create-workspace"), req, &out); err != nil {
		return nil, err
	}
	sync := out.Sync
	return &WorkspaceMutationResult{Workspace: out.Workspace, Sync: &sync}, nil
}

func (c *Client) UpdateWorkspace(workspaceID string, req WorkspaceUpdateRequest) (*WorkspaceMutationResult, error) {
	var out struct {
		Workspace Workspace  `json:"workspace"`
		Sync      GitlabSync `json:"sync"`
	}
	path := fmt.Sprintf("/my/workspaces/%s/update-workspace", url.PathEscape(workspaceID))
	if err := c.do("PATCH", path, req, &out); err != nil {
		return nil, err
	}
	sync := out.Sync
	return &WorkspaceMutationResult{Workspace: out.Workspace, Sync: &sync}, nil
}

func (c *Client) DeleteWorkspace(workspaceID string) (*GitlabSync, error) {
	var out struct {
		Deleted     bool        `json:"deleted"`
		WorkspaceID string      `json:"workspaceId"`
		Sync        *GitlabSync `json:"sync"`
	}
	path := fmt.Sprintf("/my/workspaces/%s/delete-workspace", url.PathEscape(workspaceID))
	if err := c.do("DELETE", path, nil, &out); err != nil {
		return nil, err
	}
	return out.Sync, nil
}
