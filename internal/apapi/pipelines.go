package apapi

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
)

type RepositoryPipeline struct {
	ID         int     `json:"id"`
	Status     string  `json:"status"`
	Ref        string  `json:"ref"`
	SHA        string  `json:"sha"`
	WebURL     *string `json:"webUrl,omitempty"`
	CreatedAt  *string `json:"createdAt,omitempty"`
	UpdatedAt  *string `json:"updatedAt,omitempty"`
	FinishedAt *string `json:"finishedAt,omitempty"`
}

type RepositoryPipelineJob struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Status string  `json:"status"`
	Stage  string  `json:"stage,omitempty"`
	WebURL *string `json:"webUrl,omitempty"`
}

type RepositoryPipelineList struct {
	Pipelines   []RepositoryPipeline `json:"pipelines"`
	Unavailable bool                 `json:"unavailable"`
	GitlabPath  string               `json:"gitlabPath,omitempty"`
}

type RepositoryPipelineDetail struct {
	Pipeline    RepositoryPipeline      `json:"pipeline"`
	Jobs        []RepositoryPipelineJob `json:"jobs"`
	Unavailable bool                    `json:"unavailable"`
	GitlabPath  string                  `json:"gitlabPath,omitempty"`
}

type RepositoryJobLog struct {
	JobID       int    `json:"jobId"`
	Trace       string `json:"trace"`
	Truncated   bool   `json:"truncated"`
	Unavailable bool   `json:"unavailable"`
}

func (c *Client) ListRepositoryPipelines(projectID, repositoryName, sha string) (*RepositoryPipelineList, error) {
	var out RepositoryPipelineList
	path := fmt.Sprintf(
		"/my/projects/%s/repositories/%s/pipelines",
		url.PathEscape(projectID),
		url.PathEscape(repositoryName),
	)
	if strings.TrimSpace(sha) != "" {
		path += "?sha=" + url.QueryEscape(strings.TrimSpace(sha))
	}
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetRepositoryPipeline(projectID, repositoryName string, pipelineID int) (*RepositoryPipelineDetail, error) {
	var out RepositoryPipelineDetail
	path := fmt.Sprintf(
		"/my/projects/%s/repositories/%s/pipelines/%d",
		url.PathEscape(projectID),
		url.PathEscape(repositoryName),
		pipelineID,
	)
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetRepositoryJobLog(projectID, repositoryName string, jobID int) (*RepositoryJobLog, error) {
	var out RepositoryJobLog
	path := fmt.Sprintf(
		"/my/projects/%s/repositories/%s/jobs/%d/log",
		url.PathEscape(projectID),
		url.PathEscape(repositoryName),
		jobID,
	)
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

type AgentReportRequest struct {
	Subject        string `json:"subject"`
	Message        string `json:"message"`
	ProjectID      string `json:"projectId,omitempty"`
	RepositoryName string `json:"repositoryName,omitempty"`
	CommitSHA      string `json:"commitSha,omitempty"`
	PipelineURL    string `json:"pipelineUrl,omitempty"`
	Category       string `json:"category,omitempty"`
}

type AgentReportResult struct {
	ID       string `json:"id"`
	TicketID string `json:"ticketId,omitempty"`
	OK       bool   `json:"ok"`
}

func (c *Client) CreateAgentReport(req AgentReportRequest) (*AgentReportResult, error) {
	var out AgentReportResult
	if err := c.do("POST", "/my/agent-reports", req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) WaitForRepositoryPipeline(ctx context.Context, projectID, repo, sha string, timeout time.Duration) (*RepositoryPipelineDetail, error) {
	if timeout <= 0 {
		timeout = 20 * time.Minute
	}
	if ctx == nil {
		ctx = context.Background()
	}
	deadline := time.Now().Add(timeout)
	var last *RepositoryPipelineDetail
	for {
		if err := ctx.Err(); err != nil {
			if last != nil {
				return last, fmt.Errorf("cancelled waiting for pipeline of %s (status %s): %w", sha, last.Pipeline.Status, err)
			}
			return nil, err
		}
		listed, err := c.ListRepositoryPipelines(projectID, repo, sha)
		if err != nil {
			return nil, err
		}
		if listed.Unavailable {
			return &RepositoryPipelineDetail{Unavailable: true, GitlabPath: listed.GitlabPath}, fmt.Errorf("GitLab pipelines are unavailable")
		}
		if len(listed.Pipelines) > 0 {
			selected := preferredCommitPipeline(listed.Pipelines)
			detail, err := c.GetRepositoryPipeline(projectID, repo, selected.ID)
			if err != nil {
				return nil, err
			}
			last = detail
			if detail.Unavailable || detail.Pipeline.SHA != sha {
				return detail, fmt.Errorf("pipeline %d could not be verified for commit %s", selected.ID, sha)
			}
			status := strings.ToLower(detail.Pipeline.Status)
			if status == "success" {
				return detail, nil
			}
			if !pipelineIsActive(status) {
				return detail, fmt.Errorf("pipeline %d ended with status %s", selected.ID, status)
			}
		}
		if time.Now().After(deadline) {
			if last != nil {
				return last, fmt.Errorf("timed out waiting for pipeline of %s (status %s)", sha, last.Pipeline.Status)
			}
			return nil, fmt.Errorf("timed out waiting for a pipeline of %s", sha)
		}
		timer := time.NewTimer(15 * time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			if last != nil {
				return last, fmt.Errorf("cancelled waiting for pipeline of %s (status %s): %w", sha, last.Pipeline.Status, ctx.Err())
			}
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
}

// Release tag pipelines can finish while the main pipeline still deploys and
// tests the same commit. Their updated_at ordering must not shorten this wait.
func preferredCommitPipeline(pipelines []RepositoryPipeline) RepositoryPipeline {
	selected := pipelines[0]
	for _, pipeline := range pipelines {
		if pipeline.Ref == "main" && (selected.Ref != "main" || pipeline.ID > selected.ID) {
			selected = pipeline
		}
	}
	return selected
}

func pipelineIsActive(status string) bool {
	switch status {
	case "created", "waiting_for_resource", "preparing", "pending", "running", "scheduled", "manual":
		return true
	default:
		return false
	}
}
