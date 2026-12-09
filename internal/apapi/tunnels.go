package apapi

import (
	"fmt"
	"net/url"
)

type NetworkTunnel struct {
	ID                  string          `json:"id"`
	OrganizationID      string          `json:"organizationId"`
	Slug                string          `json:"slug"`
	Name                string          `json:"name"`
	Description         string          `json:"description,omitempty"`
	Type                string          `json:"type"`
	Mode                string          `json:"mode"`
	SSHKind             string          `json:"sshKind,omitempty"`
	JumpHost            string          `json:"jumpHost,omitempty"`
	JumpPort            string          `json:"jumpPort,omitempty"`
	JumpUser            string          `json:"jumpUser,omitempty"`
	JumpAuthMethod      string          `json:"jumpAuthMethod,omitempty"`
	WGAddress           string          `json:"wgAddress,omitempty"`
	WGEndpoint          string          `json:"wgEndpoint,omitempty"`
	AllowedCidrs        []string        `json:"allowedCidrs,omitempty"`
	Status              string          `json:"status"`
	StatusMessage       string          `json:"statusMessage,omitempty"`
	LastHandshakeAt     string          `json:"lastHandshakeAt,omitempty"`
	AssignedServerCount int             `json:"assignedServerCount"`
	ReverseCommand      string          `json:"reverseCommand,omitempty"`
	GatewayPublicHost   string          `json:"gatewayPublicHost,omitempty"`
	GatewayPublicPort   int             `json:"gatewayPublicPort,omitempty"`
	ReversePrivateKey   string          `json:"reversePrivateKey,omitempty"`
	OpenVPNConfig       string          `json:"openvpnConfig,omitempty"`
	OpenVPNUsername     string          `json:"openvpnUsername,omitempty"`
	HasOpenVPNPassword  bool            `json:"hasOpenvpnPassword,omitempty"`
	OpenVPNSummary      *OpenVPNSummary `json:"openvpnSummary,omitempty"`
	WireGuardConfig     string          `json:"wireguardConfig,omitempty"`
	HasJumpPrivateKey   bool            `json:"hasJumpPrivateKey,omitempty"`
	HasJumpPassword     bool            `json:"hasJumpPassword,omitempty"`
	CreatedAt           string          `json:"createdAt,omitempty"`
	UpdatedAt           string          `json:"updatedAt,omitempty"`
}

type OpenVPNRemote struct {
	Host string `json:"host"`
	Port string `json:"port"`
}

type OpenVPNSummary struct {
	Remotes            []OpenVPNRemote `json:"remotes,omitempty"`
	Proto              string          `json:"proto,omitempty"`
	Cipher             string          `json:"cipher,omitempty"`
	DataCiphers        string          `json:"dataCiphers,omitempty"`
	HasAuthUserPass    bool            `json:"hasAuthUserPass,omitempty"`
	HasCertificates    bool            `json:"hasCertificates,omitempty"`
	WindowsOnlyOptions []string        `json:"windowsOnlyOptions,omitempty"`
}

type NetworkTunnelCreateRequest struct {
	Slug          string            `json:"slug"`
	Name          string            `json:"name"`
	Description   string            `json:"description,omitempty"`
	Type          string            `json:"type"`
	Mode          string            `json:"mode,omitempty"`
	Configuration map[string]string `json:"configuration,omitempty"`
}

type NetworkTunnelUpdateRequest struct {
	Name          *string           `json:"name,omitempty"`
	Description   *string           `json:"description,omitempty"`
	Configuration map[string]string `json:"configuration,omitempty"`
}

type NetworkTunnelTestResult struct {
	Tunnel  NetworkTunnel `json:"tunnel"`
	OK      bool          `json:"ok"`
	Message string        `json:"message,omitempty"`
}

func (c *Client) ListNetworkTunnels(organizationID string) ([]NetworkTunnel, error) {
	var out struct {
		Tunnels []NetworkTunnel `json:"tunnels"`
	}
	path := fmt.Sprintf("/my/organizations/%s/tunnels", url.PathEscape(organizationID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out.Tunnels, nil
}

func (c *Client) GetNetworkTunnel(organizationID, tunnelID string, includeReverseKey bool) (*NetworkTunnel, error) {
	var out struct {
		Tunnel NetworkTunnel `json:"tunnel"`
	}
	path := fmt.Sprintf(
		"/my/organizations/%s/tunnels/%s",
		url.PathEscape(organizationID),
		url.PathEscape(tunnelID),
	)
	if includeReverseKey {
		path += "?includeReverseKey=1"
	}
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out.Tunnel, nil
}

func (c *Client) CreateNetworkTunnel(organizationID string, req NetworkTunnelCreateRequest) (*NetworkTunnel, error) {
	var out struct {
		Tunnel NetworkTunnel `json:"tunnel"`
	}
	path := fmt.Sprintf("/my/organizations/%s/tunnels", url.PathEscape(organizationID))
	if err := c.do("POST", path, req, &out); err != nil {
		return nil, err
	}
	return &out.Tunnel, nil
}

func (c *Client) UpdateNetworkTunnel(organizationID, tunnelID string, req NetworkTunnelUpdateRequest) (*NetworkTunnel, error) {
	var out struct {
		Tunnel NetworkTunnel `json:"tunnel"`
	}
	path := fmt.Sprintf(
		"/my/organizations/%s/tunnels/%s",
		url.PathEscape(organizationID),
		url.PathEscape(tunnelID),
	)
	if err := c.do("PATCH", path, req, &out); err != nil {
		return nil, err
	}
	return &out.Tunnel, nil
}

func (c *Client) TestNetworkTunnel(organizationID, tunnelID, destHost string, destPort int) (*NetworkTunnelTestResult, error) {
	var out NetworkTunnelTestResult
	path := fmt.Sprintf(
		"/my/organizations/%s/tunnels/%s/test",
		url.PathEscape(organizationID),
		url.PathEscape(tunnelID),
	)
	body := map[string]any{}
	if destHost != "" {
		body["destHost"] = destHost
		if destPort > 0 {
			body["destPort"] = destPort
		}
	}
	if err := c.do("POST", path, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ReconnectNetworkTunnel(organizationID, tunnelID string) (*NetworkTunnel, error) {
	var out struct {
		Tunnel NetworkTunnel `json:"tunnel"`
	}
	path := fmt.Sprintf(
		"/my/organizations/%s/tunnels/%s/reconnect",
		url.PathEscape(organizationID),
		url.PathEscape(tunnelID),
	)
	if err := c.do("POST", path, map[string]any{}, &out); err != nil {
		return nil, err
	}
	return &out.Tunnel, nil
}

func (c *Client) DeleteNetworkTunnel(organizationID, tunnelID string) error {
	path := fmt.Sprintf(
		"/my/organizations/%s/tunnels/%s",
		url.PathEscape(organizationID),
		url.PathEscape(tunnelID),
	)
	var out map[string]any
	return c.do("DELETE", path, nil, &out)
}
