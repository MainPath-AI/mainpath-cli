package trytunnel

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
)

func privateConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
}

func TestConcurrentFirstCommandsReuseOneRegistration(t *testing.T) {
	privateConfig(t)
	var creates atomic.Int32
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		creates.Add(1)
		_, _ = fmt.Fprint(w, `{"url":"https://steady.trymainpath.com","token":"fixture-token"}`)
	}))
	defer backend.Close()
	type result struct {
		session Session
		err     error
	}
	results := make(chan result, 6)
	start := make(chan struct{})
	for range 6 {
		go func() {
			<-start
			session, err := Saved(context.Background(), backend.URL, "http://localhost:4321", false, "")
			results <- result{session, err}
		}()
	}
	close(start)
	for range 6 {
		got := <-results
		if got.err != nil || got.session.URL != "https://steady.trymainpath.com" {
			t.Fatalf("concurrent command did not reuse the saved registration: %v", got.err)
		}
	}
	if creates.Load() != 1 {
		t.Fatalf("concurrent commands created %d registrations", creates.Load())
	}
}

func TestSavedReusesPrivateRegistrationWithoutBackendRequest(t *testing.T) {
	privateConfig(t)
	creates := 0
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		creates++
		if r.Method != http.MethodPost || r.URL.Path != "/try/sessions" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = fmt.Fprint(w, `{"url":"https://steady.trymainpath.com","hostname":"steady.trymainpath.com","token":"fixture-private-token","expiresAt":null}`)
	}))
	defer backend.Close()
	first, err := Saved(context.Background(), backend.URL+"/", "http://LOCALHOST:80/", false, "")
	if err != nil {
		t.Fatal(err)
	}
	// A subsequent command can recover the exact credential even during an
	// outage. Reconnecting must not mint a different address.
	backend.Close()
	second, err := Saved(context.Background(), backend.URL, "http://localhost", false, "")
	if err != nil || first != second || creates != 1 {
		t.Fatalf("registration was not reused: equal=%v creates=%d err=%v", first == second, creates, err)
	}
	path, _, _, err := savedPath(backend.URL, "http://localhost")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var saved savedSession
	if err := json.Unmarshal(raw, &saved); err != nil || saved.Version != 1 || saved.Session != first {
		t.Fatal("saved credential format did not round trip")
	}
	if strings.Contains(filepath.Base(path), first.Token) {
		t.Fatal("credential appeared in the filename")
	}
	if runtime.GOOS != "windows" {
		info, _ := os.Stat(path)
		dirInfo, _ := os.Stat(filepath.Dir(path))
		if info.Mode().Perm() != 0o600 || dirInfo.Mode().Perm() != 0o700 {
			t.Fatalf("unsafe modes file=%o directory=%o", info.Mode().Perm(), dirInfo.Mode().Perm())
		}
	}
	other, _, _, _ := savedPath(backend.URL, "http://localhost:81")
	if other == path {
		t.Fatal("different origins must have separate registrations")
	}
	other, _, _, _ = savedPath("https://other.example", "http://localhost")
	if other == path {
		t.Fatal("different backends must have separate credentials")
	}
}

func TestSavedRotationRevokesPreviousAndExplicitRevokeRemovesCredential(t *testing.T) {
	privateConfig(t)
	creates := 0
	var revoked []string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/try/sessions" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		switch r.Method {
		case http.MethodPost:
			creates++
			_, _ = fmt.Fprintf(w, `{"url":"https://address%d.trymainpath.com","token":"fixture-token-%d"}`, creates, creates)
		case http.MethodDelete:
			revoked = append(revoked, r.Header.Get("Authorization"))
			if r.URL.RawQuery != "" {
				t.Error("revocation credential must not enter the URL")
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Error("unexpected method")
		}
	}))
	defer backend.Close()
	first, err := Saved(context.Background(), backend.URL, "http://localhost:4321", false, "")
	if err != nil {
		t.Fatal(err)
	}
	next, err := Saved(context.Background(), backend.URL, "http://localhost:4321", true, "")
	if err != nil || next.URL == first.URL || len(revoked) != 1 || revoked[0] != "Bearer "+first.Token {
		t.Fatalf("rotation did not revoke the previous registration: err=%v revocations=%d", err, len(revoked))
	}
	if err := RevokeSaved(context.Background(), backend.URL, "http://localhost:4321"); err != nil {
		t.Fatal(err)
	}
	path, _, _, _ := savedPath(backend.URL, "http://localhost:4321")
	if _, err := os.Stat(path); !os.IsNotExist(err) || len(revoked) != 2 || revoked[1] != "Bearer "+next.Token {
		t.Fatal("explicit revoke did not release and remove the saved registration")
	}
}

