package screenshot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type mcpClient struct {
	baseURL   string
	token     string
	sessionID string
	id        int
	http      *http.Client
}

type mcpRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int    `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      int             `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func newFigmaMCP() (*mcpClient, error) {
	token := figmaAccessToken()
	if token == "" {
		return nil, fmt.Errorf("kein Figma-Token (FIGMA_ACCESS_TOKEN oder ~/.cursor/mcp.json)")
	}
	c := &mcpClient{
		baseURL: "https://mcp.figma.com/mcp",
		token:   token,
		http:    &http.Client{Timeout: 120 * time.Second},
	}
	if err := c.initialize(); err != nil {
		return nil, err
	}
	return c, nil
}

func figmaAccessToken() string {
	token := strings.TrimSpace(os.Getenv("FIGMA_ACCESS_TOKEN"))
	if token == "" {
		token = strings.TrimSpace(os.Getenv("FIGMA_TOKEN"))
	}
	if token == "" {
		token = figmaTokenFromMCPConfig()
	}
	return token
}

func figmaTokenFromMCPConfig() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	raw, err := os.ReadFile(filepath.Join(home, ".cursor", "mcp.json"))
	if err != nil {
		return ""
	}
	var cfg struct {
		MCPServers map[string]struct {
			Headers map[string]string `json:"headers"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return ""
	}
	auth := cfg.MCPServers["figma"].Headers["Authorization"]
	return strings.TrimSpace(strings.TrimPrefix(auth, "Bearer "))
}

func (c *mcpClient) initialize() error {
	c.id++
	params := map[string]any{
		"protocolVersion": "2025-03-26",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]string{"name": "ap-cli", "version": "1.0"},
	}
	resp, hdrs, err := c.post(mcpRequest{JSONRPC: "2.0", ID: c.id, Method: "initialize", Params: params})
	if err != nil {
		return err
	}
	if sid := hdrs.Get("Mcp-Session-Id"); sid != "" {
		c.sessionID = sid
	}
	if resp.Error != nil {
		return fmt.Errorf("mcp initialize: %s", resp.Error.Message)
	}
	_, _, err = c.post(mcpRequest{JSONRPC: "2.0", Method: "notifications/initialized"})
	return err
}

func (c *mcpClient) callTool(name string, args map[string]any) (json.RawMessage, error) {
	c.id++
	resp, _, err := c.post(mcpRequest{
		JSONRPC: "2.0",
		ID:      c.id,
		Method:  "tools/call",
		Params: map[string]any{
			"name":      name,
			"arguments": args,
		},
	})
	if err != nil {
		return nil, err
	}
	if resp.Error != nil {
		return nil, fmt.Errorf("mcp %s: %s", name, resp.Error.Message)
	}
	return resp.Result, nil
}

func (c *mcpClient) post(req mcpRequest) (mcpResponse, http.Header, error) {
	var parsed mcpResponse
	body, err := json.Marshal(req)
	if err != nil {
		return parsed, nil, err
	}
	httpReq, err := http.NewRequest(http.MethodPost, c.baseURL, bytes.NewReader(body))
	if err != nil {
		return parsed, nil, err
	}
	httpReq.Header.Set("Authorization", "Bearer "+c.token)
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json, text/event-stream")
	if c.sessionID != "" {
		httpReq.Header.Set("Mcp-Session-Id", c.sessionID)
	}
	httpResp, err := c.http.Do(httpReq)
	if err != nil {
		return parsed, nil, err
	}
	defer httpResp.Body.Close()
	raw, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return parsed, httpResp.Header, err
	}
	if httpResp.StatusCode >= 300 {
		return parsed, httpResp.Header, fmt.Errorf("mcp http %s: %s", httpResp.Status, truncate(string(raw), 400))
	}
	payload := extractJSONRPC(raw)
	if req.ID == 0 && len(payload) == 0 {
		return parsed, httpResp.Header, nil
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return parsed, httpResp.Header, fmt.Errorf("mcp json: %w (%s)", err, truncate(string(raw), 400))
	}
	return parsed, httpResp.Header, nil
}

func extractJSONRPC(raw []byte) []byte {
	trim := bytes.TrimSpace(raw)
	if bytes.HasPrefix(trim, []byte("{")) {
		return trim
	}
	for _, line := range bytes.Split(raw, []byte("\n")) {
		line = bytes.TrimSpace(line)
		if bytes.HasPrefix(line, []byte("data:")) {
			data := bytes.TrimSpace(bytes.TrimPrefix(line, []byte("data:")))
			if bytes.HasPrefix(data, []byte("{")) {
				return data
			}
		}
	}
	return trim
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func mcpText(result json.RawMessage) string {
	var wrapped struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(result, &wrapped); err != nil {
		return string(result)
	}
	var b strings.Builder
	for _, c := range wrapped.Content {
		if c.Text != "" {
			b.WriteString(c.Text)
		}
	}
	return b.String()
}
