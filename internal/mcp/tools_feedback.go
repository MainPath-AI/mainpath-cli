package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/feedback"
)

type FeedbackScope struct {
	Instance    string
	Project     string
	LegacyAgent string
	Only        bool
	UserAdmin   bool
}
type feedbackListInput struct {
	Status string `json:"status,omitempty" jsonschema:"open or resolved. Omit for all statuses"`
	After  *int   `json:"after,omitempty" jsonschema:"Return comments numbered after this cursor"`
}
type feedbackCommentInput struct {
	CommentID string `json:"commentId" jsonschema:"Comment UUID returned by feedback_list"`
}
type feedbackStatusInput struct {
	CommentID string `json:"commentId"`
	Status    string `json:"status" jsonschema:"open or resolved"`
}
type feedbackReplyInput struct {
	CommentID  string `json:"commentId"`
	Body       string `json:"body" jsonschema:"Reply to publish on the selected project"`
	AuthorName string `json:"authorName,omitempty" jsonschema:"Display name to store on this agent reply"`
}
type feedbackUserInput struct {
	Email string `json:"email" jsonschema:"Email of an existing reviewer with access to this project"`
}

func registerFeedbackTools(server *mcp.Server, scope FeedbackScope) {
	if scope.Instance == "" {
		return
	}
	var projectLock sync.Mutex
	projectID := scope.Project
	resolveProject := func(ctx context.Context) (string, error) {
		projectLock.Lock()
		defer projectLock.Unlock()
		if projectID != "" || scope.LegacyAgent != "" {
			return projectID, nil
		}
		raw, err := feedback.Call(ctx, scope.Instance, map[string]any{"action": "scope"})
		if err != nil {
			return "", err
		}
		var result struct {
			ProjectID string `json:"projectId"`
		}
		if err := json.Unmarshal(raw, &result); err != nil {
			return "", err
		}
		if result.ProjectID == "" {
			return "", errors.New("Feedback did not return a project ID")
		}
		projectID = result.ProjectID
		return projectID, nil
	}
	request := func(ctx context.Context, payload map[string]any) (json.RawMessage, error) {
		id, err := resolveProject(ctx)
		if err != nil {
			return nil, err
		}
		if id != "" {
			payload["projectId"] = id
		}
		if scope.LegacyAgent != "" {
			payload["agent"] = scope.LegacyAgent
		}
		return feedback.Call(ctx, scope.Instance, payload)
	}
	call := func(ctx context.Context, payload map[string]any) (*mcp.CallToolResult, any, error) {
		result, err := request(ctx, payload)
		if err != nil {
			return toolError(err)
		}
		return toolSuccess(result)
	}
	mcp.AddTool(server, &mcp.Tool{Name: "feedback_list", Description: "List comments on the website selected by the operator."}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedbackListInput) (*mcp.CallToolResult, any, error) {
		payload := map[string]any{"action": "list"}
		if in.Status != "" {
			payload["status"] = in.Status
		}
		if in.After != nil {
			payload["after"] = *in.After
		}
		return call(ctx, payload)
	})
	mcp.AddTool(server, &mcp.Tool{Name: "feedback_get", Description: "Read a comment, its highlighted page location and replies."}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedbackCommentInput) (*mcp.CallToolResult, any, error) {
		return call(ctx, map[string]any{"action": "get", "commentId": in.CommentID})
	})
	mcp.AddTool(server, &mcp.Tool{Name: "feedback_screenshot", Description: "View the private screenshot attached to a comment."}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedbackCommentInput) (*mcp.CallToolResult, any, error) {
		raw, err := request(ctx, map[string]any{"action": "screenshot", "commentId": in.CommentID})
		if err != nil {
			return toolError(err)
		}
		var image struct {
			Data     []byte `json:"data"`
			MimeType string `json:"mimeType"`
		}
		if err = json.Unmarshal(raw, &image); err != nil {
			return toolError(err)
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.ImageContent{Data: image.Data, MIMEType: image.MimeType}}}, nil, nil
	})
	mcp.AddTool(server, &mcp.Tool{Name: "feedback_set_status", Description: "Resolve or reopen a comment on the selected website."}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedbackStatusInput) (*mcp.CallToolResult, any, error) {
		return call(ctx, map[string]any{"action": "status", "commentId": in.CommentID, "status": in.Status})
	})
	mcp.AddTool(server, &mcp.Tool{Name: "feedback_reply", Description: "Publish an agent reply visible to reviewers, when the operator requests it."}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedbackReplyInput) (*mcp.CallToolResult, any, error) {
		payload := map[string]any{"action": "reply", "commentId": in.CommentID, "body": in.Body}
		if in.AuthorName != "" {
			payload["authorName"] = in.AuthorName
		}
		return call(ctx, payload)
	})
	if !scope.UserAdmin || scope.LegacyAgent != "" {
		return
	}
	mcp.AddTool(server, &mcp.Tool{Name: "feedback_user_get", Description: "Read a reviewer profile by email within the selected feedback project."}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedbackUserInput) (*mcp.CallToolResult, any, error) {
		return call(ctx, map[string]any{"action": "get-profile", "email": in.Email})
	})
	mcp.AddTool(server, &mcp.Tool{Name: "feedback_user_update", Description: "Update a reviewer profile within the selected feedback project at the operator's request."}, func(ctx context.Context, _ *mcp.CallToolRequest, in feedback.ProfileUpdate) (*mcp.CallToolResult, any, error) {
		payload, err := in.Request()
		if err != nil {
			return toolError(err)
		}
		return call(ctx, payload)
	})
}
