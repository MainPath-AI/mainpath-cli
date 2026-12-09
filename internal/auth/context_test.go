package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveContextFromEnv(t *testing.T) {
	t.Setenv("AP_BACKEND_URL", "https://api.example.com")
	t.Setenv("AP_ORG_SLUG", "acme")
	t.Setenv("AP_ORG_ID", "")

	ctx, err := ResolveContext(ContextOptions{})
	if err != nil {
		t.Fatalf("ResolveContext: %v", err)
	}
	if ctx.BackendURL != "https://api.example.com" {
		t.Fatalf("backend URL = %q", ctx.BackendURL)
	}
	if ctx.OrganizationSlug != "acme" {
		t.Fatalf("org slug = %q", ctx.OrganizationSlug)
	}
}

func TestResolveContextFromOptions(t *testing.T) {
	ctx, err := ResolveContext(ContextOptions{
		BackendURL:     "https://api.example.com/",
		OrganizationID: "org-1",
	})
	if err != nil {
		t.Fatalf("ResolveContext: %v", err)
	}
	if ctx.BackendURL != "https://api.example.com" {
		t.Fatalf("backend URL = %q", ctx.BackendURL)
	}
	if ctx.OrganizationID != "org-1" {
		t.Fatalf("org id = %q", ctx.OrganizationID)
	}
}

func TestResolveContextOrgSlugWithoutWorkspaceUsesDefaultBackend(t *testing.T) {
	t.Setenv("AP_BACKEND_URL", "")
	t.Setenv("AP_ORG_SLUG", "")
	t.Setenv("AP_ORG_ID", "")

	ctx, err := ResolveContext(ContextOptions{
		OrganizationSlug: "acme",
		StartDir:         t.TempDir(),
	})
	if err != nil {
		t.Fatalf("ResolveContext: %v", err)
	}
	if ctx.BackendURL != DefaultBackendURL {
		t.Fatalf("backend URL = %q", ctx.BackendURL)
	}
	if ctx.OrganizationSlug != "acme" {
		t.Fatalf("org slug = %q", ctx.OrganizationSlug)
	}
}

func TestResolveContextMissingOrgWithoutWorkspace(t *testing.T) {
	t.Setenv("AP_BACKEND_URL", "")
	t.Setenv("AP_ORG_SLUG", "")
	t.Setenv("AP_ORG_ID", "")

	_, err := ResolveContext(ContextOptions{StartDir: t.TempDir()})
	if err == nil {
		t.Fatal("expected missing organization to fail")
	}
}

func TestResolveContextFromWorkspaceManifest(t *testing.T) {
	dir := t.TempDir()
	manifestDir := filepath.Join(dir, ".application-platform")
	if err := os.MkdirAll(manifestDir, 0o755); err != nil {
		t.Fatal(err)
	}
	manifest := `{
  "project": {"id": "p1", "name": "Demo"},
  "organization": {"id": "org-1", "slug": "acme"},
  "applicationPlatform": {"backendUrl": "https://api.example.com"}
}`
	if err := os.WriteFile(filepath.Join(manifestDir, "workspace.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	ctx, err := ResolveContext(ContextOptions{StartDir: dir})
	if err != nil {
		t.Fatalf("ResolveContext: %v", err)
	}
	if ctx.OrganizationID != "org-1" {
		t.Fatalf("org id = %q", ctx.OrganizationID)
	}
	if ctx.OrganizationSlug != "acme" {
		t.Fatalf("org slug = %q", ctx.OrganizationSlug)
	}
}
