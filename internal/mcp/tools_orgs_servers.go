package mcp

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

type orgIDInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
}

type orgCreateInput struct {
	Name        string `json:"name"`
	Slug        string `json:"slug,omitempty"`
	Description string `json:"description,omitempty"`
}

type orgUpdateInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	Name           string `json:"name,omitempty"`
	Description    string `json:"description,omitempty"`
}

type orgDeleteInput struct {
	OrganizationID string `json:"organizationId"`
	Confirm        bool   `json:"confirm"`
}

type inviteInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	Email          string `json:"email"`
	Role           string `json:"role,omitempty"`
}

type memberUpdateInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	MembershipID   string `json:"membershipId"`
	Role           string `json:"role"`
}

type memberRemoveInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	MembershipID   string `json:"membershipId"`
	Confirm        bool   `json:"confirm"`
}

type inviteRevokeInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	InvitationID   string `json:"invitationId"`
}

type serverCreateInput struct {
	OrganizationID string            `json:"organizationId,omitempty"`
	Type           string            `json:"type" jsonschema:"one of: ssh, hetzner_server, managed_hetzner_server, hostinger_server"`
	Slug           string            `json:"slug"`
	Name           string            `json:"name"`
	Description    string            `json:"description,omitempty"`
	Configuration  map[string]string `json:"configuration,omitempty"`
}

type serverUpdateInput struct {
	OrganizationID string            `json:"organizationId,omitempty"`
	ServerID       string            `json:"serverId"`
	Name           string            `json:"name,omitempty"`
	Description    string            `json:"description,omitempty"`
	Configuration  map[string]string `json:"configuration,omitempty"`
}

type serverDeleteInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	ServerID       string `json:"serverId"`
	Confirm        bool   `json:"confirm"`
}

type serverIDInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	ServerID       string `json:"serverId"`
}

type serverMonitoringSetInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	ServerID       string `json:"serverId"`
	Enabled        bool   `json:"enabled"`
}

type serverFirewallSetInput struct {
	OrganizationID string   `json:"organizationId,omitempty"`
	ServerID       string   `json:"serverId"`
	Enabled        bool     `json:"enabled"`
	AllowedCidrs   []string `json:"allowedCidrs,omitempty"`
}

type credentialCreateInput struct {
	OrganizationID string            `json:"organizationId,omitempty"`
	Type           string            `json:"type" jsonschema:"webspace, smtp, app_store, play_store, hetzner_cloud, hostinger_api, …"`
	Slug           string            `json:"slug"`
	Name           string            `json:"name"`
	Description    string            `json:"description,omitempty"`
	Configuration  map[string]string `json:"configuration,omitempty"`
}

type sentryProjectsInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	CredentialID   string `json:"credentialId"`
}

type tunnelIDInput struct {
	OrganizationID    string `json:"organizationId,omitempty"`
	TunnelID          string `json:"tunnelId"`
	IncludeReverseKey bool   `json:"includeReverseKey,omitempty"`
}

type tunnelTestInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	TunnelID       string `json:"tunnelId"`
	DestHost       string `json:"destHost,omitempty" jsonschema:"optional internal host to probe through the tunnel, e.g. 192.168.14.204"`
	DestPort       int    `json:"destPort,omitempty" jsonschema:"optional port for destHost, default 22"`
}

type tunnelCreateInput struct {
	OrganizationID string            `json:"organizationId,omitempty"`
	Type           string            `json:"type" jsonschema:"one of: ssh, wireguard, openvpn"`
	Slug           string            `json:"slug"`
	Name           string            `json:"name"`
	Description    string            `json:"description,omitempty"`
	Mode           string            `json:"mode,omitempty" jsonschema:"platform_client (default) or peer_initiated"`
	Configuration  map[string]string `json:"configuration,omitempty"`
}

type tunnelUpdateInput struct {
	OrganizationID string            `json:"organizationId,omitempty"`
	TunnelID       string            `json:"tunnelId"`
	Name           string            `json:"name,omitempty"`
	Description    string            `json:"description,omitempty"`
	Configuration  map[string]string `json:"configuration,omitempty"`
}

type tunnelDeleteInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	TunnelID       string `json:"tunnelId"`
	Confirm        bool   `json:"confirm"`
}

func registerOrganizationTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_list", Description: "List organizations for the current user."}, handleOrgsList)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_get", Description: "Get organization details including credentials and members."}, handleOrgsGet)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_create", Description: "Create an organization."}, handleOrgsCreate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_update", Description: "Update an organization."}, handleOrgsUpdate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_delete", Description: "Delete an organization. Requires confirm=true."}, handleOrgsDelete)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_invite", Description: "Invite a user to an organization."}, handleOrgsInvite)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_revoke_invite", Description: "Revoke an invitation."}, handleOrgsRevokeInvite)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_update_member", Description: "Update a member role."}, handleOrgsUpdateMember)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_organizations_remove_member", Description: "Remove a member. Requires confirm=true."}, handleOrgsRemoveMember)
}

func registerServerTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_list", Description: "List servers (SSH/Hetzner/managed/Hostinger) in an organization."}, handleServersList)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_get", Description: "Get server details."}, handleServersGet)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_create", Description: "Create a server. configuration keys depend on type (e.g. sshHost/sshUser, managedServerTier). Optional configuration.tunnelId assigns a network tunnel (UUID) or none to clear."}, handleServersCreate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_update", Description: "Update a server. configuration.beszelCredentialId selects a custom Beszel hub (empty/omit = platform-managed, recommended)."}, handleServersUpdate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_delete", Description: "Delete a server. Requires confirm=true."}, handleServersDelete)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_monitoring", Description: "Get server monitoring stats."}, handleServersMonitoring)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_set_monitoring", Description: "Enable or disable automatic Beszel monitoring for a server (enabled=true/false)."}, handleServersSetMonitoring)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_servers_set_firewall", Description: "Enable or disable the optional SSH firewall for a server (enabled=true/false). HTTP/HTTPS stay public. Pass allowedCidrs for extra source IPs; platform and GitLab-runner CIDRs are always allowed."}, handleServersSetFirewall)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_tunnels_list", Description: "List organization network tunnels (SSH jump, reverse SSH, WireGuard, OpenVPN). Secrets are never returned."}, handleTunnelsList)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_tunnels_get", Description: "Get a network tunnel. Admins receive stored OpenVPN/WireGuard configs and usernames. Passwords and jump keys stay write-only. Set includeReverseKey=true to include the reverse-SSH client private key (shown once; treat as secret)."}, handleTunnelsGet)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_tunnels_create", Description: "Create a network tunnel (max 5 per organization). type=ssh|wireguard|openvpn. SSH jump: sshKind=jump|local_forward plus jumpHost, jumpPort, jumpUser, jumpAuthMethod, jumpPrivateKey or jumpPassword. Reverse SSH: sshKind=reverse (mode becomes peer_initiated). WireGuard: wireguardConfig. OpenVPN: openvpnConfig, optional openvpnUsername/openvpnPassword. Assign to a server with configuration.tunnelId. Secrets are write-only."}, handleTunnelsCreate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_tunnels_update", Description: "Update a network tunnel name, description, or replace configuration/secrets. Secrets are write-only."}, handleTunnelsUpdate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_tunnels_delete", Description: "Delete a network tunnel. Requires confirm=true. Assigned servers lose this hop."}, handleTunnelsDelete)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_tunnels_test", Description: "Bring a network tunnel up and test the gateway hop. Optional destHost/destPort probe an internal SSH target through the tunnel (for example 192.168.14.204:22)."}, handleTunnelsTest)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_tunnels_reconnect", Description: "Reconnect a network tunnel."}, handleTunnelsReconnect)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_credentials_create", Description: "Create a non-server credential (webspace, smtp, app_store, play_store, github, gitlab, beszel, hetzner_cloud, hostinger_api, …). Git: type=github or gitlab with authToken (PAT) or OAuth tokens; GitHub/GitLab live under Connections category Git. Custom Beszel hub: type=beszel with hubUrl plus apiKey or email/password. Homepage FTP/SFTP uses type=webspace with ftpHost, ftpUser, ftpProtocol, ftpPort, ftpRemotePath, ftpAuthMethod, and ftpPassword or ftpPrivateKey. Do not use platform_servers_create for webspace."}, handleCredentialsCreate)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_credentials_sentry_projects",
		Description: "List Sentry projects for a Sentry credential. Use the slug with repositories[].sentryProjectSlug and sentryUseExistingProject=true to attach an existing project, or omit the slug (sentryUseExistingProject=false) to auto-create via tenant IaC.",
	}, handleCredentialsSentryProjects)
}

func handleOrgsList(_ context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	orgs, err := client.ListOrganizations()
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(orgs)
}

func handleOrgsGet(_ context.Context, _ *mcp.CallToolRequest, in orgIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	org, err := client.GetOrganization(currentOrgID(client, in.OrganizationID))
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(org)
}

