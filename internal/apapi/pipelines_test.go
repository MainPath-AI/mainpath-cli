package apapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestPreferredCommitPipeline(t *testing.T) {
	for _, tc := range []struct {
		name      string
		pipelines []RepositoryPipeline
		want      int
	}{
		{"green tag before active main", []RepositoryPipeline{{ID: 12, Ref: "0.0.2", Status: "success"}, {ID: 11, Ref: "main", Status: "running"}}, 11},
		{"latest main instead of an older retried main", []RepositoryPipeline{{ID: 8, Ref: "main"}, {ID: 12, Ref: "0.0.2"}, {ID: 11, Ref: "main"}}, 11},
		{"feature branch without main", []RepositoryPipeline{{ID: 12, Ref: "feat/onboarding"}, {ID: 11, Ref: "feat/onboarding"}}, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := preferredCommitPipeline(tc.pipelines).ID; got != tc.want {
				t.Fatalf("selected %d, want %d", got, tc.want)
			}
		})
	}
}

func TestWaitVerifiesMainInsteadOfSuccessfulTag(t *testing.T) {
	for _, status := range []string{"success", "failed", "canceled", "skipped", "unknown", "running", "manual"} {
		t.Run(status, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			var requestedMain atomic.Bool
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				if r.URL.Path == "/my/projects/project/repositories/homepage/pipelines" {
					if r.URL.Query().Get("sha") != "tested-sha" {
						t.Error("missing exact SHA filter")
					}
					json.NewEncoder(w).Encode(RepositoryPipelineList{Pipelines: []RepositoryPipeline{{ID: 12, Ref: "0.0.2", SHA: "tested-sha", Status: "success"}, {ID: 11, Ref: "main", SHA: "tested-sha", Status: status}}})
					return
				}
				requestedMain.Store(r.URL.Path == "/my/projects/project/repositories/homepage/pipelines/11")
				json.NewEncoder(w).Encode(RepositoryPipelineDetail{Pipeline: RepositoryPipeline{ID: 11, Ref: "main", SHA: "tested-sha", Status: status}})
				if status == "running" || status == "manual" {
					cancel()
				}
			}))
			defer srv.Close()
			client := NewClient(&auth.StoredCredentials{BackendURL: srv.URL, APIKey: "test"})
			_, err := client.WaitForRepositoryPipeline(ctx, "project", "homepage", "tested-sha", time.Second)
			if !requestedMain.Load() {
				t.Fatal("wait inspected a tag pipeline instead of main")
			}
			if (err == nil) != (status == "success") {
				t.Fatalf("status %s returned error %v", status, err)
			}
		})
	}
}

func TestWaitRejectsDifferentCommit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/my/projects/project/repositories/homepage/pipelines" {
			json.NewEncoder(w).Encode(RepositoryPipelineList{Pipelines: []RepositoryPipeline{{ID: 11, Ref: "main", SHA: "tested-sha"}}})
			return
		}
		json.NewEncoder(w).Encode(RepositoryPipelineDetail{Pipeline: RepositoryPipeline{ID: 11, SHA: "other-sha", Status: "success"}})
	}))
	defer srv.Close()
	client := NewClient(&auth.StoredCredentials{BackendURL: srv.URL, APIKey: "test"})
	if _, err := client.WaitForRepositoryPipeline(context.Background(), "project", "homepage", "tested-sha", time.Second); err == nil {
		t.Fatal("accepted a different commit")
	}
}
