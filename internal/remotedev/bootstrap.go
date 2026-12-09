package remotedev

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

const (
	// MainPathExtensionID is the id code-server prints for the MainPath extension.
	MainPathExtensionID  = "doppelt-digital.application-platform"
	containerProjectRoot = "/home/coder/project"
	hostProjectRoot      = "/workspace"
)

// BootstrapRequest is what a workspace needs before code-server can show a
// project. The Toolbox used to do this itself. The CLI owns it so a Docker
// workspace and the desktop app share one path.
type BootstrapRequest struct {
	CloneURL      string
	Destination   string
	ExtensionVSIX string
	// Authorization is a Git HTTP header value, for example "Bearer …".
	// When empty and agent credentials are set, RunBootstrap asks the backend.
	Authorization string
	BackendURL    string
	WorkspaceID   string
	ComputerID    string
	AgentToken    string
	GitlabBaseURL string
	ContainerName string
}

// ShouldClone is true when a clone URL is set and the destination has no files yet.
func ShouldClone(cloneURL string, destinationEntries int) bool {
	return strings.TrimSpace(cloneURL) != "" && destinationEntries == 0
}

// CodeServerFolder maps a host path under /workspace to the folder code-server
// opens. The container bind-mounts /workspace at /home/coder/project.
func CodeServerFolder(destination string) string {
	dest := strings.TrimSpace(destination)
	if dest == "" || dest == hostProjectRoot {
		return containerProjectRoot
	}
	prefix := hostProjectRoot + "/"
	if strings.HasPrefix(dest, prefix) {
		return containerProjectRoot + strings.TrimPrefix(dest, hostProjectRoot)
	}
	return dest
}

// CodeServerRunArgs starts the browser VS Code container with the project folder open.
func CodeServerRunArgs(folder string) []string {
	open := strings.TrimSpace(folder)
	if open == "" {
		open = containerProjectRoot
	}
	return []string{
		"run", "-d",
		"--name", "mp-code-server",
		"--restart", "unless-stopped",
		"-p", "127.0.0.1:8080:8080",
		"-v", hostProjectRoot + ":" + containerProjectRoot,
		"codercom/code-server:latest",
		"--auth", "none",
		"--bind-addr", "0.0.0.0:8080",
		open,
	}
}

// CodeServerExtensionArgs installs a VSIX that is already inside the code-server container.
func CodeServerExtensionArgs(vsixPath string) []string {
	return []string{
		"exec",
		"mp-code-server",
		"code-server",
		"--install-extension",
		strings.TrimSpace(vsixPath),
	}
}

// ListExtensionsArgs is how a test or the workspace checks that the extension is visible.
func ListExtensionsArgs() []string {
	return []string{"exec", "mp-code-server", "code-server", "--list-extensions"}
}

// ExtensionListed reports whether code-server --list-extensions printed the MainPath extension.
func ExtensionListed(listOutput string) bool {
	for _, line := range strings.Split(listOutput, "\n") {
		if strings.TrimSpace(line) == MainPathExtensionID {
			return true
		}
	}
	return false
}

// GitCloneArgs never puts credentials in the process arguments or remote URL.
func GitCloneArgs(cloneURL, dest, _ string) []string {
	return []string{"clone", "--", strings.TrimSpace(cloneURL), dest}
}

// normalizeGitHeader adapts a PAT returned by the platform credential API to
// GitLab's Git Smart HTTP authentication. API requests keep their own Bearer
// authentication; only Git's transient extraHeader uses oauth2 HTTP Basic.
func normalizeGitHeader(authorization string) string {
	header := strings.TrimSpace(authorization)
	value := header
	if key, rest, found := strings.Cut(header, ":"); found {
		if !strings.EqualFold(strings.TrimSpace(key), "Authorization") {
			return header
		}
		value = strings.TrimSpace(rest)
	}
	if fields := strings.Fields(value); len(fields) == 2 && strings.EqualFold(fields[0], "Bearer") {
		encoded := base64.StdEncoding.EncodeToString([]byte("oauth2:" + fields[1]))
		return "Authorization: Basic " + encoded
	}
	if header != "" && !strings.Contains(header, ":") {
		return "Authorization: " + header
	}
	return header
}

// InstallExtensionCommands copies a host VSIX into code-server when needed,
// then installs it. A path that already lives in the container is installed directly.
func InstallExtensionCommands(localPath string, copyIntoContainer bool) [][]string {
	if !copyIntoContainer {
		return [][]string{CodeServerExtensionArgs(localPath)}
	}
	return [][]string{
		{"cp", localPath, "mp-code-server:/tmp/mainpath-extension.vsix"},
		CodeServerExtensionArgs("/tmp/mainpath-extension.vsix"),
	}
}