func handleOrgsCreate(_ context.Context, _ *mcp.CallToolRequest, in orgCreateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.OrganizationCreateRequest{Name: in.Name}
	setOptStr(&req.Slug, in.Slug)
	setOptStr(&req.Description, in.Description)
	result, err := client.CreateOrganization(req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectOrganization, result.Organization.ID, result.Organization.Name, provisioning.PhaseCreating, result.Sync)
	return toolSuccess(map[string]any{"organization": result.Organization, "provisioning": status})
}

func handleOrgsUpdate(_ context.Context, _ *mcp.CallToolRequest, in orgUpdateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.OrganizationUpdateRequest{}
	setOptStr(&req.Name, in.Name)
	setOptStr(&req.Description, in.Description)
	result, err := client.UpdateOrganization(currentOrgID(client, in.OrganizationID), req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectOrganization, result.Organization.ID, result.Organization.Name, provisioning.PhaseUpdating, result.Sync)
	return toolSuccess(map[string]any{"organization": result.Organization, "provisioning": status})
}

func handleOrgsDelete(_ context.Context, _ *mcp.CallToolRequest, in orgDeleteInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "delete organization"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	sync, err := client.DeleteOrganization(in.OrganizationID)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectOrganization, in.OrganizationID, "", provisioning.PhaseDeleting, sync)
	return toolSuccess(map[string]any{"deleted": true, "organizationId": in.OrganizationID, "provisioning": status})
}

func handleOrgsInvite(_ context.Context, _ *mcp.CallToolRequest, in inviteInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.InvitationCreateRequest{Email: in.Email}
	setOptStr(&req.Role, in.Role)
	inv, err := client.CreateInvitation(currentOrgID(client, in.OrganizationID), req)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(inv)
}

func handleOrgsRevokeInvite(_ context.Context, _ *mcp.CallToolRequest, in inviteRevokeInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	if err := client.RevokeInvitation(currentOrgID(client, in.OrganizationID), in.InvitationID); err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"revoked": true, "invitationId": in.InvitationID})
}

func handleOrgsUpdateMember(_ context.Context, _ *mcp.CallToolRequest, in memberUpdateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	if err := client.UpdateMemberRole(currentOrgID(client, in.OrganizationID), in.MembershipID, apapi.RoleUpdateRequest{Role: in.Role}); err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"updated": true, "membershipId": in.MembershipID, "role": in.Role})
}

func handleOrgsRemoveMember(_ context.Context, _ *mcp.CallToolRequest, in memberRemoveInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "remove member"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	if err := client.RemoveMember(currentOrgID(client, in.OrganizationID), in.MembershipID); err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"removed": true, "membershipId": in.MembershipID})
}

func handleServersList(_ context.Context, _ *mcp.CallToolRequest, in orgIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	servers, err := client.ListServers(currentOrgID(client, in.OrganizationID))
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(servers)
}

