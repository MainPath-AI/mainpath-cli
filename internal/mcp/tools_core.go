package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func registerCoreTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_whoami",
		Description: "Show the current MainPath user, organization context, and system-admin flag.",
	}, handleWhoami)
}

func handleWhoami(_ context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	profile, err := auth.GetMe(client.Credentials())
	if err != nil {
		return toolError(err)
	}
	account, err := client.GetAccountProfile()
	isAdmin := false
	if err == nil && account != nil {
		isAdmin = account.IsSystemAdmin
	}
	payload := map[string]any{
		"user": profile,
		"organization": map[string]string{
			"id":   client.Credentials().OrganizationID,
			"slug": client.Credentials().OrganizationSlug,
		},
		"backendUrl":    client.Credentials().BackendURL,
		"isSystemAdmin": isAdmin,
	}
	return toolSuccess(payload)
}
