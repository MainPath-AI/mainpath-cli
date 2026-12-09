package apapi

import (
	"fmt"
	"net/url"
)

type ProjectCloneRepository struct {
	Name            string `json:"name"`
	RelativePath    string `json:"relativePath,omitempty"`
	Source          string `json:"source"`
	GitlabPath      string `json:"gitlabPath,omitempty"`
	CloneURL        string `json:"cloneUrl,omitempty"`
	ComponentType   string `json:"componentType,omitempty"`
	TechStack       string `json:"techStack,omitempty"`
	ReadAccessScope string `json:"readAccessScope,omitempty"`
}

func (r ProjectCloneRepository) IsValid() bool {
	return r.Name != ""
}

func (r ProjectCloneRepository) GitlabRepositoryPath(gitlabGroupPath string) string {
	if path := r.GitlabPath; path != "" {
		return path
	}
	group := gitlabGroupPath
	if group == "" {
		return r.Name
	}
	return group + "/" + r.Name
}

type ProjectCloneRepositoriesPayload struct {
	OrganizationID  string                   `json:"organizationId"`
	ProjectID       string                   `json:"projectId"`
	GitlabGroupPath string                   `json:"gitlabGroupPath"`
	Repositories    []ProjectCloneRepository `json:"repositories"`
}

func (c *Client) GetProjectCloneRepositories(projectID string) (*ProjectCloneRepositoriesPayload, error) {
	var out ProjectCloneRepositoriesPayload
	path := fmt.Sprintf("/my/local-app/projects/%s/clone-repositories", url.PathEscape(projectID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