func handleServersGet(_ context.Context, _ *mcp.CallToolRequest, in serverIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	server, err := client.GetServer(currentOrgID(client, in.OrganizationID), in.ServerID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(server)
}

func handleServersCreate(_ context.Context, _ *mcp.CallToolRequest, in serverCreateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	if !apapi.IsServerCredentialType(in.Type) {
		return toolError(fmt.Errorf("unsupported server type %q", in.Type))
	}
	req := apapi.CredentialCreateRequest{
		Type:          in.Type,
		Slug:          in.Slug,
		Name:          in.Name,
		Configuration: in.Configuration,
	}
	setOptStr(&req.Description, in.Description)
	if req.Configuration == nil {
		req.Configuration = map[string]string{}
	}
	result, err := client.CreateCredential(currentOrgID(client, in.OrganizationID), req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseCreating, result.Sync)
	return toolSuccess(map[string]any{"server": result.Credential, "provisioning": status})
}

func handleServersUpdate(_ context.Context, _ *mcp.CallToolRequest, in serverUpdateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.CredentialUpdateRequest{Configuration: in.Configuration}
	setOptStr(&req.Name, in.Name)
	setOptStr(&req.Description, in.Description)
	result, err := client.UpdateCredential(currentOrgID(client, in.OrganizationID), in.ServerID, req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
	return toolSuccess(map[string]any{"server": result.Credential, "provisioning": status})
}

func handleServersDelete(_ context.Context, _ *mcp.CallToolRequest, in serverDeleteInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "delete server"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	sync, err := client.DeleteCredential(currentOrgID(client, in.OrganizationID), in.ServerID)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectServer, in.ServerID, "", provisioning.PhaseDeleting, sync)
	return toolSuccess(map[string]any{"deleted": true, "serverId": in.ServerID, "provisioning": status})
}

func handleServersMonitoring(_ context.Context, _ *mcp.CallToolRequest, in serverIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	stats, err := client.GetCredentialMonitoringStats(currentOrgID(client, in.OrganizationID), in.ServerID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(stats)
}

func handleServersSetMonitoring(_ context.Context, _ *mcp.CallToolRequest, in serverMonitoringSetInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	result, err := client.SetCredentialMonitoring(currentOrgID(client, in.OrganizationID), in.ServerID, in.Enabled)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
	return toolSuccess(map[string]any{
		"server":       result.Credential,
		"enabled":      in.Enabled,
		"provisioning": status,
	})
}

func handleServersSetFirewall(_ context.Context, _ *mcp.CallToolRequest, in serverFirewallSetInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	var cidrs *[]string
	if in.AllowedCidrs != nil {
		cidrs = &in.AllowedCidrs
	}
	result, err := client.SetCredentialFirewall(currentOrgID(client, in.OrganizationID), in.ServerID, in.Enabled, cidrs)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
	return toolSuccess(map[string]any{
		"server":       result.Credential,
		"enabled":      in.Enabled,
		"provisioning": status,
	})
}

func handleCredentialsCreate(_ context.Context, _ *mcp.CallToolRequest, in credentialCreateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	if apapi.IsServerCredentialType(in.Type) {
		return toolError(fmt.Errorf("use platform_servers_create for server types"))
	}
	req := apapi.CredentialCreateRequest{
		Type:          in.Type,
		Slug:          in.Slug,
		Name:          in.Name,
		Configuration: in.Configuration,
	}
	setOptStr(&req.Description, in.Description)
	if req.Configuration == nil {
		req.Configuration = map[string]string{}
	}
	result, err := client.CreateCredential(currentOrgID(client, in.OrganizationID), req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseCreating, result.Sync)
	return toolSuccess(map[string]any{"credential": result.Credential, "provisioning": status})
}

func handleCredentialsSentryProjects(_ context.Context, _ *mcp.CallToolRequest, in sentryProjectsInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	projects, err := client.ListSentryProjects(currentOrgID(client, in.OrganizationID), in.CredentialID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"projects": projects})
}

func handleTunnelsList(_ context.Context, _ *mcp.CallToolRequest, in orgIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	tunnels, err := client.ListNetworkTunnels(currentOrgID(client, in.OrganizationID))
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"tunnels": tunnels})
}

func handleTunnelsGet(_ context.Context, _ *mcp.CallToolRequest, in tunnelIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	tunnel, err := client.GetNetworkTunnel(currentOrgID(client, in.OrganizationID), in.TunnelID, in.IncludeReverseKey)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"tunnel": tunnel})
}

func handleTunnelsCreate(_ context.Context, _ *mcp.CallToolRequest, in tunnelCreateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.NetworkTunnelCreateRequest{
		Type:          in.Type,
		Slug:          in.Slug,
		Name:          in.Name,
		Mode:          in.Mode,
		Configuration: in.Configuration,
	}
	if in.Description != "" {
		req.Description = in.Description
	}
	if req.Configuration == nil {
		req.Configuration = map[string]string{}
	}
	tunnel, err := client.CreateNetworkTunnel(currentOrgID(client, in.OrganizationID), req)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"tunnel": tunnel})
}

func handleTunnelsUpdate(_ context.Context, _ *mcp.CallToolRequest, in tunnelUpdateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.NetworkTunnelUpdateRequest{Configuration: in.Configuration}
	setOptStr(&req.Name, in.Name)
	setOptStr(&req.Description, in.Description)
	tunnel, err := client.UpdateNetworkTunnel(currentOrgID(client, in.OrganizationID), in.TunnelID, req)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"tunnel": tunnel})
}

func handleTunnelsDelete(_ context.Context, _ *mcp.CallToolRequest, in tunnelDeleteInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "delete tunnel"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	if err := client.DeleteNetworkTunnel(currentOrgID(client, in.OrganizationID), in.TunnelID); err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"deleted": true, "tunnelId": in.TunnelID})
}

func handleTunnelsTest(_ context.Context, _ *mcp.CallToolRequest, in tunnelTestInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	result, err := client.TestNetworkTunnel(currentOrgID(client, in.OrganizationID), in.TunnelID, in.DestHost, in.DestPort)
	if err != nil {
		return toolError(err)
	}
	message := result.Message
	if message == "" {
		message = result.Tunnel.StatusMessage
	}
	return toolSuccess(map[string]any{"tunnel": result.Tunnel, "ok": result.OK, "message": message})
}

func handleTunnelsReconnect(_ context.Context, _ *mcp.CallToolRequest, in tunnelIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	tunnel, err := client.ReconnectNetworkTunnel(currentOrgID(client, in.OrganizationID), in.TunnelID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"tunnel": tunnel})
}
