package secrets

import "github.com/MainPath-AI/mainpath-cli/internal/auth"

type StoredCredentials = auth.StoredCredentials
type WorkspaceContext = auth.WorkspaceContext

var (
	LoadCredentials  = auth.LoadCredentials
	SaveCredentials  = auth.SaveCredentials
	ClearCredentials = auth.ClearCredentials
)

func ResolveWorkspaceContext(startDir string) (*WorkspaceContext, error) {
	return auth.ResolveWorkspaceContext(startDir)
}

func ResolveGroupRoot(startDir string) (string, error) {
	return auth.ResolveGroupRoot(startDir)
}
