package apapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type GitlabPublicConfig struct {
	WebOrigin  string `json:"webOrigin"`
	APIBaseURL string `json:"apiBaseUrl"`
}

func (c *Client) GetGitlabPublicConfig() (*GitlabPublicConfig, error) {
	endpoint := strings.TrimRight(c.creds.BackendURL, "/") + "/auth/gitlab/config"
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}

	res, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return nil, &APIError{
			StatusCode: res.StatusCode,
			Body:       strings.TrimSpace(string(body)),
		}
	}

	var out GitlabPublicConfig
	if len(body) == 0 {
		return nil, fmt.Errorf("empty gitlab config response")
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
