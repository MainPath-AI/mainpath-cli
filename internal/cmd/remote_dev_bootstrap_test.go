package cmd

import "testing"

func TestBootstrapRequestFromEnvCarriesAgentCredentials(t *testing.T) {
	t.Setenv("MP_GIT_CLONE_URL", "https://gitlab.mainpath.ai/orgs/demo/app.git")
	t.Setenv("MP_PROJECT_DIR", "/workspace/demo")
	t.Setenv("MP_VSCODE_EXTENSION", "https://example.com/ext.vsix")
	t.Setenv("MP_BACKEND_URL", "https://api.mainpath.ai")
	t.Setenv("MP_WORKSPACE_ID", "ws-1")
	t.Setenv("MP_WORKSPACE_AGENT_TOKEN", "agent")

	req := bootstrapRequestFromEnv()
	if req.WorkspaceID != "ws-1" || req.BackendURL != "https://api.mainpath.ai" || req.AgentToken != "agent" {
		t.Fatal("bootstrap did not keep the workspace agent credentials")
	}
	if req.CloneURL != "https://gitlab.mainpath.ai/orgs/demo/app.git" || req.Destination != "/workspace/demo" {
		t.Fatal("bootstrap did not keep the clone target")
	}
	if req.ExtensionVSIX != "https://example.com/ext.vsix" {
		t.Fatal("bootstrap did not keep the extension")
	}
}
