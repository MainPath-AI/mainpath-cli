package apapi

import (
	"fmt"
	"net/url"
	"strings"
)

func (c *Client) GetCompliancePack(locale string) (map[string]any, error) {
	query := ""
	if locale = strings.TrimSpace(locale); locale != "" {
		query = "?locale=" + url.QueryEscape(locale)
	}
	var out map[string]any
	if err := c.do("GET", "/platform/compliance"+query, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) GetOrganizationCompliance(organizationID, locale string) (map[string]any, error) {
	query := ""
	if locale = strings.TrimSpace(locale); locale != "" {
		query = "?locale=" + url.QueryEscape(locale)
	}
	path := fmt.Sprintf(
		"/my/organizations/%s/compliance%s",
		url.PathEscape(organizationID),
		query,
	)
	var out map[string]any
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}