var (
	commandOutput = func(ctx context.Context, name string, args ...string) ([]byte, error) {
		return exec.CommandContext(ctx, name, args...).CombinedOutput()
	}
	extensionRetryDelay   = 3 * time.Second
	fetchGitAuthorization = FetchGitAuthorization
)

// FetchGitAuthorization asks the backend for the workspace user's Git credential.
// An empty result means the clone should proceed without a header.
func FetchGitAuthorization(ctx context.Context, backendURL, workspaceID, agentToken string, client *http.Client) (string, error) {
	return fetchGitCredential(ctx, backendURL, workspaceID, agentToken, "workspace-agent", "X-Workspace-Agent-Token", client)
}

func fetchGitCredential(ctx context.Context, backendURL, agentID, agentToken, kind, header string, client *http.Client) (string, error) {
	backendURL = strings.TrimRight(strings.TrimSpace(backendURL), "/")
	agentID = strings.TrimSpace(agentID)
	agentToken = strings.TrimSpace(agentToken)
	if backendURL == "" || agentID == "" || agentToken == "" {
		return "", nil
	}
	endpoint := backendURL + "/" + kind + "/" + url.PathEscape(agentID) + "/git-credential"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set(header, agentToken)
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	var resp *http.Response
	for attempt := 0; attempt < 3; attempt++ {
		resp, err = client.Do(req.Clone(ctx))
		temporary := err != nil || (resp != nil && (resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500))
		if !temporary || attempt == 2 {
			break
		}
		if resp != nil {
			resp.Body.Close()
		}
		timer := time.NewTimer(time.Duration(attempt+1) * 200 * time.Millisecond)
		select {
		case <-ctx.Done():
			timer.Stop()
			return "", ctx.Err()
		case <-timer.C:
		}
	}
	if err != nil {
		return "", fmt.Errorf("Git credential service unavailable")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("git credential: HTTP %d", resp.StatusCode)
	}
	var payload struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return "", err
	}
	token := strings.TrimSpace(payload.Token)
	if token == "" {
		return "", nil
	}
	return "Authorization: Bearer " + token, nil
}

func fetchAgentGitAuthorization(ctx context.Context, req BootstrapRequest) (string, error) {
	if req.WorkspaceID == "" && req.ComputerID == "" {
		return localGitAuthorization(ctx, req)
	}
	if req.WorkspaceID != "" {
		return fetchGitAuthorization(ctx, req.BackendURL, req.WorkspaceID, req.AgentToken, nil)
	}
	return fetchComputerGitAuthorization(ctx, req.BackendURL, req.ComputerID, req.AgentToken)
}
func fetchComputerGitAuthorization(ctx context.Context, backend, computer, token string) (string, error) {
	return fetchGitCredential(ctx, backend, computer, token, "computer-agent", "X-Computer-Agent-Token", nil)
}

// RunBootstrap preserves existing work and only succeeds for the requested
// checkout and a visibly installed MainPath extension.
func RunBootstrap(ctx context.Context, req BootstrapRequest) error {
	dest := strings.TrimSpace(req.Destination)
	if dest == "" {
		dest = hostProjectRoot + "/project"
	}
	if strings.TrimSpace(req.CloneURL) != "" {
		if err := EnsureCheckout(ctx, req, dest); err != nil {
			return err
		}
	}
	if strings.TrimSpace(req.ExtensionVSIX) == "" {
		return nil
	}
	return InstallExtension(ctx, req.ExtensionVSIX, req.ContainerName)
}

