package agentinstall

import (
	"encoding/json"
	"testing"
)

func TestCodexLocalAction(t *testing.T) {
	tests := []struct {
		name        string
		mcpListJSON string
		want        string
	}{
		{name: "new profile", mcpListJSON: "[]", want: "missing"},
		{name: "hosted profile can add local", mcpListJSON: `[{"name":"mainpath","enabled":true,"transport":{"type":"streamable_http"}}]`, want: "missing"},
		{name: "existing local entry", mcpListJSON: `[{"name":"mainpath","enabled":true,"transport":{"type":"stdio","command":"mp","args":["mcp","serve"]}}]`, want: "present"},
		{name: "disabled local entry", mcpListJSON: `[{"name":"mainpath-local","enabled":false,"transport":{"type":"stdio","command":"mainpath.exe","args":["mcp","serve"]}}]`, want: "disabled"},
		{name: "local name used by another integration", mcpListJSON: `[{"name":"mainpath-local","enabled":true,"transport":{"type":"stdio","command":"other","args":["mcp","serve"]}}]`, want: "manual"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var servers []codexServer
			if err := json.Unmarshal([]byte(tt.mcpListJSON), &servers); err != nil {
				t.Fatal(err)
			}
			if got := codexLocalAction(servers); got != tt.want {
				t.Fatalf("action = %q, want %q", got, tt.want)
			}
		})
	}
}
