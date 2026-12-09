package runlocal

import (
	"errors"
	"net"
	"testing"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestWaitTCPReturnsWhenThePortOpens(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	port := ln.Addr().(*net.TCPAddr).Port
	start := time.Now()
	if !waitTCP(port, 2*time.Second) {
		t.Fatal("expected the open port to be noticed")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("wait took too long")
	}
}

func TestReadyTokenStaysForTheNextRun(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	first, err := credentialsForAnnounce("setup-token")
	if err != nil || first == nil || first.APIKey != "setup-token" {
		t.Fatalf("first run: %+v %v", first, err)
	}
	second, err := credentialsForAnnounce("")
	if err != nil || second == nil || second.APIKey != "setup-token" {
		t.Fatalf("second run lost the saved login: %+v %v", second, err)
	}
}

func TestReadyTokenDoesNotReplaceAStoredLogin(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := auth.SaveCredentials(&auth.StoredCredentials{
		BackendURL: "https://api.mainpath.ai",
		APIKey:     "stored-login",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := credentialsForAnnounce("one-time")
	if err != nil || got == nil || got.APIKey != "stored-login" {
		t.Fatalf("stored login was replaced: %+v %v", got, err)
	}
}

func TestWaitTCPGivesUp(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	ln.Close()
	if waitTCP(port, 700*time.Millisecond) {
		t.Fatal("expected a closed port to time out")
	}
}

func TestLocalRunPreviewURLsUsesThePublicAddressWhenAvailable(t *testing.T) {
	got := localRunPreviewURLs(3040, " https://bright-river.trymainpath.com ")
	if len(got) != 1 || got[0] != "https://bright-river.trymainpath.com" {
		t.Fatalf("urls = %#v", got)
	}
}

func TestLocalRunPreviewURLsFallsBackToLocalhost(t *testing.T) {
	got := localRunPreviewURLs(3040, "")
	if len(got) != 1 || got[0] != "http://localhost:3040/" {
		t.Fatalf("urls = %#v", got)
	}
}

type stubProjects struct {
	project *apapi.Project
	err     error
}

func (s stubProjects) ResolveProject(string) (*apapi.Project, error) {
	return s.project, s.err
}

func TestResolveAnnounceProjectIDUsesTheApiID(t *testing.T) {
	got := resolveAnnounceProjectID(stubProjects{
		project: &apapi.Project{ID: "2efdb678-02fc-404e-b497-cfabaddccdea", Slug: "flow-expo"},
	}, "flow-expo")
	if got != "2efdb678-02fc-404e-b497-cfabaddccdea" {
		t.Fatalf("id = %q", got)
	}
}

func TestResolveAnnounceProjectIDKeepsTheRefWhenLookupFails(t *testing.T) {
	got := resolveAnnounceProjectID(stubProjects{err: errors.New("offline")}, "flow-expo")
	if got != "flow-expo" {
		t.Fatalf("id = %q", got)
	}
}
