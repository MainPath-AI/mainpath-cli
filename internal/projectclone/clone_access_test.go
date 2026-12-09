package projectclone

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestCloneUsesServerAuthorizationWithoutExplicitProjectMembership(t *testing.T) {
	for _, status := range []int{http.StatusOK, http.StatusForbidden} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			called := false
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				if r.URL.Path != "/my/local-app/projects/p1/clone-repositories" {
					t.Fatalf("unexpected path: %s", r.URL.Path)
				}
				w.WriteHeader(status)
				if status == http.StatusOK {
					_, _ = w.Write([]byte(`{"repositories":[]}`))
				} else {
					_, _ = w.Write([]byte(`{"message":"access denied"}`))
				}
			}))
			defer server.Close()
			client := apapi.NewClient(&auth.StoredCredentials{BackendURL: server.URL, AccessToken: "test-token"})
			_, err := CloneProject(client, &apapi.Project{ID: "p1", Name: "Inherited access"}, Options{WorkspaceRoot: t.TempDir()})
			if !called {
				t.Fatal("server authorization endpoint was not called")
			}
			if err == nil {
				t.Fatal("empty or forbidden clone must fail")
			}
			if status == http.StatusForbidden && !strings.Contains(err.Error(), "fetch clone repositories") {
				t.Fatalf("server denial was not preserved: %v", err)
			}
			if status == http.StatusOK && !strings.Contains(err.Error(), "no repositories configured") {
				t.Fatalf("inherited access was rejected: %v", err)
			}
		})
	}
}
