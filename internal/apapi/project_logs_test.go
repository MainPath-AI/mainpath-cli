package apapi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestSearchProjectLogsUsesOnlyScopedGrantAndRejectsRedirect(t *testing.T) {
	const project = "project-id"
	const route = "/projects/" + project + "/prod/loki/api/v1/query_range"
	installation := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != route {
			t.Errorf("unexpected logging path %q", r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if r.Header.Get("Authorization") != "Bearer scoped-read-grant" {
			t.Error("logging installation did not receive the scoped grant")
		}
		if r.URL.Query().Get("query") != `{service_name="backend"} |= "test"` {
			t.Error("LogQL query did not survive encoding")
		}
		http.Redirect(w, r, "/unexpected", http.StatusFound)
	}))
	defer installation.Close()

	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/my/projects/"+project+"/logs/grant" || r.URL.Query().Get("environment") != "prod" {
			t.Errorf("unexpected API grant request %s", r.URL.String())
		}
		if r.Header.Get("Authorization") != "Bearer mainpath-account-key" {
			t.Error("MainPath API did not receive the account identity")
		}
		fmt.Fprintf(w, `{"url":%q,"token":"scoped-read-grant","expiresIn":60}`, installation.URL+route)
	}))
	defer api.Close()

	client := NewClient(&auth.StoredCredentials{BackendURL: api.URL, APIKey: "mainpath-account-key"}).
		WithHTTPClient(installation.Client())
	_, err := client.SearchProjectLogs(context.Background(), project, ProjectLogSearch{
		Environment: "prod",
		Query:       `{service_name="backend"} |= "test"`,
	})
	if err == nil || !strings.Contains(err.Error(), "HTTP 302") {
		t.Fatalf("want redirect rejected, got %v", err)
	}
}
