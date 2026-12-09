package projectclone

import (
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const workingBranch = "main"

const (
	localConfigurationDir          = "local-configuration"
	packageLocalScopeProject       = "project"
	packageLocalScopeOrganization  = "organization"
	packageLocalScopeInternalShare = "internal-share"
	packageLocalScopeOpenSource    = "open-source"
)

var localConfigurationSkipEntries = map[string]struct{}{
	".git":         {},
	"scripts":      {},
	"AGENTS.md":    {},
	"CLAUDE.md":    {},
	".cursor":      {},
	".claude":      {},
	".codex":       {},
	".antigravity": {},
	".opencode":    {},
}

var obsoleteProjectConfigurationLinks = []string{
	"scripts",
	"AGENTS.md",
	"CLAUDE.md",
	".cursor",
	".claude",
	".codex",
	".antigravity",
	".opencode",
}

var packageTechStackCategoryPaths = map[string]string{
	"dart-package":       "dart-package",
	"docker-image":       "docker",
	"npm":                "npm",
	"go":                 "go",
	"pypi":               "pypi",
	"terraform-module":   "terraform-modules",
	"terraform-provider": "terraform-provider",
	"kotlin":             "kotlin",
	"vscode-plugin":      "vscode-plugin",
	"qcow2-image":        "qcow2-image",
	"generic-repo":       "generic-repo",
}

func DefaultWorkspaceRoot() (string, error) {
	if env := strings.TrimSpace(os.Getenv("AP_WORKSPACE_ROOT")); env != "" {
		return env, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Documents", "MainPath"), nil
}

func WorkspacePath(root, orgSlug, projectSlug string, flatLayout bool) string {
	root = strings.TrimSpace(root)
	orgSlug = strings.TrimSpace(orgSlug)
	projectSlug = strings.TrimSpace(projectSlug)
	if flatLayout {
		return filepath.Join(root, projectSlug)
	}
	return filepath.Join(root, orgSlug, projectSlug)
}

func ResolveGitlabGroupPath(apiGroupPath, orgSlug, projectSlug string) string {
	if path := strings.TrimSpace(apiGroupPath); path != "" {
		return path
	}
	orgSlug = strings.TrimSpace(orgSlug)
	projectSlug = strings.TrimSpace(projectSlug)
	if orgSlug == "" || projectSlug == "" {
		return ""
	}
	return filepath.ToSlash(filepath.Join("orgs-local", orgSlug, projectSlug))
}

func GitlabHost(webOrigin string) (string, error) {
	origin := strings.TrimSpace(webOrigin)
	if origin == "" {
		return "", errGitlabHostMissing
	}
	if strings.HasPrefix(origin, "http://") || strings.HasPrefix(origin, "https://") {
		origin = strings.TrimPrefix(strings.TrimPrefix(origin, "https://"), "http://")
	}
	if idx := strings.Index(origin, "/"); idx >= 0 {
		origin = origin[:idx]
	}
	if origin == "" {
		return "", errGitlabHostMissing
	}
	return origin, nil
}

func CloneURL(host, gitlabPath, token string) string {
	return "https://oauth2:" + token + "@" + host + "/" + gitlabPath + ".git"
}

func AuthenticatedHTTPCloneURL(raw, token string) string {
	raw = strings.TrimSpace(raw)
	token = strings.TrimSpace(token)
	if raw == "" || token == "" {
		return raw
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" {
		return raw
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return raw
	}
	parsed.User = url.UserPassword("oauth2", token)
	return parsed.String()
}
