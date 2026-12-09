package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type complianceLocaleInput struct {
	Locale string `json:"locale,omitempty"`
}

type complianceOrgInput struct {
	OrganizationID string `json:"organizationId,omitempty"`
	Locale         string `json:"locale,omitempty"`
}

func registerComplianceTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_compliance_get_pack",
		Description: "Get the public MainPath compliance pack (AVV/DPA summaries, TOMs, subprocessors, processing locations).",
	}, handleComplianceGetPack)
	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_compliance_get_organization",
		Description: "Get compliance pack plus organization-specific processing summary (hosting, admins, active optional subprocessors).",
	}, handleComplianceGetOrganization)
}

func handleComplianceGetPack(ctx context.Context, _ *mcp.CallToolRequest, input complianceLocaleInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	out, err := client.GetCompliancePack(input.Locale)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(out)
}

func handleComplianceGetOrganization(ctx context.Context, _ *mcp.CallToolRequest, input complianceOrgInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	orgID := currentOrgID(client, input.OrganizationID)
	out, err := client.GetOrganizationCompliance(orgID, input.Locale)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(out)
}
