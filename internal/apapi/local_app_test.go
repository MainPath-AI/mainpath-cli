package apapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestGetProjectCloneRepositories(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/my/local-app/projects/p1/clone-repositories" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{
			"organizationId":"org-1",
			"projectId":"p1",
			"gitlabGroupPath":"orgs-local/acme/demo",
			"repositories":[{"name":"app","source":"component","componentType":"app","techStack":"flutter"}]
		}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	payload, err := client.GetProjectCloneRepositories("p1")
	if err != nil {
		t.Fatalf("GetProjectCloneRepositories: %v", err)
	}
	if payload.GitlabGroupPath != "orgs-local/acme/demo" {
		t.Fatalf("gitlabGroupPath = %q", payload.GitlabGroupPath)
	}
	if len(payload.Repositories) != 1 || payload.Repositories[0].Name != "app" {
		t.Fatalf("unexpected repositories: %+v", payload.Repositories)
	}
}

func TestGetGitlabPublicConfig(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/auth/gitlab/config" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"webOrigin":"https://gitlab.example.com","apiBaseUrl":"https://gitlab.example.com/api/v4"}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{BackendURL: server.URL})
	cfg, err := client.GetGitlabPublicConfig()
	if err != nil {
		t.Fatalf("GetGitlabPublicConfig: %v", err)
	}
	if cfg.WebOrigin != "https://gitlab.example.com" {
		t.Fatalf("webOrigin = %q", cfg.WebOrigin)
	}
}

func TestResolveProjectByOrgSlug(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/my/projects" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[
			{"id":"p1","slug":"demo","name":"Demo","organizationSlug":"acme","accessLevel":"developer","gitlabGroupPath":"","hostingMode":"none","createdAt":"2026-01-01T00:00:00.000Z"}
		]`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	project, err := client.ResolveProject("acme/demo")
	if err != nil {
		t.Fatalf("ResolveProject: %v", err)
	}
	if project.ID != "p1" {
		t.Fatalf("project id = %q", project.ID)
	}
}

func TestEnsureNativeAppGitToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/my/gitlab-tokens/ensure-native-app" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var req EnsureNativeAppTokenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Hostname == "" {
			t.Fatal("hostname missing")
		}
		_, _ = w.Write([]byte(`{"patName":"native-app","patExists":false,"action":"created","token":"fresh-token"}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	result, err := client.EnsureNativeAppGitToken("dev-machine", false)
	if err != nil {
		t.Fatalf("EnsureNativeAppGitToken: %v", err)
	}
	if result.Token == nil || *result.Token != "fresh-token" {
		t.Fatalf("unexpected token result: %+v", result)
	}
}
