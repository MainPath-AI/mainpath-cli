package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestInitKeepsBootstrapOutOfProfileAndResumesWithScopedLogin(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("APPDATA", home)
	t.Setenv("AP_BACKEND_URL", "")
	t.Setenv("AP_API_KEY", "")
	auth.SetCommandOverrides(auth.CommandOverrides{})
	t.Cleanup(func() { auth.SetCommandOverrides(auth.CommandOverrides{}) })
	var revoked, verified bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/my/projects":
			fmt.Fprint(w, `[{"id":"other","slug":"demo","organizationId":"other-id","organizationSlug":"other"},{"id":"test","accessLevel":"developer","slug":"demo","organizationId":"org-id","organizationSlug":"acme"}]`)
		case "/my/organizations/org-id/projects":
			verified = r.Header.Get("Authorization") == "Bearer computer-fixture"
			fmt.Fprint(w, `[{"id":"test","accessLevel":"developer"}]`)
		case "/my/account/api-keys":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body["organizationId"] != "org-id" {
				t.Errorf("missing target organization")
			}
			fmt.Fprint(w, `{"key":"computer-fixture","apiKey":{"id":"computer-key"}}`)
		case "/my/account/api-keys/revoke-current":
			creds, err := auth.ResolveCommandCredentials()
			if err != nil || creds.APIKey != "computer-fixture" || creds.OrganizationID != "org-id" {
				t.Errorf("setup key retired before durable scoped login became available")
			}
			if r.Header.Get("Authorization") != "Bearer setup-fixture" {
				t.Error("unexpected retiring credential")
			}
			revoked = true
			fmt.Fprint(w, `{"revoked":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := &auth.Context{BackendURL: server.URL, OrganizationSlug: "acme"}
	client, project, err := initProjectClient(ctx, "setup-fixture", "demo")
	if err != nil || project.ID != "test" {
		t.Fatalf("selected project: %v %v", project, err)
	}
	if saved, err := auth.LoadCredentials(); err != nil || saved != nil {
		t.Fatal("temporary login was persisted before clone succeeded")
	}
	if err := finishSetupLogin(ctx, client, "test"); err != nil {
		t.Fatal(err)
	}
	if !verified || !revoked {
		t.Fatal("successful setup did not retire bootstrap")
	}
	resumed, _, err := initProjectClient(ctx, "", "demo")
	if err != nil || resumed.Credentials().APIKey != "computer-fixture" {
		t.Fatalf("could not resume using durable login: %v", err)
	}
	root, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"profiles.json", "gitops-sops-credentials.json"} {
		data, err := os.ReadFile(filepath.Join(root, "ap", name))
		if err != nil || !json.Valid(data) {
			t.Fatalf("invalid durable credentials in %s", name)
		}
	}
}

func TestInitPreservesSetupKeyIfComputerCredentialCannotBeSaved(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("APPDATA", home)
	root, err := os.UserConfigDir()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "ap"), []byte("not a directory"), 0600); err != nil {
		t.Fatal(err)
	}
	var cleaned bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/my/projects":
			fmt.Fprint(w, `[{"id":"test","accessLevel":"developer","slug":"demo","organizationId":"id","organizationSlug":"acme"}]`)
		case "/my/organizations/id/projects":
			fmt.Fprint(w, `[{"id":"test","accessLevel":"developer"}]`)
		case "/my/account/api-keys":
			fmt.Fprint(w, `{"key":"replacement-fixture","apiKey":{"id":"new-key"}}`)
		case "/my/account/api-keys/new-key":
			cleaned = true
			if r.Method != "DELETE" || r.Header.Get("Authorization") != "Bearer temporary-fixture" {
				t.Error("failed replacement cleanup")
			}
			fmt.Fprint(w, `{}`)
		case "/my/account/api-keys/revoke-current":
			t.Error("retired credential after failed save")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := &auth.Context{BackendURL: server.URL, OrganizationSlug: "acme"}
	client, _, err := initProjectClient(ctx, "temporary-fixture", "demo")
	if err != nil {
		t.Fatal(err)
	}
	if err := finishSetupLogin(ctx, client, "test"); err == nil {
		t.Fatal("reported success after failed save")
	}
	if !cleaned {
		t.Fatal("failed save left an active replacement key")
	}
}

func TestRejectedReplacementKeepsExistingLoginAndCleansNewKey(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("APPDATA", home)
	verified, cleaned := false, false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/my/projects":
			fmt.Fprint(w, `[{"id":"test","organizationId":"id","organizationSlug":"acme","accessLevel":"developer"}]`)
		case "/my/account/api-keys":
			fmt.Fprint(w, `{"key":"invalid-fixture","apiKey":{"id":"new-key"}}`)
		case "/my/organizations/id/projects":
			verified = r.Header.Get("Authorization") == "Bearer invalid-fixture"
			w.WriteHeader(http.StatusForbidden)
		case "/my/account/api-keys/new-key":
			cleaned = r.Method == "DELETE" && r.Header.Get("Authorization") == "Bearer bootstrap-fixture"
			fmt.Fprint(w, `{}`)
		default:
			t.Errorf("unexpected API operation: %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	ctx := &auth.Context{BackendURL: server.URL, OrganizationSlug: "acme"}
	if _, err := auth.LoginWithAPIKey(ctx, "previous-fixture"); err != nil {
		t.Fatal(err)
	}
	client, _, err := initProjectClient(ctx, "bootstrap-fixture", "test")
	if err != nil {
		t.Fatal(err)
	}
	err = finishSetupLogin(ctx, client, "test")
	if err == nil || !cleaned || !verified {
		t.Fatalf("unverified replacement was not cleaned up: %v", err)
	}
	old, err := auth.LoadCredentials()
	if err != nil || old.APIKey != "previous-fixture" {
		t.Fatal("existing login was replaced")
	}
	store, err := auth.LoadProfiles()
	if err != nil || store.Profiles[store.ActiveProfile].APIKey != "previous-fixture" {
		t.Fatal("existing profile was replaced")
	}
}
