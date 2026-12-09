package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
)

type emptyInput struct{}

func Serve(version string) error {
	return ServeWithFeedback(version, FeedbackScope{})
}

func ServeWithFeedback(version string, scope FeedbackScope) error {
	instructions := ""
	if !scope.Only {
		instructions = "For MainPath platform tools, run `" + cmdname.Run("login") + "` before calling those tools. On Windows the command is mainpath because PowerShell already uses mp. Destructive operations require confirm=true. Setup status/watch never expose internal infrastructure terms. Use platform_projects_import_local to pull existing local code into a new project (detect, create, watch, clone, overlay, auto-commit). Use platform_projects_demo_json for create templates. Use platform_projects_load_tests_start to trigger k6 load tests. Use platform_projects_export_email for an unencrypted project-export ZIP download link (encrypted=false). For customer Sentry, list projects with platform_credentials_sentry_projects and set repositories[].sentryEnabled/sentryCredentialId/sentryProjectSlug/sentryUseExistingProject on create/update. Use platform_tunnels_* for SSH/WireGuard/OpenVPN hops to firewalled servers and assign them with servers configuration.tunnelId. After pushing code, wait for that commit with platform_pipelines_wait. Report unblockable platform issues with platform_agent_report."
	}
	if scope.Instance != "" {
		if instructions != "" {
			instructions += " "
		}
		instructions += fmt.Sprintf("Local feedback uses Docker on this machine for instance %q. Provide an authorName when publishing an agent reply.", scope.Instance)
	}

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "mainpath",
		Version: version,
	}, &mcp.ServerOptions{
		Instructions: instructions,
	})

	if !scope.Only {
		registerTools(server)
	}
	registerFeedbackTools(server, scope)
	return server.Run(context.Background(), &mcp.StdioTransport{})
}

func registerTools(server *mcp.Server) {
	registerCoreTools(server)
	registerWorkspaceTools(server)
	registerProjectTools(server)
	registerProjectLogTools(server)
	registerOrganizationTools(server)
	registerComplianceTools(server)
	registerServerTools(server)
	registerComputerTools(server)
	registerStatusWatchTools(server)
	registerPipelineTools(server)
	registerDeploymentTools(server)
}

func requireClient() (*apapi.Client, error) {
	creds, err := auth.ResolveCommandCredentials()
	if err != nil {
		return nil, err
	}
	return apapi.NewClient(creds), nil
}

func toolSuccess(value any) (*mcp.CallToolResult, any, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return toolError(err)
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, value, nil
}

func toolError(err error) (*mcp.CallToolResult, any, error) {
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}},
	}, nil, nil
}

func ensureMemberships(client *apapi.Client, memberships []apapi.ProjectMembershipAssignment) ([]apapi.ProjectMembershipAssignment, error) {
	if len(memberships) > 0 {
		return memberships, nil
	}
	profile, err := auth.GetMe(client.Credentials())
	if err != nil {
		return nil, err
	}
	return []apapi.ProjectMembershipAssignment{{
		UserID:      profile.ID,
		AccessLevel: "maintainer",
	}}, nil
}

func currentOrgID(client *apapi.Client, override string) string {
	if override != "" {
		return override
	}
	return client.Credentials().OrganizationID
}

func requireConfirm(confirm bool, action string) error {
	if confirm {
		return nil
	}
	return fmt.Errorf("refusing to %s without confirm=true", action)
}
