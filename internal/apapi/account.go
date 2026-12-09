package apapi

import (
	"net/url"
	"strings"
)

type AccountProfile struct {
	ID            string `json:"id"`
	Username      string `json:"username"`
	Email         string `json:"email"`
	Name          string `json:"name"`
	Language      string `json:"language"`
	IsSystemAdmin bool   `json:"is_system_admin"`
}

func (c *Client) GetAccountProfile() (*AccountProfile, error) {
	var out AccountProfile
	if err := c.do("GET", "/my/account/profile", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) AnnounceLocalRun(projectID, previewURL string, previewURLs []string) error {
	path := "/my/projects/" + url.PathEscape(strings.TrimSpace(projectID)) + "/local-run"
	body := map[string]any{}
	if preview := strings.TrimSpace(previewURL); preview != "" {
		body["previewUrl"] = preview
	}
	if previews := normalizePreviewURLs(previewURLs); len(previews) > 0 {
		body["previewUrls"] = previews
	}
	return c.do("POST", path, body, nil)
}

func normalizePreviewURLs(values []string) []string {
	seen := map[string]struct{}{}
	result := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}

type SetupToolStatus struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

type SetupToolsReport struct {
	AttemptID string            `json:"attemptId,omitempty"`
	Ready     bool              `json:"ready"`
	Tools     []SetupToolStatus `json:"tools"`
}

func (c *Client) ReportSetupTools(projectID string, report SetupToolsReport) error {
	path := "/my/projects/" + url.PathEscape(strings.TrimSpace(projectID)) + "/setup-tools"
	return c.do("POST", path, report, nil)
}

type CreatedAccountAPIKey struct {
	Key    string `json:"key"`
	APIKey struct {
		ID string `json:"id"`
	} `json:"apiKey"`
}

func (c *Client) CreateAccountAPIKey(name, expiresAt, organizationID string) (*CreatedAccountAPIKey, error) {
	body := map[string]any{"name": name}
	if strings.TrimSpace(expiresAt) != "" {
		body["expiresAt"] = expiresAt
	}
	if strings.TrimSpace(organizationID) != "" {
		body["organizationId"] = organizationID
	}
	var out CreatedAccountAPIKey
	if err := c.do("POST", "/my/account/api-keys", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) RevokeAccountAPIKey(id string) error {
	return c.do("DELETE", "/my/account/api-keys/"+url.PathEscape(id), nil, nil)
}

func (c *Client) RevokeCurrentAPIKey() error {
	var out struct {
		Revoked bool   `json:"revoked"`
		ID      string `json:"id"`
	}
	return c.do("POST", "/my/account/api-keys/revoke-current", map[string]any{}, &out)
}
