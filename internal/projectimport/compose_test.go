package projectimport

import (
	"path/filepath"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/stackdetect"
)

func TestComposeHugo(t *testing.T) {
	repos := []stackdetect.Repo{{
		Path: "/tmp/site", RelPath: ".", Type: stackdetect.TypeHomepage, TechStack: "hugo", Name: "Marketing",
	}}
	req, planned, err := Compose("Demo Site", "demo-site", "", repos)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	if len(req.Repositories) != 1 || req.Repositories[0].Type != "homepage" || req.Repositories[0].TechStack != "hugo" {
		t.Fatalf("unexpected repos: %+v", req.Repositories)
	}
	if *req.Slug != "demo-site" {
		t.Fatalf("slug = %q", *req.Slug)
	}
	if len(planned) != 1 || planned[0].RepositoryName == "" {
		t.Fatalf("planned = %+v", planned)
	}
}

func TestComposeFlutterAppDefaults(t *testing.T) {
	repos := []stackdetect.Repo{{
		Path: "/tmp/app", RelPath: "mobile", Type: stackdetect.TypeApp, TechStack: "flutter", Name: "Mobile App",
	}}
	req, _, err := Compose("My App", "", "", repos)
	if err != nil {
		t.Fatalf("Compose: %v", err)
	}
	item := req.Repositories[0]
	if item.Type != "app" || item.TechStack != "flutter" {
		t.Fatalf("item = %+v", item)
	}
	if item.WebEnabled == nil || !*item.WebEnabled {
		t.Fatal("expected webEnabled")
	}
	if item.IOSEnabled == nil || !*item.IOSEnabled {
		t.Fatal("expected iosEnabled")
	}
}

func TestComposeRejectsTwoBackends(t *testing.T) {
	repos := []stackdetect.Repo{
		{RelPath: "api", Type: stackdetect.TypeBackend, TechStack: "nestjs", Name: "API"},
		{RelPath: "workers", Type: stackdetect.TypeBackend, TechStack: "fastapi", Name: "Workers"},
	}
	_, _, err := Compose("Two Backends", "", "", repos)
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCloneRelativePathPackage(t *testing.T) {
	planned := PlannedRepo{
		Repo:           stackdetect.Repo{Type: stackdetect.TypePackage, TechStack: "npm", Name: "ui-kit"},
		RepositoryName: "ui-kit",
		Create: apapi.ProjectRepository{
			Type:            "package",
			TechStack:       "npm",
			Name:            "ui-kit",
			RepositoryName:  "ui-kit",
			ReadAccessScope: "organization",
		},
	}
	got := CloneRelativePath(planned)
	want := filepath.ToSlash(filepath.Join("packages", "organization", "npm", "ui-kit"))
	if got != want {
		t.Fatalf("CloneRelativePath() = %q, want %q", got, want)
	}
}

func TestSlugify(t *testing.T) {
	if got := Slugify("My App!", 32); got != "my-app" {
		t.Fatalf("Slugify = %q", got)
	}
}

func TestResolveReposMapping(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "site", "hugo.toml"), "baseURL = 'https://example.com'\n")
	mustWrite(t, filepath.Join(root, "site", "content", "_index.md"), "# Home\n")

	repos, err := ResolveRepos(root, []Mapping{{
		Path: "site",
		Name: "Marketing",
	}})
	if err != nil {
		t.Fatalf("ResolveRepos: %v", err)
	}
	if len(repos) != 1 || repos[0].TechStack != "hugo" || repos[0].Name != "Marketing" {
		t.Fatalf("got %+v", repos)
	}
}
