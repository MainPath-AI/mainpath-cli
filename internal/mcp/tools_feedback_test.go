//go:build !windows

package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestFeedbackProfileToolsRequireExplicitOperatorOptIn(t *testing.T) {
	for _, tt := range []struct {
		name  string
		scope FeedbackScope
		want  bool
	}{
		{name: "ordinary", scope: FeedbackScope{Instance: "review", Only: true}},
		{name: "legacy", scope: FeedbackScope{Instance: "review", LegacyAgent: "agent", Only: true, UserAdmin: true}},
		{name: "admin", scope: FeedbackScope{Instance: "review", Only: true, UserAdmin: true}, want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			client := connectFeedbackTestClient(t, tt.scope)
			listed, err := client.ListTools(t.Context(), nil)
			if err != nil {
				t.Fatal(err)
			}
			registered := make(map[string]*mcp.Tool)
			for _, tool := range listed.Tools {
				registered[tool.Name] = tool
			}
			for _, tool := range []string{"feedback_list", "feedback_get", "feedback_screenshot", "feedback_set_status", "feedback_reply"} {
				if registered[tool] == nil {
					t.Errorf("ordinary tool %s is missing", tool)
				}
			}
			for _, tool := range []string{"feedback_user_get", "feedback_user_update"} {
				if (registered[tool] != nil) != tt.want {
					t.Errorf("%s registered = %v, want %v", tool, registered[tool] != nil, tt.want)
				}
			}
		})
	}
}

func TestFeedbackProfileToolsUseResolvedProject(t *testing.T) {
	bin := t.TempDir()
	const docker = `#!/bin/sh
case "$*" in
  'container inspect mainpath-feedback-review')
    echo '[{"ID":"review-id","Config":{"Labels":{"ai.mainpath.feedback.instance":"review"}},"State":{"Running":true}}]'
    ;;
  'exec -i review-id node /app/docker/all-in-one/operator.mjs')
    input=$(cat)
    if [ "$input" = '{"action":"scope"}' ]; then
      echo '{"projectId":"selected"}'
    else
      printf '%s\n' "$input"
    fi
    ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(docker), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	client := connectFeedbackTestClient(t, FeedbackScope{Instance: "review", Only: true, UserAdmin: true})
	for _, tt := range []struct {
		tool   string
		action string
		args   map[string]any
	}{
		{tool: "feedback_user_get", action: "get-profile", args: map[string]any{"email": "reviewer@example.test"}},
		{tool: "feedback_user_update", action: "update-profile", args: map[string]any{"email": "reviewer@example.test", "name": "Robin"}},
	} {
		result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: tt.tool, Arguments: tt.args})
		if err != nil || result.IsError {
			t.Fatalf("%s result = %#v, error = %v", tt.tool, result, err)
		}
		var got map[string]string
		if err := json.Unmarshal([]byte(result.Content[0].(*mcp.TextContent).Text), &got); err != nil {
			t.Fatal(err)
		}
		if got["projectId"] != "selected" || got["action"] != tt.action || got["email"] != tt.args["email"] {
			t.Errorf("%s operator request = %v", tt.tool, got)
		}
		if tt.tool == "feedback_user_update" && got["name"] != "Robin" {
			t.Errorf("update omitted the name: %v", got)
		}
	}
	result, err := client.CallTool(t.Context(), &mcp.CallToolParams{Name: "feedback_user_update", Arguments: map[string]any{
		"email": "reviewer@example.test", "avatar": "/local/photo.png",
	}})
	if err != nil || !result.IsError || !strings.Contains(result.Content[0].(*mcp.TextContent).Text, "Base64") {
		t.Fatalf("file path result = %#v, error = %v", result, err)
	}
}

func connectFeedbackTestClient(t *testing.T, scope FeedbackScope) *mcp.ClientSession {
	t.Helper()
	server := mcp.NewServer(&mcp.Implementation{Name: "mainpath", Version: "test"}, nil)
	registerFeedbackTools(server, scope)
	ctx := context.Background()
	serverTransport, clientTransport := mcp.NewInMemoryTransports()
	serverSession, err := server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })
	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "test"}, nil)
	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = session.Close() })
	return session
}