func TestSavedRotationKeepsPreviousCredentialWhenRevocationFails(t *testing.T) {
	privateConfig(t)
	creates := 0
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		creates++
		_, _ = fmt.Fprintf(w, `{"url":"https://address%d.trymainpath.com","token":"fixture-token-%d"}`, creates, creates)
	}))
	defer backend.Close()
	first, err := Saved(context.Background(), backend.URL, "http://localhost:4321", false, "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Saved(context.Background(), backend.URL, "http://localhost:4321", true, ""); err == nil {
		t.Fatal("failed revocation must not silently rotate")
	}
	restored, err := Saved(context.Background(), backend.URL, "http://localhost:4321", false, "")
	if err != nil || restored != first {
		t.Fatal("the previous credential was lost during a temporary failure")
	}
}

func TestSavedRejectsInvalidCredentialWithoutDisclosure(t *testing.T) {
	privateConfig(t)
	path, backend, origin, err := savedPath("https://api.example", "http://localhost:4321")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"session":{"token":"do-not-disclose-this-secret"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	_, _, err = loadSaved(path, backend, origin)
	if err == nil || strings.Contains(err.Error(), "do-not-disclose") {
		t.Fatal("invalid private data was accepted or disclosed")
	}
}

func TestNamedAddressIsOptionalAndReused(t *testing.T) {
	privateConfig(t)
	var bodies []string
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := ioReadAll(r)
		bodies = append(bodies, string(raw))
		if strings.Contains(string(raw), `"name"`) {
			_, _ = fmt.Fprint(w, `{"url":"https://example-workspace.trymainpath.com","hostname":"example-workspace.trymainpath.com","token":"named-token"}`)
			return
		}
		_, _ = fmt.Fprint(w, `{"url":"https://aabbccddeeff.trymainpath.com","token":"random-token"}`)
	}))
	defer backend.Close()
	random, err := Saved(context.Background(), backend.URL, "http://127.0.0.1:4096", false, "")
	if err != nil || random.URL != "https://aabbccddeeff.trymainpath.com" || strings.Contains(bodies[0], "name") {
		t.Fatalf("omitted name did not stay random: %v %s", err, bodies)
	}
	named, err := Saved(context.Background(), backend.URL, "http://127.0.0.1:4096", false, "example-workspace")
	if err != nil || named.URL != "https://example-workspace.trymainpath.com" {
		t.Fatalf("name was not requested: %v", err)
	}
	again, err := Saved(context.Background(), backend.URL, "http://127.0.0.1:4096", false, "example-workspace")
	posts := 0
	for _, body := range bodies {
		if strings.Contains(body, "{") {
			posts++
		}
	}
	if err != nil || again != named || posts != 2 {
		t.Fatalf("matching name was not reused: posts=%d err=%v", posts, err)
	}
}

func TestTakenNameLeavesTheSavedAddressUntouched(t *testing.T) {
	privateConfig(t)
	posts := 0
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("unexpected %s", r.Method)
		}
		posts++
		if posts == 1 {
			_, _ = fmt.Fprint(w, `{"url":"https://aabbccddeeff.trymainpath.com","token":"random-token"}`)
			return
		}
		w.WriteHeader(http.StatusConflict)
		_, _ = fmt.Fprint(w, `{"message":"taken"}`)
	}))
	defer backend.Close()
	first, err := Saved(context.Background(), backend.URL, "http://127.0.0.1:4096", false, "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = Saved(context.Background(), backend.URL, "http://127.0.0.1:4096", false, "opencode")
	if err == nil || !strings.Contains(err.Error(), "already taken") {
		t.Fatalf("taken name was accepted: %v", err)
	}
	kept, err := Saved(context.Background(), backend.URL, "http://127.0.0.1:4096", false, "")
	if err != nil || kept != first {
		t.Fatal("a taken name replaced the saved address")
	}
}

func ioReadAll(r *http.Request) ([]byte, error) {
	defer r.Body.Close()
	return io.ReadAll(io.LimitReader(r.Body, 1<<20))
}
