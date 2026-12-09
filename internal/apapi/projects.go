package apapi

import (
	"fmt"
	"net/url"
	"strings"
)

type ProjectMutationResult struct {
	Project Project     `json:"project"`
	Sync    *GitlabSync `json:"-"`
}

func (c *Client) ListProjects() ([]Project, error) {
	var out []Project
	if err := c.do("GET", "/my/projects", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) ListOrganizationProjects() ([]Project, error) {
	var out []Project
	if err := c.do("GET", c.organizationPath("projects"), nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) GetProject(projectID string) (*Project, error) {
	project, err := c.findProject(projectID, listProjectsForClient(c))
	if err == nil {
		return project, nil
	}
	// Current-org list can succeed while the project lives in another org.
	return c.findProject(projectID, c.ListProjects)
}

func listProjectsForClient(c *Client) func() ([]Project, error) {
	return func() ([]Project, error) {
		projects, err := c.ListOrganizationProjects()
		if err != nil {
			return c.ListProjects()
		}
		return projects, nil
	}
}

func (c *Client) ResolveProject(ref string) (*Project, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, fmt.Errorf("project reference is required")
	}

	projects, err := c.ListProjects()
	if err != nil {
		return nil, err
	}

	if strings.Contains(ref, "/") {
		parts := strings.SplitN(ref, "/", 2)
		orgSlug := strings.TrimSpace(parts[0])
		projectSlug := strings.TrimSpace(parts[1])
		if orgSlug == "" || projectSlug == "" {
			return nil, fmt.Errorf("invalid project reference %q (expected org/project)", ref)
		}
		for i := range projects {
			if projects[i].OrganizationSlug == orgSlug && projects[i].Slug == projectSlug {
				return &projects[i], nil
			}
		}
		return nil, fmt.Errorf("project %q not found", ref)
	}

	for i := range projects {
		if projects[i].ID == ref {
			return &projects[i], nil
		}
	}

	orgProjects, err := c.ListOrganizationProjects()
	if err == nil {
		for i := range orgProjects {
			if orgProjects[i].Slug == ref {
				return &orgProjects[i], nil
			}
		}
	}

	for i := range projects {
		if projects[i].Slug == ref {
			return &projects[i], nil
		}
	}

	return nil, fmt.Errorf("project %q not found", ref)
}

func (c *Client) findProject(ref string, listFn func() ([]Project, error)) (*Project, error) {
	projects, err := listFn()
	if err != nil {
		return nil, err
	}
	for i := range projects {
		if projects[i].ID == ref {
			return &projects[i], nil
		}
	}
	return nil, fmt.Errorf("project %q not found", ref)
}

type ProjectImportRequestStatus struct {
	Status    string `json:"status"`
	ProjectID string `json:"projectId,omitempty"`
}

func (c *Client) GetProjectImportRequest(requestID string) (*ProjectImportRequestStatus, error) {
	var out ProjectImportRequestStatus
	path := c.organizationPath("projects/import-requests/" + url.PathEscape(requestID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateProject(req ProjectCreateRequest) (*ProjectMutationResult, error) {
	var out struct {
		Project Project    `json:"project"`
		Sync    GitlabSync `json:"sync"`
	}
	if err := c.do("POST", c.organizationPath("projects/create-project"), req, &out); err != nil {
		return nil, err
	}
	sync := out.Sync
	return &ProjectMutationResult{Project: out.Project, Sync: &sync}, nil
}

func (c *Client) UpdateProject(projectID string, req ProjectUpdateRequest) (*ProjectMutationResult, error) {
	var out struct {
		Project Project    `json:"project"`
		Sync    GitlabSync `json:"sync"`
	}
	path := fmt.Sprintf("/my/projects/%s/update-project", url.PathEscape(projectID))
	if err := c.do("PATCH", path, req, &out); err != nil {
		return nil, err
	}
	sync := out.Sync
	return &ProjectMutationResult{Project: out.Project, Sync: &sync}, nil
}

func (c *Client) DeleteProject(projectID string) (*GitlabSync, error) {
	var out struct {
		Deleted   bool        `json:"deleted"`
		ProjectID string      `json:"projectId"`
		Sync      *GitlabSync `json:"sync"`
	}
	path := fmt.Sprintf("/my/projects/%s/delete-project", url.PathEscape(projectID))
	if err := c.do("DELETE", path, nil, &out); err != nil {
		return nil, err
	}
	return out.Sync, nil
}

func (c *Client) GetProjectLastSync(projectID string) (*GitlabSync, error) {
	var out GitlabSync
	path := fmt.Sprintf("/my/projects/%s/iac/last-sync", url.PathEscape(projectID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
