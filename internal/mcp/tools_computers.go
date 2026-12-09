package mcp

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

type computerIDInput struct {
	ComputerID string `json:"computerId"`
}

type computerUpdateInput struct {
	ComputerID       string `json:"computerId"`
	DisplayName      string `json:"displayName,omitempty"`
	RemoteDevEnabled *bool  `json:"remoteDevEnabled,omitempty"`
}

type computerDeleteInput struct {
	ComputerID string `json:"computerId"`
	Confirm    bool   `json:"confirm"`
}

func registerComputerTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{Name: "platform_computers_list", Description: "List developer computers."}, handleComputersList)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_computers_get", Description: "Get developer computer details."}, handleComputersGet)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_computers_update", Description: "Update a developer computer."}, handleComputersUpdate)
	mcp.AddTool(server, &mcp.Tool{Name: "platform_computers_delete", Description: "Delete a developer computer. Requires confirm=true."}, handleComputersDelete)
}

func handleComputersList(_ context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	computers, err := client.ListComputers()
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(computers)
}

func handleComputersGet(_ context.Context, _ *mcp.CallToolRequest, in computerIDInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	computer, err := client.GetComputer(in.ComputerID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(computer)
}

func handleComputersUpdate(_ context.Context, _ *mcp.CallToolRequest, in computerUpdateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.ComputerUpdateRequest{RemoteDevEnabled: in.RemoteDevEnabled}
	if in.DisplayName != "" {
		req.DisplayName = &in.DisplayName
	}
	computer, err := client.UpdateComputer(in.ComputerID, req)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(computer)
}

func handleComputersDelete(_ context.Context, _ *mcp.CallToolRequest, in computerDeleteInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "delete computer"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	if err := client.DeleteComputer(in.ComputerID); err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"deleted": true, "computerId": in.ComputerID})
}
