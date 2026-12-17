package agentinstall

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestMergeJSONMCPPreservesOtherServers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp.json")
	initial := []byte(`{"mcpServers":{"other":{"command":"echo"},"application-platform":{"command":"old"}}}`)
	if err := os.WriteFile(path, initial, 0o644); err != nil {
		t.Fatal(err)
	}
	server := map[string]any{"command": "/opt/mp", "args": []string{"mcp", "serve"}}
	if err := mergeJSONMCP(path, server); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	servers := doc["mcpServers"].(map[string]any)
	if _, ok := servers["other"]; !ok {
		t.Fatal("expected existing server to remain")
	}
	ours := servers[mcpServerName].(map[string]any)
	if ours["command"] != "/opt/mp" {
		t.Fatalf("command = %#v", ours["command"])
	}
	if _, ok := servers["application-platform"]; ok {
		t.Fatal("expected the old application-platform server to be removed")
	}
}

func TestMergeJSONMCPKeepsForeignMainPathServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp.json")
	initial := []byte(`{"mcpServers":{"mainpath":{"command":"/usr/bin/python3","args":["shared_server.py","mainpath"]},"application-platform":{"command":"/usr/local/bin/mp","args":["mcp","serve"]}}}`)
	if err := os.WriteFile(path, initial, 0o644); err != nil {
		t.Fatal(err)
	}
	server := map[string]any{"command": "/opt/mp", "args": []string{"mcp", "serve"}}
	if err := mergeJSONMCP(path, server); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	servers := doc["mcpServers"].(map[string]any)
	if _, ok := servers["application-platform"]; ok {
		t.Fatal("expected the old application-platform server to be removed")
	}
	kept := servers[mcpServerName].(map[string]any)
	if kept["command"] != "/usr/bin/python3" {
		t.Fatalf("command = %#v", kept["command"])
	}
}

func TestMergeJSONMCPRefreshesCLIMainPathServer(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "mcp.json")
	initial := []byte(`{"mcpServers":{"mainpath":{"command":"/old/mp","args":["mcp","serve"]}}}`)
	if err := os.WriteFile(path, initial, 0o644); err != nil {
		t.Fatal(err)
	}
	server := map[string]any{"command": "/opt/mp", "args": []string{"mcp", "serve"}}
	if err := mergeJSONMCP(path, server); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	servers := doc["mcpServers"].(map[string]any)
	kept := servers[mcpServerName].(map[string]any)
	if kept["command"] != "/opt/mp" {
		t.Fatalf("command = %#v", kept["command"])
	}
}

func TestCopyEmbeddedSkillsWritesSkillFolders(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "skills")
	if err := os.MkdirAll(filepath.Join(dest, "other-skill"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(dest, "git-and-pipelines", "OLD.md")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte("stale"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := copyEmbeddedSkills(dest); err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(dest, "git-and-pipelines", "SKILL.md")
	if _, err := os.Stat(skill); err != nil {
		t.Fatalf("missing embedded skill: %v", err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("expected previous files in a bundled skill to be replaced")
	}
	if _, err := os.Stat(filepath.Join(dest, "other-skill")); err != nil {
		t.Fatal("expected unrelated skill directories to remain")
	}
}

func TestCopyPluginTreeWritesSkills(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "plugin")
	if err := copyPluginTree(dest); err != nil {
		t.Fatal(err)
	}
	skill := filepath.Join(dest, "skills", "git-and-pipelines", "SKILL.md")
	if _, err := os.Stat(skill); err != nil {
		t.Fatalf("missing embedded skill: %v", err)
	}
	rule := filepath.Join(dest, "rules", "mainpath.mdc")
	if _, err := os.Stat(rule); err != nil {
		t.Fatalf("missing embedded rule: %v", err)
	}
}

func TestPluginVersion(t *testing.T) {
	version, err := pluginVersion()
	if err != nil {
		t.Fatal(err)
	}
	if version == "" {
		t.Fatal("empty version")
	}
}

func TestPreferredMCPExecutable(t *testing.T) {
	tests := []struct {
		name      string
		goos      string
		exe       string
		preferred string
	}{
		{name: "Unix compatibility alias", goos: "darwin", exe: "ap", preferred: "mainpath"},
		{name: "Unix older installation", goos: "darwin", exe: "ap", preferred: "mp"},
		{name: "Unix former command", goos: "darwin", exe: "mp", preferred: "mainpath"},
		{name: "Windows compatibility alias", goos: "windows", exe: "ap.exe", preferred: "mainpath.exe"},
		{name: "Windows legacy name", goos: "windows", exe: "MP.EXE", preferred: "mainpath.exe"},
		{name: "Windows canonical executable", goos: "windows", exe: "mainpath.exe"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			exe := filepath.Join(dir, tt.exe)
			if got := preferredMCPExecutable(exe, tt.goos); got != exe {
				t.Fatalf("without preferred executable: got %q, want %q", got, exe)
			}
			if tt.preferred == "" {
				return
			}
			preferred := filepath.Join(dir, tt.preferred)
			if err := os.WriteFile(preferred, []byte("fixture"), 0o755); err != nil {
				t.Fatal(err)
			}
			if got := preferredMCPExecutable(exe, tt.goos); got != preferred {
				t.Fatalf("with preferred executable: got %q, want %q", got, preferred)
			}
		})
	}
}
