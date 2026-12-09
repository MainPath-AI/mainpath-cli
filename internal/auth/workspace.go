package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

type WorkspaceContext struct {
	BackendURL       string
	OrganizationID   string
	OrganizationSlug string
	ProjectID        string
	ProjectName      string
	ManifestPath     string
}

type workspaceManifest struct {
	Project struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"project"`
	Organization *struct {
		ID   string `json:"id"`
		Slug string `json:"slug"`
	} `json:"organization"`
	ApplicationPlatform *struct {
		BackendURL string `json:"backendUrl"`
	} `json:"applicationPlatform"`
	WorkspaceLayout struct {
		LocalConfigurationPath string `json:"localConfigurationPath"`
		ManifestPath           string `json:"manifestPath"`
	} `json:"workspaceLayout"`
}

func ResolveWorkspaceContext(startDir string) (*WorkspaceContext, error) {
	manifestPath, err := findWorkspaceManifestPath(startDir)
	if err != nil {
		return nil, err
	}
	return loadWorkspaceContext(manifestPath)
}

func loadWorkspaceContext(manifestPath string) (*WorkspaceContext, error) {
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("read workspace manifest: %w", err)
	}
	var manifest workspaceManifest
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("parse workspace manifest: %w", err)
	}

	backendURL := ""
	if manifest.ApplicationPlatform != nil {
		backendURL = manifest.ApplicationPlatform.BackendURL
	}
	orgID := ""
	orgSlug := ""
	if manifest.Organization != nil {
		orgID = strings.TrimSpace(manifest.Organization.ID)
		orgSlug = strings.TrimSpace(manifest.Organization.Slug)
	}
	if backendURL == "" || (orgID == "" && orgSlug == "") {
		return nil, fmt.Errorf(
			"workspace.json needs organization.id and applicationPlatform.backendUrl (%s; re-sync Terraform configuration)",
			manifestPath,
		)
	}

	return &WorkspaceContext{
		BackendURL:       backendURL,
		OrganizationID:   orgID,
		OrganizationSlug: orgSlug,
		ProjectID:        manifest.Project.ID,
		ProjectName:      manifest.Project.Name,
		ManifestPath:     manifestPath,
	}, nil
}

func findWorkspaceManifestPath(startDir string) (string, error) {
	var invalidPaths []string
	dir := startDir
	for {
		parent := filepath.Dir(dir)
		local := config.ProjectFileCandidates(dir, "workspace.json")
		shared := config.ProjectFileCandidates(filepath.Join(parent, "local-configuration"), "workspace.json")
		candidates := append(local[:], shared[:]...)

		for _, candidate := range candidates {
			if _, err := os.Stat(candidate); err != nil {
				continue
			}
			if _, err := loadWorkspaceContext(candidate); err == nil {
				return candidate, nil
			}
			invalidPaths = append(invalidPaths, candidate)
		}
		if parent == dir {
			break
		}
		dir = parent
	}
	if len(invalidPaths) > 0 {
		return "", fmt.Errorf(
			"workspace.json needs organization.id and applicationPlatform.backendUrl (checked: %s; re-sync Terraform configuration)",
			strings.Join(invalidPaths, ", "),
		)
	}
	return "", fmt.Errorf("workspace.json not found (open the project workspace root)")
}

func ResolveGroupRoot(startDir string) (string, error) {
	manifestPath, err := findWorkspaceManifestPath(startDir)
	if err != nil {
		return "", err
	}
	platformDir := filepath.Dir(manifestPath)
	repoOrLcDir := filepath.Dir(platformDir)
	if filepath.Base(repoOrLcDir) == "local-configuration" {
		return filepath.Dir(repoOrLcDir), nil
	}
	return repoOrLcDir, nil
}
