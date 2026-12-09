package projectclone

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

func TestGitHostPreflightIsCredentialFreeAndNamesUnreachableHost(t *testing.T) {
	var count int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count++
		if r.URL.Path != "/" || r.Method != "HEAD" || r.Header.Get("Authorization") != "" {
			t.Error("probe sent repository information")
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()
	remote, _ := url.Parse(server.URL + "/private/path")
	remote.User = url.UserPassword("name", "fixture-secret")
	repos := []apapi.ProjectCloneRepository{{Name: "one", CloneURL: remote.String()}, {Name: "two", CloneURL: remote.String()}}
	if err := checkGitHosts("unused", repos); err != nil || count != 1 {
		t.Fatalf("want exactly one reachable origin, got %d, %v", count, err)
	}
	server.Close()
	err := checkGitHosts("unused", repos)
	if err == nil || !strings.Contains(err.Error(), remote.Host) || strings.Contains(err.Error(), "fixture-secret") {
		t.Fatalf("unsafe or unhelpful network diagnosis: %v", err)
	}
}
