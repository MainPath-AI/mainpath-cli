package remotedev

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cgi"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
)

func isolateLocalCredentials(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("APPDATA", filepath.Join(home, "AppData"))
	t.Setenv("AP_GIT_TOKEN", "")
	t.Setenv("MP_USER_CONTEXT_FILE", "")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, "gitconfig"))
	t.Setenv("GIT_TERMINAL_PROMPT", "0")
	t.Setenv("MP_TEST_WORKSPACE_ID", "")
	t.Setenv("MP_TEST_COMPUTER_ID", "")
	t.Setenv("MP_TEST_AGENT_TOKEN", "")
}

type privateGitFixture struct {
	server           *httptest.Server
	current          atomic.Value
	renewals         atomic.Int32
	validationStatus atomic.Int32
	cloneRequests    atomic.Int32
	pushRequests     atomic.Int32
	rejectedBearer   atomic.Int32
}

func newPrivateGitFixture(t *testing.T) *privateGitFixture {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	bare := filepath.Join(root, "project.git")
	gitCommand(t, "init", "--bare", bare)
	gitCommand(t, "-C", bare, "config", "http.receivepack", "true")
	source := fixtureRepository(t)
	gitCommand(t, "-C", source, "push", bare, "HEAD:refs/heads/main")
	gitCommand(t, "-C", bare, "symbolic-ref", "HEAD", "refs/heads/main")
	fixture := &privateGitFixture{}
	fixture.current.Store("fixture-existing-token")
	backend := &cgi.Handler{Path: git, Args: []string{"http-backend"}, Dir: root, Env: []string{"GIT_PROJECT_ROOT=" + root, "GIT_HTTP_EXPORT_ALL=1"}, InheritEnv: []string{"PATH", "HOME"}}
	fixture.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/auth/gitlab/config" {
			writeJSON(w, map[string]string{"webOrigin": fixture.server.URL, "apiBaseUrl": fixture.server.URL + "/api/v4"})
			return
		}
		if r.URL.Path == "/my/gitlab-tokens/ensure-native-app" {
			if r.Header.Get("Authorization") != "Bearer fixture-user-login" {
				w.WriteHeader(401)
				return
			}
			id := fixture.renewals.Add(1)
			token := fmt.Sprintf("fixture-fresh-%d", id)
			fixture.current.Store(token)
			writeJSON(w, map[string]any{"token": token, "action": "created", "patExists": true})
			return
		}
		if r.URL.Path == "/api/v4/personal_access_tokens/self" {
			if status := fixture.validationStatus.Load(); status != 0 {
				w.WriteHeader(int(status))
				return
			}
			if r.Header.Get("PRIVATE-TOKEN") != fixture.current.Load().(string) {
				w.WriteHeader(401)
				return
			}
			writeJSON(w, map[string]any{"active": true, "revoked": false, "scopes": []string{"read_repository", "write_repository"}})
			return
		}
		if r.URL.Path == "/workspace-agent/fixture-workspace/git-credential" || r.URL.Path == "/computer-agent/fixture-computer/git-credential" {
			header := "X-Workspace-Agent-Token"
			if strings.HasPrefix(r.URL.Path, "/computer-agent/") {
				header = "X-Computer-Agent-Token"
			}
			if r.Header.Get(header) != "fixture-agent-identity" {
				w.WriteHeader(401)
				return
			}
			writeJSON(w, map[string]string{"token": fixture.current.Load().(string)})
			return
		}
		// GitLab Git Smart HTTP requires a PAT as an HTTP Basic password;
		// accepting Bearer here would hide a broken real-world first clone.
		if strings.HasPrefix(r.Header.Get("Authorization"), "Bearer ") {
			fixture.rejectedBearer.Add(1)
		}
		current := fixture.current.Load().(string)
		user, password, _ := r.BasicAuth()
		if user != "oauth2" || password != current {
			w.Header().Set("WWW-Authenticate", `Basic realm="private Git fixture"`)
			w.WriteHeader(401)
			return
		}
		if r.URL.Query().Get("service") == "git-upload-pack" || strings.HasSuffix(r.URL.Path, "/git-upload-pack") {
			fixture.cloneRequests.Add(1)
		}
		if r.URL.Query().Get("service") == "git-receive-pack" || strings.HasSuffix(r.URL.Path, "/git-receive-pack") {
			fixture.pushRequests.Add(1)
		}
		backend.ServeHTTP(w, r)
	}))
	t.Cleanup(fixture.server.Close)
	return fixture
}
func gitCommand(t *testing.T, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if out, err := exec.CommandContext(ctx, "git", args...).CombinedOutput(); err != nil {
		t.Fatalf("Git fixture failed: %v %s", err, out)
	}
}
func setUserContext(t *testing.T, backend string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "user.json")
	body, _ := json.Marshal(LocalUserContext{BackendURL: backend, AccessToken: "fixture-user-login"})
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MP_USER_CONTEXT_FILE", path)
}
func installGitHelperFixture(t *testing.T, base string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("POSIX Git helper subprocess fixture")
	}
	binary, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	directory := t.TempDir()
	script := "#!/bin/sh\nexec '" + strings.ReplaceAll(binary, "'", "'\\''") + "' -test.run '^TestLocalGitCredentialHelperProcess$' -- \"$@\"\n"
	if err := os.WriteFile(filepath.Join(directory, "mp"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("MP_TEST_GIT_HELPER", "1")
	t.Setenv("MP_GITLAB_URL", base)
	t.Setenv("MP_BACKEND_URL", base)
}

// Git invokes this subprocess through its real credential-helper protocol.
func TestLocalGitCredentialHelperProcess(t *testing.T) {
	if os.Getenv("MP_TEST_GIT_HELPER") != "1" {
		return
	}
	operation := os.Args[len(os.Args)-1]
	if err := GitCredential(context.Background(), operation, os.Stdin, os.Stdout, BootstrapRequest{GitlabBaseURL: os.Getenv("MP_GITLAB_URL"), BackendURL: os.Getenv("MP_BACKEND_URL"), WorkspaceID: os.Getenv("MP_TEST_WORKSPACE_ID"), ComputerID: os.Getenv("MP_TEST_COMPUTER_ID"), AgentToken: os.Getenv("MP_TEST_AGENT_TOKEN")}); err != nil {
		fmt.Fprintln(os.Stderr, "fixture credential failure")
		os.Exit(1)
	}
	os.Exit(0)
}
func TestLocalOnlyPrivateFirstCloneAndLaterPushWithoutAgentIdentity(t *testing.T) {
	isolateLocalCredentials(t)
	fixture := newPrivateGitFixture(t)
	setUserContext(t, fixture.server.URL)
	installGitHelperFixture(t, fixture.server.URL)
	destination := filepath.Join(t.TempDir(), "project")
	request := BootstrapRequest{CloneURL: fixture.server.URL + "/project.git", Destination: destination, BackendURL: fixture.server.URL, GitlabBaseURL: fixture.server.URL}
	if err := RunBootstrap(context.Background(), request); err != nil {
		t.Fatal(err)
	}
	if fixture.renewals.Load() != 1 {
		t.Fatalf("first clone should provision one local credential: %d", fixture.renewals.Load())
	}
	config, err := os.ReadFile(filepath.Join(destination, ".git", "config"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(config), "fixture-fresh-") || strings.Contains(string(config), "fixture-user-login") {
		t.Fatal("credential leaked into repository configuration")
	}
	// Revoke the stored native credential. The next real push must renew it,
	// without a computer/workspace agent or an extra CLI login.
	fixture.current.Store("expired-away")
	gitCommand(t, "-C", destination, "config", "user.name", "Fixture")
	gitCommand(t, "-C", destination, "config", "user.email", "fixture@example.invalid")
	if err := os.WriteFile(filepath.Join(destination, "change.txt"), []byte("private local change"), 0o600); err != nil {
		t.Fatal(err)
	}
	gitCommand(t, "-C", destination, "add", "change.txt")
	gitCommand(t, "-C", destination, "commit", "-m", "Local change")
	gitCommand(t, "-C", destination, "push", "origin", "HEAD:main")
	if fixture.cloneRequests.Load() == 0 || fixture.pushRequests.Load() == 0 || fixture.rejectedBearer.Load() != 0 {
		t.Fatal("clone/push did not use authenticated Git Smart HTTP Basic requests")
	}
	if fixture.renewals.Load() != 2 {
		t.Fatalf("expired push credential was not renewed exactly once: %d", fixture.renewals.Load())
	}
	path, err := projectclone.PlatformGitCredentialsPath()
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatal("local credential store is not private")
	}
}
func TestLocalStoredCredentialOutageDoesNotRotateOrCloneAnonymously(t *testing.T) {
	isolateLocalCredentials(t)
	fixture := newPrivateGitFixture(t)
	setUserContext(t, fixture.server.URL)
	if err := projectclone.SaveLocalGitAccessToken(fixture.server.URL, "fixture-existing-token"); err != nil {
		t.Fatal(err)
	}
	fixture.validationStatus.Store(503)
	destination := filepath.Join(t.TempDir(), "project")
	err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: fixture.server.URL + "/project.git", Destination: destination, BackendURL: fixture.server.URL, GitlabBaseURL: fixture.server.URL})
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("temporary failure lost: %v", err)
	}
	if fixture.renewals.Load() != 0 {
		t.Fatal("temporary validation outage caused rotation")
	}
	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatal("anonymous clone ran after credential outage")
	}
}
func TestConcurrentLocalRenewalsShareThePrivateStore(t *testing.T) {
	isolateLocalCredentials(t)
	fixture := newPrivateGitFixture(t)
	setUserContext(t, fixture.server.URL)
	if err := projectclone.SaveLocalGitAccessToken(fixture.server.URL, "expired"); err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	failures := make(chan error, 5)
	for range 5 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			_, err := localGitAuthorization(context.Background(), BootstrapRequest{BackendURL: fixture.server.URL, GitlabBaseURL: fixture.server.URL})
			failures <- err
		}()
	}
	workers.Wait()
	close(failures)
	for err := range failures {
		if err != nil {
			t.Fatal(err)
		}
	}
	if fixture.renewals.Load() != 1 {
		t.Fatalf("concurrent local operations rotated each other's credentials: %d", fixture.renewals.Load())
	}
}

