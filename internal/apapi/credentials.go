package apapi

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
)

var ServerCredentialTypes = map[string]bool{
	"ssh":                    true,
	"hetzner_server":         true,
	"managed_hetzner_server": true,
	"hostinger_server":       true,
}

func IsServerCredentialType(t string) bool {
	return ServerCredentialTypes[t]
}

type CredentialMutationResult struct {
	Credential OrganizationCredential `json:"credential"`
	Sync       *GitlabSync            `json:"-"`
}

func (c *Client) CreateCredential(organizationID string, req CredentialCreateRequest) (*CredentialMutationResult, error) {
	var raw map[string]json.RawMessage
	path := fmt.Sprintf("/my/organizations/%s/credentials/create-credential", url.PathEscape(organizationID))
	if err := c.do("POST", path, req, &raw); err != nil {
		return nil, err
	}
	return parseCredentialMutation(raw, "")
}

func (c *Client) UpdateCredential(organizationID, credentialID string, req CredentialUpdateRequest) (*CredentialMutationResult, error) {
	var raw map[string]json.RawMessage
	path := fmt.Sprintf(
		"/my/organizations/%s/credentials/%s/update-credential",
		url.PathEscape(organizationID),
		url.PathEscape(credentialID),
	)
	if err := c.do("PATCH", path, req, &raw); err != nil {
		return nil, err
	}
	return parseCredentialMutation(raw, credentialID)
}

func (c *Client) DeleteCredential(organizationID, credentialID string) (*GitlabSync, error) {
	var out struct {
		Deleted      bool        `json:"deleted"`
		CredentialID string      `json:"credentialId"`
		Sync         *GitlabSync `json:"sync"`
	}
	path := fmt.Sprintf(
		"/my/organizations/%s/credentials/%s/delete-credential",
		url.PathEscape(organizationID),
		url.PathEscape(credentialID),
	)
	if err := c.do("DELETE", path, nil, &out); err != nil {
		return nil, err
	}
	return out.Sync, nil
}

func (c *Client) GetCredentialMonitoringStats(organizationID, credentialID string) (map[string]any, error) {
	var out map[string]any
	path := fmt.Sprintf(
		"/my/organizations/%s/credentials/%s/monitoring-stats",
		url.PathEscape(organizationID),
		url.PathEscape(credentialID),
	)
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) SetCredentialMonitoring(organizationID, credentialID string, enabled bool) (*CredentialMutationResult, error) {
	flag := "false"
	if enabled {
		flag = "true"
	}
	return c.UpdateCredential(organizationID, credentialID, CredentialUpdateRequest{
		Configuration: map[string]string{
			"monitorEnabled": flag,
		},
	})
}

func (c *Client) SetCredentialFirewall(organizationID, credentialID string, enabled bool, allowedCidrs *[]string) (*CredentialMutationResult, error) {
	flag := "false"
	if enabled {
		flag = "true"
	}
	cfg := map[string]string{
		"firewallEnabled": flag,
	}
	if allowedCidrs != nil {
		cidrs := make([]string, 0, len(*allowedCidrs))
		for _, item := range *allowedCidrs {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			cidrs = append(cidrs, item)
		}
		raw, err := json.Marshal(cidrs)
		if err != nil {
			return nil, err
		}
		cfg["firewallAllowedCidrs"] = string(raw)
	}
	return c.UpdateCredential(organizationID, credentialID, CredentialUpdateRequest{
		Configuration: cfg,
	})
}

func (c *Client) RotateManagedServerRootPassword(organizationID, credentialID string) (*CredentialMutationResult, error) {
	var raw map[string]json.RawMessage
	path := fmt.Sprintf(
		"/my/organizations/%s/credentials/%s/managed-server/rotate-root-password",
		url.PathEscape(organizationID),
		url.PathEscape(credentialID),
	)
	if err := c.do("POST", path, map[string]any{}, &raw); err != nil {
		return nil, err
	}
	return parseCredentialMutation(raw, credentialID)
}

func (c *Client) RotateHetznerServerRootPassword(organizationID, credentialID string) (*CredentialMutationResult, error) {
	var raw map[string]json.RawMessage
	path := fmt.Sprintf(
		"/my/organizations/%s/credentials/%s/hetzner-cloud-server/rotate-root-password",
		url.PathEscape(organizationID),
		url.PathEscape(credentialID),
	)
	if err := c.do("POST", path, map[string]any{}, &raw); err != nil {
		return nil, err
	}
	return parseCredentialMutation(raw, credentialID)
}

func (c *Client) ValidateHetznerCloudToken(organizationID, apiToken string) (map[string]any, error) {
	var out map[string]any
	path := fmt.Sprintf("/my/organizations/%s/credentials/validate-hetzner-cloud-token", url.PathEscape(organizationID))
	if err := c.do("POST", path, map[string]string{"apiToken": apiToken}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) ValidateHostingerAPIToken(organizationID, apiToken string) (map[string]any, error) {
	var out map[string]any
	path := fmt.Sprintf("/my/organizations/%s/credentials/validate-hostinger-api-token", url.PathEscape(organizationID))
	if err := c.do("POST", path, map[string]string{"apiToken": apiToken}, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) ListSentryProjects(organizationID, credentialID string) ([]SentryProjectSummary, error) {
	var out struct {
		Projects []SentryProjectSummary `json:"projects"`
	}
	path := fmt.Sprintf(
		"/my/organizations/%s/credentials/%s/sentry/projects",
		url.PathEscape(organizationID),
		url.PathEscape(credentialID),
	)
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out.Projects, nil
}

func (c *Client) ListServers(organizationID string) ([]OrganizationCredential, error) {
	org, err := c.GetOrganization(organizationID)
	if err != nil {
		return nil, err
	}
	var servers []OrganizationCredential
	for _, cred := range org.Credentials {
		if IsServerCredentialType(cred.Type) {
			servers = append(servers, cred)
		}
	}
	return servers, nil
}

func (c *Client) GetServer(organizationID, credentialID string) (*OrganizationCredential, error) {
	org, err := c.GetOrganization(organizationID)
	if err != nil {
		return nil, err
	}
	for i := range org.Credentials {
		cred := org.Credentials[i]
		if cred.ID == credentialID && IsServerCredentialType(cred.Type) {
			return &cred, nil
		}
	}
	return nil, fmt.Errorf("server %q not found", credentialID)
}

func parseCredentialMutation(raw map[string]json.RawMessage, fallbackID string) (*CredentialMutationResult, error) {
	result := &CredentialMutationResult{}
	if credRaw, ok := raw["credential"]; ok {
		if err := json.Unmarshal(credRaw, &result.Credential); err != nil {
			return nil, err
		}
	} else {
		data, err := json.Marshal(raw)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &result.Credential); err != nil {
			return nil, err
		}
	}
	if syncRaw, ok := raw["sync"]; ok && string(syncRaw) != "null" {
		var sync GitlabSync
		if err := json.Unmarshal(syncRaw, &sync); err == nil {
			result.Sync = &sync
		}
	}
	if result.Credential.ID == "" {
		result.Credential.ID = fallbackID
	}
	return result, nil
}
