package apapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type ProjectLogAccess struct {
	ProjectID            string   `json:"projectId"`
	ReadableEnvironments []string `json:"readableEnvironments"`
}

type ProjectLogSearch struct {
	Environment string `json:"environment" jsonschema:"dev, prod, or preview"`
	Query       string `json:"query" jsonschema:"LogQL stream query"`
	Limit       int    `json:"limit,omitempty" jsonschema:"maximum number of log entries, from 1 to 500 (default 100)"`
	Start       string `json:"start,omitempty" jsonschema:"range start in RFC3339 format"`
	End         string `json:"end,omitempty" jsonschema:"range end in RFC3339 format"`
}

func (c *Client) ProjectLogAccess(projectID string) (ProjectLogAccess, error) {
	var access ProjectLogAccess
	err := c.do(http.MethodGet, projectLogsPath(projectID), nil, &access)
	return access, err
}

func (c *Client) SearchProjectLogs(ctx context.Context, projectID string, search ProjectLogSearch) (json.RawMessage, error) {
	switch search.Environment {
	case "dev", "prod", "preview":
	default:
		return nil, fmt.Errorf("environment must be dev, prod, or preview")
	}
	if strings.TrimSpace(search.Query) == "" {
		return nil, fmt.Errorf("LogQL query is required")
	}
	if search.Limit == 0 {
		search.Limit = 100
	}
	if search.Limit < 1 || search.Limit > 500 {
		return nil, fmt.Errorf("limit must be between 1 and 500")
	}
	var grant struct {
		URL   string `json:"url"`
		Token string `json:"token"`
	}
	args := url.Values{"environment": {search.Environment}}
	err := c.do(http.MethodGet, projectLogsPath(projectID)+"/grant?"+args.Encode(), nil, &grant)
	if err != nil {
		return nil, err
	}
	destination, err := url.Parse(grant.URL)
	if err != nil || destination.Scheme != "https" || destination.Hostname() == "" ||
		destination.User != nil || destination.RawQuery != "" || destination.Fragment != "" ||
		destination.Path != "/projects/"+projectID+"/"+search.Environment+"/loki/api/v1/query_range" ||
		grant.Token == "" {
		return nil, fmt.Errorf("MainPath returned an invalid log query grant")
	}

	args = url.Values{"query": {search.Query}, "limit": {strconv.Itoa(search.Limit)}}
	if search.Start != "" {
		args.Set("start", search.Start)
	}
	if search.End != "" {
		args.Set("end", search.End)
	}
	destination.RawQuery = args.Encode()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, destination.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("could not create log query request")
	}
	request.Header.Set("Authorization", "Bearer "+grant.Token)
	request.Header.Set("Accept", "application/json")
	queryClient := *c.http
	queryClient.Timeout = 20 * time.Second
	queryClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	response, err := queryClient.Do(request)
	if err != nil {
		return nil, fmt.Errorf("logging server did not respond")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("logging server returned HTTP %d", response.StatusCode)
	}
	const maximumResponse = 4 << 20
	data, err := io.ReadAll(io.LimitReader(response.Body, maximumResponse+1))
	if err != nil || len(data) > maximumResponse || !json.Valid(data) {
		return nil, fmt.Errorf("logging server returned an invalid or oversized result")
	}
	return json.RawMessage(data), nil
}

func projectLogsPath(projectID string) string {
	return "/my/projects/" + url.PathEscape(projectID) + "/logs"
}
