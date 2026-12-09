package remotedev

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestShouldCloneOnlyWhenDestinationIsEmpty(t *testing.T) {
	if !ShouldClone("https://gitlab.mainpath.ai/org/app.git", 0) {
		t.Fatal("empty destination should clone")
	}
	if ShouldClone("https://gitlab.mainpath.ai/org/app.git", 2) {
		t.Fatal("existing checkout must stay")
	}
	if ShouldClone("  ", 0) {
		t.Fatal("missing clone URL must not clone")
	}
}

func TestCodeServerExtensionArgs(t *testing.T) {
	args := CodeServerExtensionArgs(" /opt/mainpath.vsix ")
	want := "exec mp-code-server code-server --install-extension /opt/mainpath.vsix"
	if got := strings.Join(args, " "); got != want {
		t.Fatalf("got %q", got)
	}
}

func TestCodeServerOpensTheClonedProject(t *testing.T) {
	folder := CodeServerFolder("/workspace/demo-app")
	if folder != "/home/coder/project/demo-app" {
		t.Fatalf("folder %q", folder)
	}
	if CodeServerFolder("") != "/home/coder/project" {
		t.Fatal("empty destination stays on the volume root")
	}
	args := CodeServerRunArgs(folder)
	if args[len(args)-1] != "/home/coder/project/demo-app" {
		t.Fatalf("code-server folder %q", args[len(args)-1])
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "-v /workspace:/home/coder/project") {
		t.Fatalf("missing mount: %s", joined)
	}
}

func TestExtensionListed(t *testing.T) {
	output := "ms-python.python\ndoppelt-digital.application-platform\n"
	if !ExtensionListed(output) {
		t.Fatal("MainPath extension should be visible")
	}
	if ExtensionListed("ms-python.python\n") {
		t.Fatal("unrelated extensions do not count")
	}
	if strings.Join(ListExtensionsArgs(), " ") != "exec mp-code-server code-server --list-extensions" {
		t.Fatal("list command")
	}
}

func fixtureRepository(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for _, args := range [][]string{
		{"init", "--initial-branch=main", root},
		{"-C", root, "config", "user.name", "Fixture"},
		{"-C", root, "config", "user.email", "fixture@example.invalid"},
	} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("fixture: %v %s", err, out)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"-C", root, "add", "README.md"}, {"-C", root, "commit", "-m", "Fixture"}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("fixture: %v %s", err, out)
		}
	}
	return root
}

func TestBootstrapClonesThenVerifiesExtension(t *testing.T) {
	dest := filepath.Join(t.TempDir(), "project")
	origin := fixtureRepository(t)
	var commands []string
	original := commandOutput
	t.Cleanup(func() { commandOutput = original })
	commandOutput = func(_ context.Context, name string, args ...string) ([]byte, error) {
		commands = append(commands, name+" "+strings.Join(args, " "))
		if strings.Contains(strings.Join(args, " "), "--list-extensions") {
			return []byte(MainPathExtensionID + "\n"), nil
		}
		return nil, nil
	}
	vsix := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("vsix")) }))
	defer vsix.Close()
	if err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: origin, Destination: dest, ExtensionVSIX: vsix.URL + "/extension.vsix"}); err != nil {
		t.Fatal(err)
	}
	if len(commands) != 3 || !strings.Contains(commands[2], "--list-extensions") {
		t.Fatalf("extension not verified: %v", commands)
	}
	if _, err := os.Stat(filepath.Join(dest, "README.md")); err != nil {
		t.Fatal(err)
	}
	// Existing local edits and commits are not pulled, reset or replaced.
	if err := os.WriteFile(filepath.Join(dest, "keep"), []byte("local"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: origin, Destination: dest}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dest, "keep")); err != nil {
		t.Fatal(err)
	}
}

func TestBootstrapRejectsForeignDirectoryAndOrigin(t *testing.T) {
	origin := fixtureRepository(t)
	dest := t.TempDir()
	if err := os.WriteFile(filepath.Join(dest, "keep"), []byte("local"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: origin, Destination: dest}); err == nil {
		t.Fatal("non-checkout accepted")
	}
	if _, err := os.Stat(filepath.Join(dest, "keep")); err != nil {
		t.Fatal(err)
	}
	dest = filepath.Join(t.TempDir(), "project")
	if err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: origin, Destination: dest}); err != nil {
		t.Fatal(err)
	}
	if err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: fixtureRepository(t), Destination: dest}); err == nil {
		t.Fatal("wrong repository accepted")
	}
}

