package apapi

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type RolloutRequest struct {
	RepositoryName string `json:"repositoryName"`
	Version        string `json:"version"`
}
type RolloutResult struct {
	PipelineID     int    `json:"pipelineId"`
	PipelineWebURL string `json:"pipelineWebUrl"`
	ProjectRef     string `json:"projectRef"`
}

func (c *Client) ProjectDeployments(projectID string) (map[string]any, error) {
	var out map[string]any
	err := c.do("GET", "/my/projects/"+url.PathEscape(projectID)+"/deployments?fresh=true", nil, &out)
	return out, err
}
func (c *Client) RolloutProject(projectID, environment string, req RolloutRequest) (*RolloutResult, error) {
	if environment != "dev" && environment != "prod" {
		return nil, fmt.Errorf("environment must be dev or prod")
	}
	if strings.TrimSpace(req.RepositoryName) == "" || strings.TrimSpace(req.Version) == "" {
		return nil, fmt.Errorf("repository and explicit version are required")
	}
	var out RolloutResult
	err := c.do("POST", "/my/projects/"+url.PathEscape(projectID)+"/environments/"+environment+"/rollout", req, &out)
	return &out, err
}
func (c *Client) WaitForDeployment(ctx context.Context, projectID string, rollout *RolloutResult) (map[string]any, error) {
	if rollout.PipelineID <= 0 {
		return nil, fmt.Errorf("rollout returned no pipeline id")
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Minute)
	defer cancel()
	for {
		var out map[string]any
		path := fmt.Sprintf("/my/projects/%s/deploy-pipelines/%d?projectRef=%s", url.PathEscape(projectID), rollout.PipelineID, url.QueryEscape(rollout.ProjectRef))
		if err := c.do("GET", path, nil, &out); err != nil {
			return nil, err
		}
		status, _ := out["status"].(string)
		if status == "success" {
			return out, nil
		}
		if status == "failed" || status == "canceled" || status == "skipped" {
			return out, fmt.Errorf("deployment ended with %s", status)
		}
		select {
		case <-ctx.Done():
			return out, ctx.Err()
		case <-time.After(10 * time.Second):
		}
	}
}
