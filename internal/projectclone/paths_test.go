package projectclone

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

func TestWorkspacePathNested(t *testing.T) {
	got := WorkspacePath("/tmp/workspace", "acme", "demo", false)
	want := filepath.Join("/tmp/workspace", "acme", "demo")
	if got != want {
		t.Fatalf("WorkspacePath() = %q, want %q", got, want)
	}
}

func TestWorkspacePathFlat(t *testing.T) {
	got := WorkspacePath("/tmp/workspace", "acme", "demo", true)
	want := filepath.Join("/tmp/workspace", "demo")
	if got != want {
		t.Fatalf("WorkspacePath() = %q, want %q", got, want)
	}
}

func TestLocalRepositoryRelativePathComponent(t *testing.T) {
	repo := apapi.ProjectCloneRepository{
		Name:          "backend",
		ComponentType: "backend",
	}
	if got := LocalRepositoryRelativePath(repo); got != "backend" {
		t.Fatalf("LocalRepositoryRelativePath() = %q", got)
	}
}

func TestLocalRepositoryRelativePathPackage(t *testing.T) {
	repo := apapi.ProjectCloneRepository{
		Name:            "my-lib",
		ComponentType:   "package",
		TechStack:       "npm",
		ReadAccessScope: "project",
	}
	got := LocalRepositoryRelativePath(repo)
	want := filepath.ToSlash(filepath.Join("packages", "project", "npm", "my-lib"))
	if got != want {
		t.Fatalf("LocalRepositoryRelativePath() = %q, want %q", got, want)
	}
}

func TestLocalRepositoryRelativePathGenericRepo(t *testing.T) {
	repo := apapi.ProjectCloneRepository{
		Name:            "notes",
		ComponentType:   "package",
		TechStack:       "generic-repo",
		ReadAccessScope: "project",
	}
	got := LocalRepositoryRelativePath(repo)
	want := filepath.ToSlash(filepath.Join("packages", "project", "generic-repo", "notes"))
	if got != want {
		t.Fatalf("LocalRepositoryRelativePath() = %q, want %q", got, want)
	}
}

func TestGitlabRepositoryPathFallback(t *testing.T) {
	repo := apapi.ProjectCloneRepository{Name: "app"}
	if got := repo.GitlabRepositoryPath("orgs-local/acme/demo"); got != "orgs-local/acme/demo/app" {
		t.Fatalf("GitlabRepositoryPath() = %q", got)
	}
}

func TestResolveGitlabGroupPathUsesAPIValue(t *testing.T) {
	got := ResolveGitlabGroupPath("orgs-local/acme/demo", "ignored", "ignored")
	if got != "orgs-local/acme/demo" {
		t.Fatalf("ResolveGitlabGroupPath() = %q", got)
	}
}

func TestCloneURL(t *testing.T) {
	got := CloneURL("gitlab.example.com", "orgs-local/acme/demo/app", "secret")
	want := "https://oauth2:secret@gitlab.example.com/orgs-local/acme/demo/app.git"
	if got != want {
		t.Fatalf("CloneURL() = %q, want %q", got, want)
	}
}

func TestAuthenticatedHTTPCloneURL(t *testing.T) {
	got := AuthenticatedHTTPCloneURL("https://gitlab.com/sample-app-group/kunden-app.git", "pat")
	if got != "https://oauth2:pat@gitlab.com/sample-app-group/kunden-app.git" {
		t.Fatalf("AuthenticatedHTTPCloneURL() = %q", got)
	}
}

func TestLoadLocalGitAccessToken(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, ".config", "application-platform", "workspace-git-credentials")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	content := "https://oauth2:my-token@gitlab.example.com\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HOME", dir)

	token, err := LoadLocalGitAccessToken("https://gitlab.example.com")
	if err != nil {
		t.Fatalf("LoadLocalGitAccessToken: %v", err)
	}
	if token != "my-token" {
		t.Fatalf("token = %q", token)
	}
}