func TestAgentPrivateFirstCloneAndLaterPushUsePATBasic(t *testing.T) {
	for _, kind := range []string{"workspace", "computer"} {
		t.Run(kind, func(t *testing.T) {
			isolateLocalCredentials(t)
			fixture := newPrivateGitFixture(t)
			installGitHelperFixture(t, fixture.server.URL)
			destination := filepath.Join(t.TempDir(), "project")
			request := BootstrapRequest{CloneURL: fixture.server.URL + "/project.git", Destination: destination, BackendURL: fixture.server.URL, GitlabBaseURL: fixture.server.URL, AgentToken: "fixture-agent-identity"}
			if kind == "workspace" {
				request.WorkspaceID = "fixture-workspace"
				t.Setenv("MP_TEST_WORKSPACE_ID", request.WorkspaceID)
			} else {
				request.ComputerID = "fixture-computer"
				t.Setenv("MP_TEST_COMPUTER_ID", request.ComputerID)
			}
			t.Setenv("MP_TEST_AGENT_TOKEN", request.AgentToken)
			if err := RunBootstrap(context.Background(), request); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Stat(filepath.Join(destination, "README.md")); err != nil {
				t.Fatal("private first clone did not populate project")
			}
			config, err := os.ReadFile(filepath.Join(destination, ".git/config"))
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(config), "fixture-existing-token") || strings.Contains(string(config), "fixture-agent-identity") || strings.Contains(string(config), "extraHeader") {
				t.Fatal("credential persisted in cloned project configuration")
			}
			gitCommand(t, "-C", destination, "config", "user.name", "Fixture")
			gitCommand(t, "-C", destination, "config", "user.email", "fixture@example.invalid")
			if err := os.WriteFile(filepath.Join(destination, "agent-change.txt"), []byte("agent private push"), 0o600); err != nil {
				t.Fatal(err)
			}
			gitCommand(t, "-C", destination, "add", "agent-change.txt")
			gitCommand(t, "-C", destination, "commit", "-m", "Agent change")
			gitCommand(t, "-C", destination, "push", "origin", "HEAD:main")
			if fixture.cloneRequests.Load() == 0 || fixture.pushRequests.Load() == 0 || fixture.rejectedBearer.Load() != 0 {
				t.Fatal("agent clone/push did not use Git Smart HTTP Basic")
			}
			if fixture.renewals.Load() != 0 {
				t.Fatal("agent flow incorrectly provisioned a local credential")
			}
		})
	}
}