// EnsureCheckout validates origin even when the destination already exists.
// A foreign directory is left untouched and reported instead of silently used.
func EnsureCheckout(ctx context.Context, req BootstrapRequest, dest string) error {
	cloneURL := strings.TrimSpace(req.CloneURL)
	if !filepath.IsAbs(cloneURL) {
		parsed, err := url.Parse(cloneURL)
		if err != nil {
			return fmt.Errorf("invalid clone URL")
		}
		switch parsed.Scheme {
		case "http", "https", "git", "ssh":
		default:
			return fmt.Errorf("unsupported clone URL scheme")
		}
		if parsed.Host == "" {
			return fmt.Errorf("clone URL host is required")
		}
		if parsed.User != nil {
			if _, hasPassword := parsed.User.Password(); parsed.Scheme != "ssh" || hasPassword {
				return fmt.Errorf("clone URL must not contain credentials")
			}
		}
	}
	entries, err := os.ReadDir(dest)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read project directory: %w", err)
	}
	if len(entries) == 0 {
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return err
		}
		auth := strings.TrimSpace(req.Authorization)
		if auth == "" && trustedGitHost(cloneURL, req.GitlabBaseURL) {
			var err error
			auth, err = fetchAgentGitAuthorization(ctx, req)
			if err != nil {
				return fmt.Errorf("get Git credential: %w", err)
			}
		}
		cmd := exec.CommandContext(ctx, "git", GitCloneArgs(cloneURL, dest, "")...)
		cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		if auth != "" {
			// Environment config is transient and never written to .git/config.
			cmd.Env = append(cmd.Env,
				"GIT_CONFIG_COUNT=2", "GIT_CONFIG_KEY_0=http.extraHeader",
				"GIT_CONFIG_VALUE_0="+normalizeGitHeader(auth),
				"GIT_CONFIG_KEY_1=http.followRedirects", "GIT_CONFIG_VALUE_1=false")
		}
		if _, err := cmd.CombinedOutput(); err != nil {
			// Git output may echo credentials from credential helpers.
			return fmt.Errorf("clone failed: %w", err)
		}
	}
	root, err := exec.CommandContext(ctx, "git", "-C", dest, "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return fmt.Errorf("project directory is not a Git checkout")
	}
	actualRoot, _ := filepath.EvalSymlinks(strings.TrimSpace(string(root)))
	expectedRoot, _ := filepath.EvalSymlinks(dest)
	if actualRoot != expectedRoot {
		return fmt.Errorf("project directory is inside a different Git checkout")
	}
	origin, err := exec.CommandContext(ctx, "git", "-C", dest, "remote", "get-url", "origin").Output()
	if err != nil || canonicalGitRemote(string(origin)) != canonicalGitRemote(cloneURL) {
		return fmt.Errorf("project checkout origin does not match the requested repository")
	}
	if err := exec.CommandContext(ctx, "git", "-C", dest, "rev-parse", "--verify", "HEAD").Run(); err != nil {
		return fmt.Errorf("project checkout has no commit")
	}
	return configureAgentGitHelper(ctx, dest, req)
}

func trustedGitHost(cloneURL, base string) bool {
	if strings.TrimSpace(base) == "" {
		base = "https://gitlab.mainpath.ai"
	}
	clone, err := url.Parse(cloneURL)
	trusted, trustedErr := url.Parse(base)
	return err == nil && trustedErr == nil && clone.Scheme == trusted.Scheme &&
		(clone.Scheme == "https" || clone.Scheme == "http") &&
		strings.EqualFold(clone.Host, trusted.Host)
}

func canonicalGitRemote(raw string) string {
	value := strings.TrimSpace(raw)
	if parsed, err := url.Parse(value); err == nil && parsed.Host != "" {
		parsed.User = nil
		parsed.Host = strings.ToLower(parsed.Host)
		value = parsed.String()
	}
	return strings.TrimSuffix(strings.TrimRight(value, "/"), ".git")
}

// InstallExtension verifies code-server's list after installation; a zero exit
// status from an installer alone is insufficient proof that it is available.
func InstallExtension(ctx context.Context, vsix, container string) error {
	if container == "" {
		container = "mp-code-server"
	}
	localPath, copyIn, err := prepareExtension(ctx, vsix)
	if err != nil {
		return err
	}
	if copyIn {
		defer os.Remove(localPath)
	}
	commands := InstallExtensionCommands(localPath, copyIn)
	for i := range commands {
		for j := range commands[i] {
			commands[i][j] = strings.ReplaceAll(commands[i][j], "mp-code-server", container)
		}
	}
	var last error
	for attempt := 0; attempt < 20; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		last = nil
		for _, args := range commands {
			if _, err := commandOutput(ctx, "docker", args...); err != nil {
				last = fmt.Errorf("install MainPath extension: %w", err)
				break
			}
		}
		if last == nil {
			output, err := commandOutput(ctx, "docker", "exec", container, "code-server", "--list-extensions")
			if err == nil && ExtensionListed(string(output)) {
				return nil
			}
			last = fmt.Errorf("MainPath extension is absent from code-server")
		}
		if attempt == 19 {
			break
		}
		timer := time.NewTimer(extensionRetryDelay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return last
}

func prepareExtension(ctx context.Context, value string) (string, bool, error) {
	trimmed := strings.TrimSpace(value)
	if strings.HasPrefix(trimmed, "https://") || strings.HasPrefix(trimmed, "http://") {
		file, err := os.CreateTemp("", "mainpath-extension-*.vsix")
		if err != nil {
			return "", false, err
		}
		dest := file.Name()
		file.Close()
		if err := downloadFile(ctx, trimmed, dest); err != nil {
			os.Remove(dest)
			return "", false, err
		}
		return dest, true, nil
	}
	return trimmed, false, nil
}

func downloadFile(ctx context.Context, rawURL, dest string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("extension download: HTTP %d", resp.StatusCode)
	}
	file, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer file.Close()
	size, err := io.Copy(file, io.LimitReader(resp.Body, (200<<20)+1))
	if err != nil {
		return err
	}
	if size == 0 || size > 200<<20 {
		return fmt.Errorf("extension download has invalid size")
	}
	return nil
}

func directoryEntries(path string) int {
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	count := 0
	for _, entry := range entries {
		name := entry.Name()
		if name == "." || name == ".." {
			continue
		}
		count++
	}
	return count
}
