package projectclone

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/git"
)

type RepositoryAction string

const (
	ActionCloned  RepositoryAction = "cloned"
	ActionUpdated RepositoryAction = "updated"
	ActionSkipped RepositoryAction = "skipped"
)

type RepositoryResult struct {
	Name   string           `json:"name"`
	Path   string           `json:"path"`
	Action RepositoryAction `json:"action"`
	Reason string           `json:"reason,omitempty"`
}

type Result struct {
	ProjectPath   string             `json:"projectPath"`
	Repositories  []RepositoryResult `json:"repositories"`
	SetupWarnings []string           `json:"setupWarnings,omitempty"`
}

type Options struct {
	WorkspaceRoot string
	FlatLayout    bool
	GitToken      string
	SkipSetup     bool
	CheckGitHosts bool
	OnProgress    func(string)
}

func CloneProject(client *apapi.Client, project *apapi.Project, opts Options) (*Result, error) {
	if project == nil {
		return nil, fmt.Errorf("project is required")
	}
	// Organization administrators inherit project access without an explicit
	// project membership. The authenticated clone endpoint authorizes access.

	workspaceRoot := strings.TrimSpace(opts.WorkspaceRoot)
	if workspaceRoot == "" {
		root, err := DefaultWorkspaceRoot()
		if err != nil {
			return nil, err
		}
		workspaceRoot = root
	}

	orgSlug := strings.TrimSpace(project.OrganizationSlug)
	if orgSlug == "" {
		orgSlug = client.Credentials().OrganizationSlug
	}
	projectPath := WorkspacePath(workspaceRoot, orgSlug, project.Slug, opts.FlatLayout)

	payload, err := client.GetProjectCloneRepositories(project.ID)
	if err != nil {
		return nil, fmt.Errorf("fetch clone repositories: %w", err)
	}
	if len(payload.Repositories) == 0 {
		return nil, fmt.Errorf("no repositories configured for project %q", project.Name)
	}

	glConfig, err := client.GetGitlabPublicConfig()
	if err != nil {
		return nil, fmt.Errorf("fetch gitlab config: %w", err)
	}
	host, err := GitlabHost(glConfig.WebOrigin)
	if err != nil {
		return nil, err
	}

	if opts.CheckGitHosts {
		if err := checkGitHosts(host, payload.Repositories); err != nil {
			return nil, err
		}
	}

	token, err := ResolveGitAccessToken(client, glConfig.WebOrigin, opts.GitToken)
	if err != nil {
		return nil, err
	}

	gitlabGroupPath := ResolveGitlabGroupPath(payload.GitlabGroupPath, orgSlug, project.Slug)
	progress := opts.OnProgress
	if progress == nil {
		progress = func(string) {}
	}

	if err := os.MkdirAll(projectPath, 0o755); err != nil {
		return nil, fmt.Errorf("create project directory: %w", err)
	}

	result := &Result{ProjectPath: projectPath}
	for _, repo := range payload.Repositories {
		if !repo.IsValid() {
			continue
		}
		repoResult, err := cloneOrUpdateRepository(projectPath, gitlabGroupPath, host, token, repo, progress)
		if err != nil {
			return result, err
		}
		result.Repositories = append(result.Repositories, repoResult)
	}

	if opts.SkipSetup {
		return result, nil
	}

	if warnings, err := SetupProject(projectPath, result.Repositories, progress); err != nil {
		return result, err
	} else if len(warnings) > 0 {
		result.SetupWarnings = warnings
	}

	return result, nil
}

func cloneOrUpdateRepository(projectPath, gitlabGroupPath, host, token string, repo apapi.ProjectCloneRepository, progress func(string)) (RepositoryResult, error) {
	localRelativePath := LocalRepositoryRelativePath(repo)
	repoPath := filepath.Join(projectPath, filepath.FromSlash(localRelativePath))
	repoResult := RepositoryResult{
		Name: repo.Name,
		Path: localRelativePath,
	}

	gitlabPath := repo.GitlabRepositoryPath(gitlabGroupPath)
	remoteURL := strings.TrimSpace(repo.CloneURL)
	if remoteURL == "" {
		remoteURL = CloneURL(host, gitlabPath, token)
	}

	if git.GitDirExists(repoPath) {
		dirty, err := git.HasLocalChanges(repoPath)
		if err != nil {
			return repoResult, fmt.Errorf("%s: check local changes: %w", localRelativePath, err)
		}
		if dirty {
			progress(fmt.Sprintf("Übersprungen (lokale Änderungen): %s", localRelativePath))
			repoResult.Action = ActionSkipped
			repoResult.Reason = "local changes"
			return repoResult, nil
		}

		progress(fmt.Sprintf("Aktualisiere: %s", localRelativePath))
		if err := git.SetRemoteURL(repoPath, remoteURL); err != nil {
			return repoResult, fmt.Errorf("%s: set remote: %w", localRelativePath, err)
		}
		if err := git.FetchOrigin(repoPath); err != nil {
			return repoResult, fmt.Errorf("%s: fetch: %w", localRelativePath, err)
		}
		if err := git.CheckoutBranch(repoPath, workingBranch); err != nil {
			return repoResult, fmt.Errorf("%s: checkout: %w", localRelativePath, err)
		}
		if err := git.PullFFOnly(repoPath, workingBranch); err != nil {
			return repoResult, fmt.Errorf("%s: pull: %w", localRelativePath, err)
		}
		repoResult.Action = ActionUpdated
		return repoResult, nil
	}

	if err := os.MkdirAll(filepath.Dir(repoPath), 0o755); err != nil {
		return repoResult, fmt.Errorf("%s: create parent directory: %w", localRelativePath, err)
	}

	progress(fmt.Sprintf("Klonen: %s -> %s", gitlabPath, localRelativePath))
	if err := git.CloneBranch(projectPath, workingBranch, remoteURL, localRelativePath); err != nil {
		return repoResult, fmt.Errorf("%s: clone: %w", localRelativePath, err)
	}
	repoResult.Action = ActionCloned
	return repoResult, nil
}
