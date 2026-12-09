package repo

import (
	"encoding/json"
	"fmt"
	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"os"
	"path/filepath"
)

type Context struct {
	Root     string
	Config   *config.RunLocal
	Manifest *WorkspaceManifest
}

type WorkspaceManifest struct {
	Version int `json:"version"`
	Project struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"project"`
	WorkspaceLayout struct {
		LocalConfigurationPath string `json:"localConfigurationPath"`
		ManifestPath           string `json:"manifestPath"`
	} `json:"workspaceLayout"`
	Categories []struct {
		ID           string `json:"id"`
		Label        string `json:"label"`
		Repositories []struct {
			ID           string `json:"id"`
			DisplayName  string `json:"displayName"`
			RelativePath string `json:"relativePath"`
			Category     string `json:"category"`
			TechStack    struct {
				ID string `json:"id"`
			} `json:"techStack"`
		} `json:"repositories"`
	} `json:"categories"`
}

func DetectFromCWD() (*Context, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	return Detect(cwd)
}

func Detect(startDir string) (*Context, error) {
	root, err := GitRoot(startDir)
	if err != nil {
		return nil, err
	}
	cfg, err := config.LoadRunLocal(root)
	if err != nil {
		if stub, ok := gitopsRunLocalStub(root); ok {
			cfg = stub
		} else {
			return nil, err
		}
	}
	ctx := &Context{Root: root, Config: cfg}
	ctx.Manifest, _ = FindWorkspaceManifest(root)
	return ctx, nil
}

func gitopsRunLocalStub(repoRoot string) (*config.RunLocal, bool) {
	if filepath.Base(repoRoot) != "gitops-configuration" {
		return nil, false
	}
	projectID := "gitops-configuration"
	if manifest, err := FindWorkspaceManifest(repoRoot); err == nil && manifest.Project.ID != "" {
		projectID = manifest.Project.ID
	}
	return &config.RunLocal{
		Version:     1,
		ProjectID:   projectID,
		RepoID:      "gitops-configuration",
		DisplayName: "GitOps Configuration",
		Category:    "gitops",
		TechStack:   "gitops",
	}, true
}

func GitRoot(dir string) (string, error) {
	out, err := executil.RunCapture(dir, "git", "rev-parse", "--show-toplevel")
	if err != nil {
		return "", fmt.Errorf("not inside a git repository: %w", err)
	}
	root := trimLine(out)
	if root == "" {
		return "", fmt.Errorf("git root is empty")
	}
	return root, nil
}

func FindWorkspaceManifest(repoRoot string) (*WorkspaceManifest, error) {
	local := config.ProjectFileCandidates(repoRoot, "workspace.json")
	shared := config.ProjectFileCandidates(filepath.Join(filepath.Dir(repoRoot), "local-configuration"), "workspace.json")
	candidates := append(local[:], shared[:]...)

	for _, path := range candidates {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var manifest WorkspaceManifest
		if err := json.Unmarshal(data, &manifest); err != nil {
			return nil, fmt.Errorf("parse workspace manifest: %w", err)
		}
		return &manifest, nil
	}
	return nil, fmt.Errorf("workspace manifest not found")
}

func FindRepoInManifest(manifest *WorkspaceManifest, repoRoot string) *struct {
	ID           string
	DisplayName  string
	RelativePath string
	Category     string
	TechStack    string
} {
	if manifest == nil {
		return nil
	}
	base := filepath.Base(repoRoot)
	for _, cat := range manifest.Categories {
		for _, repo := range cat.Repositories {
			if repo.RelativePath == base || repo.ID == base {
				return &struct {
					ID           string
					DisplayName  string
					RelativePath string
					Category     string
					TechStack    string
				}{
					ID:           repo.ID,
					DisplayName:  repo.DisplayName,
					RelativePath: repo.RelativePath,
					Category:     repo.Category,
					TechStack:    repo.TechStack.ID,
				}
			}
		}
	}
	return nil
}

func trimLine(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '\n' || s[len(s)-1] == '\r') {
		s = s[:len(s)-1]
	}
	return s
}