func TestBootstrapRejectsFailedCloneAndMissingExtension(t *testing.T) {
	if err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: filepath.Join(t.TempDir(), "missing"), Destination: filepath.Join(t.TempDir(), "project")}); err == nil {
		t.Fatal("failed clone accepted")
	}
	original, delay := commandOutput, extensionRetryDelay
	t.Cleanup(func() { commandOutput = original; extensionRetryDelay = delay })
	extensionRetryDelay = 0
	commandOutput = func(context.Context, string, ...string) ([]byte, error) { return []byte("unrelated.extension\n"), nil }
	if err := InstallExtension(context.Background(), "/inside/extension.vsix", ""); err == nil {
		t.Fatal("missing MainPath extension accepted")
	}
	commandOutput = func(context.Context, string, ...string) ([]byte, error) { return nil, fmt.Errorf("docker unavailable") }
	if err := InstallExtension(context.Background(), "/inside/extension.vsix", ""); err == nil {
		t.Fatal("failed installer accepted")
	}
}

func TestCloneDoesNotExposeTokenOrSendItToAnExternalHost(t *testing.T) {
	args := strings.Join(GitCloneArgs("https://gitlab.mainpath.ai/org/repo.git", "/workspace/repo", "Bearer secret"), " ")
	if strings.Contains(args, "secret") {
		t.Fatal("token in process arguments")
	}
	if trustedGitHost("https://github.com/org/repo.git", "https://gitlab.mainpath.ai") {
		t.Fatal("external host trusted")
	}
	if trustedGitHost("https://gitlab.mainpath.ai.evil.invalid/repo.git", "https://gitlab.mainpath.ai") {
		t.Fatal("host suffix trusted")
	}
	if !trustedGitHost("https://gitlab.mainpath.ai/org/repo.git", "https://gitlab.mainpath.ai") {
		t.Fatal("platform host not trusted")
	}
}

func TestBootstrapDoesNotCloneAnonymouslyAfterCredentialFailure(t *testing.T) {
	original := fetchGitAuthorization
	t.Cleanup(func() { fetchGitAuthorization = original })
	fetchGitAuthorization = func(context.Context, string, string, string, *http.Client) (string, error) {
		return "", fmt.Errorf("git credential: HTTP 503")
	}
	dest := filepath.Join(t.TempDir(), "project")
	err := RunBootstrap(context.Background(), BootstrapRequest{CloneURL: "https://gitlab.mainpath.ai/org/repo.git", Destination: dest, WorkspaceID: "ws", AgentToken: "agent", BackendURL: "https://api.mainpath.ai"})
	if err == nil || !strings.Contains(err.Error(), "503") {
		t.Fatalf("credential failure lost: %v", err)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("clone ran after credential failure")
	}
}

func TestFetchGitAuthorization(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Workspace-Agent-Token") != "agent" {
			t.Errorf("token header")
		}
		if r.URL.Path != "/workspace-agent/ws-1/git-credential" {
			t.Errorf("path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"token":"git-secret"}`))
	}))
	defer server.Close()
	got, err := FetchGitAuthorization(context.Background(), server.URL, "ws-1", "agent", server.Client())
	if err != nil {
		t.Fatal(err)
	}
	if got != "Authorization: Bearer git-secret" {
		t.Fatalf("authorization mismatch")
	}
}

func TestNormalizeGitHeaderUsesPATBasicOnlyForGit(t *testing.T) {
	basic := "Authorization: Basic " + base64.StdEncoding.EncodeToString([]byte("oauth2:fixture-token"))
	for _, input := range []string{"Bearer fixture-token", "Authorization: Bearer fixture-token", "authorization: bearer fixture-token"} {
		if actual := normalizeGitHeader(input); actual != basic {
			t.Errorf("Git PAT header was not adapted for input scheme %q", strings.Fields(input)[0])
		}
	}
	for _, input := range []string{"", basic, "X-Custom: existing-value"} {
		if normalizeGitHeader(input) != input {
			t.Fatal("unrelated or already-Basic header changed")
		}
	}
}
