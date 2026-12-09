package apapi

import (
	"encoding/json"
	"fmt"
	"net/url"
)

type K6LoadTestScenario struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	File        string `json:"file"`
	Profile     string `json:"profile"`
	DefaultVus  int    `json:"defaultVus"`
	ProdAllowed bool   `json:"prodAllowed"`
}

type K6LoadTestRun struct {
	ID                string   `json:"id"`
	ProjectID         string   `json:"projectId"`
	PipelineID        int      `json:"pipelineId"`
	PipelineWebURL    *string  `json:"pipelineWebUrl"`
	Environment       string   `json:"environment"`
	DynamicSlug       *string  `json:"dynamicSlug"`
	Scenario          string   `json:"scenario"`
	Profile           string   `json:"profile"`
	Status            string   `json:"status"`
	Vus               *int     `json:"vus"`
	Duration          *string  `json:"duration"`
	P95Ms             *float64 `json:"p95Ms"`
	HTTPReqFailedRate *float64 `json:"httpReqFailedRate"`
	HTTPReqs          *int     `json:"httpReqs"`
	RequestsPerSecond *float64 `json:"requestsPerSecond"`
	Passed            *bool    `json:"passed"`
	ErrorMessage      *string  `json:"errorMessage"`
	StartedAt         string   `json:"startedAt"`
	FinishedAt        *string  `json:"finishedAt"`
	HasReport         bool     `json:"hasReport"`
	ReportHTML        *string  `json:"reportHtml,omitempty"`
	SummaryJSON       *string  `json:"summaryJson,omitempty"`
}

type K6LoadTestsOverview struct {
	Scenarios []K6LoadTestScenario `json:"scenarios"`
	Runs      []K6LoadTestRun      `json:"runs"`
}

type StartK6LoadTestRequest struct {
	Environment string `json:"environment"`
	Scenario    string `json:"scenario,omitempty"`
	Profile     string `json:"profile,omitempty"`
	Vus         *int   `json:"vus,omitempty"`
	Duration    string `json:"duration,omitempty"`
	DynamicSlug string `json:"dynamicSlug,omitempty"`
	ConfirmProd bool   `json:"confirmProd,omitempty"`
}

func (c *Client) ListProjectLoadTests(projectID string) (*K6LoadTestsOverview, error) {
	var out K6LoadTestsOverview
	path := fmt.Sprintf("/my/projects/%s/load-tests", url.PathEscape(projectID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) StartProjectLoadTest(projectID string, req StartK6LoadTestRequest) (*K6LoadTestRun, error) {
	var out K6LoadTestRun
	path := fmt.Sprintf("/my/projects/%s/load-tests", url.PathEscape(projectID))
	if err := c.do("POST", path, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetProjectLoadTest(projectID, runID string) (*K6LoadTestRun, error) {
	var out K6LoadTestRun
	path := fmt.Sprintf("/my/projects/%s/load-tests/%s", url.PathEscape(projectID), url.PathEscape(runID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetProjectLoadTestReport(projectID, runID string) (*K6LoadTestRun, error) {
	var raw json.RawMessage
	path := fmt.Sprintf("/my/projects/%s/load-tests/%s/report", url.PathEscape(projectID), url.PathEscape(runID))
	if err := c.do("GET", path, nil, &raw); err != nil {
		return nil, err
	}
	var wrapped struct {
		Run K6LoadTestRun `json:"run"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Run.ID != "" {
		return &wrapped.Run, nil
	}
	var run K6LoadTestRun
	if err := json.Unmarshal(raw, &run); err != nil {
		return nil, err
	}
	return &run, nil
}

func (c *Client) DeleteProjectLoadTest(projectID, runID string) error {
	path := fmt.Sprintf("/my/projects/%s/load-tests/%s", url.PathEscape(projectID), url.PathEscape(runID))
	return c.do("DELETE", path, nil, nil)
}
