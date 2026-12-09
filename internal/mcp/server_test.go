package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestToolError(t *testing.T) {
	result, _, err := toolError(errors.New("not logged in"))
	if err != nil {
		t.Fatalf("toolError should not return handler error: %v", err)
	}
	if result == nil || !result.IsError {
		t.Fatal("expected error result")
	}
	if len(result.Content) == 0 {
		t.Fatal("expected content")
	}
}

func TestToolSuccess(t *testing.T) {
	result, out, err := toolSuccess(map[string]string{"ok": "true"})
	if err != nil {
		t.Fatalf("toolSuccess: %v", err)
	}
	if result == nil || result.IsError {
		t.Fatal("expected success result")
	}
	if out == nil {
		t.Fatal("expected output payload")
	}
}

func TestRegisterIncludesImportLocal(t *testing.T) {
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "mainpath", Version: "test"}, nil)
	registerTools(server)

	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, t1, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	clientSession, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })

	listed, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	found := false
	for listed != nil {
		for _, tool := range listed.Tools {
			if tool.Name == "platform_projects_import_local" {
				found = true
			}
		}
		if listed.NextCursor == "" {
			break
		}
		listed, err = clientSession.ListTools(ctx, &mcp.ListToolsParams{Cursor: listed.NextCursor})
		if err != nil {
			t.Fatalf("ListTools page: %v", err)
		}
	}
	if !found {
		t.Fatal("platform_projects_import_local is not registered")
	}
}

func TestRegisterIncludesTunnelsList(t *testing.T) {
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "mainpath", Version: "test"}, nil)
	registerTools(server)

	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, t1, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	clientSession, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })

	listed, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	found := map[string]bool{}
	for listed != nil {
		for _, tool := range listed.Tools {
			found[tool.Name] = true
		}
		if listed.NextCursor == "" {
			break
		}
		listed, err = clientSession.ListTools(ctx, &mcp.ListToolsParams{Cursor: listed.NextCursor})
		if err != nil {
			t.Fatalf("ListTools page: %v", err)
		}
	}
	for _, name := range []string{
		"platform_tunnels_list",
		"platform_tunnels_get",
		"platform_tunnels_create",
		"platform_tunnels_update",
		"platform_tunnels_delete",
		"platform_tunnels_test",
		"platform_tunnels_reconnect",
		"platform_pipelines_list",
		"platform_pipelines_get",
		"platform_pipelines_wait",
		"platform_pipelines_job_log",
		"platform_agent_report",
		"platform_projects_export_email",
	} {
		if !found[name] {
			t.Fatalf("%s is not registered", name)
		}
	}
}

func TestTunnelsTestSchemaIncludesDestHost(t *testing.T) {
	ctx := context.Background()
	server := mcp.NewServer(&mcp.Implementation{Name: "mainpath", Version: "test"}, nil)
	registerTools(server)

	t1, t2 := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, t1, nil)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	clientSession, err := client.Connect(ctx, t2, nil)
	if err != nil {
		t.Fatalf("client connect: %v", err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })

	listed, err := clientSession.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for listed != nil {
		for _, tool := range listed.Tools {
			if tool.Name != "platform_tunnels_test" {
				continue
			}
			raw, err := json.Marshal(tool.InputSchema)
			if err != nil {
				t.Fatalf("marshal schema: %v", err)
			}
			if !strings.Contains(string(raw), "destHost") {
				t.Fatalf("platform_tunnels_test schema missing destHost: %s", raw)
			}
			if !strings.Contains(string(raw), "destPort") {
				t.Fatalf("platform_tunnels_test schema missing destPort: %s", raw)
			}
			return
		}
		if listed.NextCursor == "" {
			break
		}
		listed, err = clientSession.ListTools(ctx, &mcp.ListToolsParams{Cursor: listed.NextCursor})
		if err != nil {
			t.Fatalf("ListTools page: %v", err)
		}
	}
	t.Fatal("platform_tunnels_test not found")
}
