package remotedev

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGitCredentialServesOnlyConfiguredHost(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Header.Get("X-Workspace-Agent-Token") != "agent" {
			t.Error("missing agent authentication")
		}
		_, _ = io.WriteString(w, `{"token":"fixture-token"}`)
	}))
	defer server.Close()
	req := BootstrapRequest{BackendURL: server.URL, WorkspaceID: "ws", AgentToken: "agent", GitlabBaseURL: "https://gitlab.mainpath.ai"}
	var output strings.Builder
	if err := GitCredential(context.Background(), "get", strings.NewReader("protocol=https\nhost=external.invalid\n\n"), &output, req); err != nil {
		t.Fatal(err)
	}
	if calls != 0 || output.Len() != 0 {
		t.Fatal("credential requested for external host")
	}
	if err := GitCredential(context.Background(), "get", strings.NewReader("protocol=https\nhost=gitlab.mainpath.ai\n\n"), &output, req); err != nil {
		t.Fatal(err)
	}
	if output.String() != "username=oauth2\npassword=fixture-token\n\n" || calls != 1 {
		t.Fatal("Git credential protocol response missing")
	}
}
func TestCredentialServiceTransientFailureRetriesAndNeverBecomesAnonymous(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { calls++; w.WriteHeader(http.StatusServiceUnavailable) }))
	defer server.Close()
	header, err := FetchGitAuthorization(context.Background(), server.URL, "ws", "agent", server.Client())
	if err == nil || header != "" || calls != 3 {
		t.Fatalf("unexpected transient credential handling: calls=%d header empty=%v error=%v", calls, header == "", err)
	}
}
