package projectexport

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/git"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
)

func downloadCodeArchive(
	client *apapi.Client,
	project *apapi.Project,
	repo apapi.ProjectCloneRepository,
	workspaceRoot string,
	tokens hostTokenMap,
	progress func(string),
) ([]byte, string, error) {
	cloneURL := strings.TrimSpace(repo.CloneURL)
	localPath := localRepoPath(workspaceRoot, project, repo)
	if localPath != "" && git.GitDirExists(localPath) && localRemoteMatchesClone(localPath, cloneURL) {
		progress(fmt.Sprintf("Archiviere lokal: %s", repo.Name))
		if data, err := gitArchiveHEAD(localPath); err == nil && len(data) > 0 {
			return data, "local", nil
		}
	}
	if cloneURL != "" {
		host := hostOf(cloneURL)
		authenticated := projectclone.AuthenticatedHTTPCloneURL(cloneURL, tokens.forHost(host))
		progress(fmt.Sprintf("Klone: %s", repo.Name))
		if data, err := gitCloneArchive(authenticated); err == nil && len(data) > 0 {
			return data, "clone", nil
		}
	}

	progress(fmt.Sprintf("Lade Archiv-API: %s", repo.Name))
	data, err := client.DownloadProjectRepositoryArchive(project.ID, repo.Name)
	if err != nil {
		return nil, "", err
	}
	if len(data) == 0 {
		return nil, "", fmt.Errorf("empty archive")
	}
	return data, "api", nil
}

func localRemoteMatchesClone(localPath, cloneURL string) bool {
	cloneHost := strings.ToLower(hostOf(cloneURL))
	if cloneHost == "" {
		return true
	}
	origin, err := gitRemoteOrigin(localPath)
	if err != nil || strings.TrimSpace(origin) == "" {
		return false
	}
	return strings.EqualFold(hostOf(origin), cloneHost)
}

func gitRemoteOrigin(repoPath string) (string, error) {
	cmd := gitCommand(repoPath, 15*time.Second, "remote", "get-url", "origin")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func localRepoPath(workspaceRoot string, project *apapi.Project, repo apapi.ProjectCloneRepository) string {
	if strings.TrimSpace(workspaceRoot) == "" || project == nil {
		return ""
	}
	orgSlug := strings.TrimSpace(project.OrganizationSlug)
	relative := projectclone.LocalRepositoryRelativePath(repo)
	return filepath.Join(workspaceRoot, orgSlug, project.Slug, filepath.FromSlash(relative))
}

func gitCloneArchive(cloneURL string) ([]byte, error) {
	dir, err := os.MkdirTemp("", "mp-export-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	dest := filepath.Join(dir, "repo")
	if err := runGit("", 8*time.Minute, "clone", "--depth", "1", "--single-branch", cloneURL, dest); err != nil {
		if err2 := runGit("", 8*time.Minute, "clone", "--depth", "1", cloneURL, dest); err2 != nil {
			return nil, err
		}
	}
	return gitArchiveHEAD(dest)
}

func gitArchiveHEAD(repoPath string) ([]byte, error) {
	cmd := gitCommand(repoPath, 2*time.Minute, "archive", "--format=zip", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			return nil, fmt.Errorf("git archive: %w: %s", err, strings.TrimSpace(string(exit.Stderr)))
		}
		return nil, fmt.Errorf("git archive: %w", err)
	}
	return out, nil
}

func runGit(dir string, timeout time.Duration, args ...string) error {
	cmd := gitCommand(dir, timeout, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		msg := strings.TrimSpace(string(out))
		if msg != "" {
			return fmt.Errorf("%w: %s", err, redactGitOutput(msg))
		}
		return err
	}
	return nil
}

func gitCommand(dir string, timeout time.Duration, args ...string) *exec.Cmd {
	full := append([]string{"-c", "credential.helper="}, args...)
	ctx := context.Background()
	if timeout > 0 {
		ctx, _ = context.WithTimeout(context.Background(), timeout)
	}
	cmd := exec.CommandContext(ctx, "git", full...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	return cmd
}

func gitEnv() []string {
	env := make([]string, 0, len(os.Environ()))
	for _, item := range os.Environ() {
		upper := strings.ToUpper(item)
		if strings.HasPrefix(upper, "GIT_CONFIG_GLOBAL=") ||
			strings.HasPrefix(upper, "GIT_ASKPASS=") ||
			strings.HasPrefix(upper, "GIT_TERMINAL_PROMPT=") {
			continue
		}
		env = append(env, item)
	}
	return append(env, "GIT_TERMINAL_PROMPT=0", "GIT_ASKPASS=echo")
}

func hostOf(raw string) string {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return ""
	}
	return parsed.Host
}

func redactGitOutput(value string) string {
	if i := strings.Index(value, "oauth2:"); i >= 0 {
		return value[:i] + "oauth2:***"
	}
	return value
}

type hostTokenMap map[string]string

func (m hostTokenMap) forHost(host string) string {
	if m == nil {
		return ""
	}
	if token := strings.TrimSpace(m[strings.ToLower(strings.TrimSpace(host))]); token != "" {
		return token
	}
	if host == "gitlab.com" {
		return strings.TrimSpace(m["gitlab.com"])
	}
	return ""
}
