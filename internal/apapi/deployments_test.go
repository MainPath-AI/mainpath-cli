package apapi

import (
	"context"
	"encoding/json"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRolloutUsesExplicitVersionAndWaitsForGitops(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		switch r.Method {
		case "POST":
			if r.URL.Path != "/my/projects/demo/environments/prod/rollout" {
				t.Errorf("path %s", r.URL.Path)
			}
			var req RolloutRequest
			json.NewDecoder(r.Body).Decode(&req)
			if req.Version != "1.2.3" || req.RepositoryName != "app" {
				t.Errorf("request %+v", req)
			}
			w.Write([]byte(`{"pipelineId":42,"projectRef":"gitops/demo"}`))
		case "GET":
			if r.URL.Query().Get("projectRef") != "gitops/demo" {
				t.Errorf("missing GitOps project ref")
			}
			w.Write([]byte(`{"status":"success"}`))
		}
	}))
	defer server.Close()
	client := NewClient(&auth.StoredCredentials{BackendURL: server.URL, AccessToken: "test-token"})
	rollout, err := client.RolloutProject("demo", "prod", RolloutRequest{RepositoryName: "app", Version: "1.2.3"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = client.WaitForDeployment(context.Background(), "demo", rollout)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls %d", calls)
	}
}
func TestRolloutRejectsMissingVersionAndInvalidEnvironment(t *testing.T) {
	client := NewClient(nil)
	for _, env := range []string{"prod", "stores", "../prod"} {
		_, err := client.RolloutProject("demo", env, RolloutRequest{RepositoryName: "app"})
		if err == nil {
			t.Fatalf("accepted invalid rollout %q", env)
		}
	}
}
