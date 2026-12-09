package apapi

import (
	"encoding/json"
	"fmt"
	"net/url"
)

type OrganizationMutationResult struct {
	Organization Organization `json:"organization"`
	Sync         *GitlabSync  `json:"-"`
}

func (c *Client) ListOrganizations() ([]Organization, error) {
	var out []Organization
	if err := c.do("GET", "/my/organizations", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) GetOrganization(organizationID string) (*Organization, error) {
	var out Organization
	path := fmt.Sprintf("/my/organizations/%s", url.PathEscape(organizationID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) CreateOrganization(req OrganizationCreateRequest) (*OrganizationMutationResult, error) {
	var raw map[string]json.RawMessage
	if err := c.do("POST", "/my/organizations/create-organization", req, &raw); err != nil {
		return nil, err
	}
	return parseOrganizationMutation(raw, "")
}

func (c *Client) UpdateOrganization(organizationID string, req OrganizationUpdateRequest) (*OrganizationMutationResult, error) {
	var raw map[string]json.RawMessage
	path := fmt.Sprintf("/my/organizations/%s/update-organization", url.PathEscape(organizationID))
	if err := c.do("PATCH", path, req, &raw); err != nil {
		return nil, err
	}
	return parseOrganizationMutation(raw, organizationID)
}

func parseOrganizationMutation(raw map[string]json.RawMessage, fallbackID string) (*OrganizationMutationResult, error) {
	result := &OrganizationMutationResult{}
	if orgRaw, ok := raw["organization"]; ok {
		if err := json.Unmarshal(orgRaw, &result.Organization); err != nil {
			return nil, err
		}
	} else {
		data, err := json.Marshal(raw)
		if err != nil {
			return nil, err
		}
		if err := json.Unmarshal(data, &result.Organization); err != nil {
			return nil, err
		}
	}
	if syncRaw, ok := raw["sync"]; ok && string(syncRaw) != "null" {
		var sync GitlabSync
		if err := json.Unmarshal(syncRaw, &sync); err == nil {
			result.Sync = &sync
		}
	}
	if result.Organization.ID == "" {
		result.Organization.ID = fallbackID
	}
	return result, nil
}

func (c *Client) DeleteOrganization(organizationID string) (*GitlabSync, error) {
	var out struct {
		Deleted        bool        `json:"deleted"`
		OrganizationID string      `json:"organizationId"`
		Sync           *GitlabSync `json:"sync"`
	}
	path := fmt.Sprintf("/my/organizations/%s/delete-organization", url.PathEscape(organizationID))
	if err := c.do("DELETE", path, nil, &out); err != nil {
		return nil, err
	}
	return out.Sync, nil
}

func (c *Client) CreateInvitation(organizationID string, req InvitationCreateRequest) (*OrganizationInvitation, error) {
	var out OrganizationInvitation
	path := fmt.Sprintf("/my/organizations/%s/invitations/create-invitation", url.PathEscape(organizationID))
	if err := c.do("POST", path, req, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) RevokeInvitation(organizationID, invitationID string) error {
	path := fmt.Sprintf(
		"/my/organizations/%s/invitations/%s/revoke-invitation",
		url.PathEscape(organizationID),
		url.PathEscape(invitationID),
	)
	return c.do("DELETE", path, nil, nil)
}

func (c *Client) UpdateInvitationRole(organizationID, invitationID string, req RoleUpdateRequest) error {
	path := fmt.Sprintf(
		"/my/organizations/%s/invitations/%s/update-role",
		url.PathEscape(organizationID),
		url.PathEscape(invitationID),
	)
	return c.do("PATCH", path, req, nil)
}

func (c *Client) UpdateMemberRole(organizationID, membershipID string, req RoleUpdateRequest) error {
	path := fmt.Sprintf(
		"/my/organizations/%s/members/%s/update-role",
		url.PathEscape(organizationID),
		url.PathEscape(membershipID),
	)
	return c.do("PATCH", path, req, nil)
}

func (c *Client) RemoveMember(organizationID, membershipID string) error {
	path := fmt.Sprintf(
		"/my/organizations/%s/members/%s/remove-member",
		url.PathEscape(organizationID),
		url.PathEscape(membershipID),
	)
	return c.do("DELETE", path, nil, nil)
}
