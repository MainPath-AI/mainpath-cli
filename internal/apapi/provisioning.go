package apapi

import (
	"fmt"
	"net/url"
)

func (c *Client) ListPendingProvisions() ([]PendingProvision, error) {
	var out []PendingProvision
	if err := c.do("GET", "/my/iac/pending-provisions", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) GetPipelineStatus(pipelineID int64, projectRef string) (*PipelineStatus, error) {
	var out PipelineStatus
	path := fmt.Sprintf("/my/iac-pipelines/%d", pipelineID)
	if projectRef != "" {
		path += "?projectRef=" + url.QueryEscape(projectRef)
	}
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (sync *GitlabSync) PipelineIDValue() int64 {
	if sync == nil || sync.PipelineID == nil {
		return 0
	}
	return sync.PipelineID.Int64()
}

func (sync *GitlabSync) ProjectRefValue() string {
	if sync == nil || sync.ProjectRef == nil {
		return ""
	}
	return *sync.ProjectRef
}
