package remotedev

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
)

// Manifest is shared by a cloud workspace and the Toolbox's local project list.
// It contains project descriptions and paths, never credentials.
type Manifest struct {
	PrimaryProjectID string           `json:"primaryProjectId"`
	ExtensionVSIX    string           `json:"extensionVSIX"`
	GitlabBaseURL    string           `json:"gitlabBaseUrl"`
	OrganizationName string           `json:"organizationName"`
	OrganizationSlug string           `json:"organizationSlug"`
	UserName         string           `json:"userName"`
	PublicHostname   string           `json:"publicHostname"`
	Projects         []ManagedProject `json:"projects"`
}
type ManagedProject struct {
	ProjectID     string                         `json:"projectId"`
	ProjectSlug   string                         `json:"projectSlug"`
	ProjectName   string                         `json:"projectName"`
	WorkspaceRoot string                         `json:"workspaceRoot"`
	Repositories  []apapi.ProjectCloneRepository `json:"repositories"`
}
type ProjectInstance struct {
	ProjectID        string `json:"projectId"`
	ProjectSlug      string `json:"projectSlug"`
	UpstreamPort     int    `json:"upstreamPort"`
	Status           string `json:"status"`
	URL              string `json:"url"`
	WorkspacePath    string `json:"workspacePath"`
	LastError        string `json:"lastError,omitempty"`
	ExtensionReady   bool   `json:"extensionReady"`
	ContainerName    string `json:"containerName,omitempty"`
	AgentContextPath string `json:"-"`
}
type ManagerOptions struct {
	Config        Config
	Listen        string
	WorkspaceRoot string
	ProjectsFile  string
	ExtensionVSIX string
	NativeSidecar string
	// AutoStart only starts the backend's explicit primary project, never every assignment.
	AutoStart bool
	Driver    ProjectDriver
	Setup     func(string, []projectclone.RepositoryResult) error
}

// ProjectDriver owns code-server process/container lifecycle. The manager owns
// cloning, authorization, selection, status and routing for both client types.
type ProjectDriver interface {
	Start(context.Context, ManagedProject, string, string) (*ProjectInstance, error)
	Stop(context.Context, *ProjectInstance) error
}
type Manager struct {
	opts            ManagerOptions
	mu              sync.RWMutex
	operations      sync.Mutex
	manifest        Manifest
	instances       map[string]*ProjectInstance
	proxies         map[string]*httputil.ReverseProxy
	server          *http.Server
	driver          ProjectDriver
	ctx             context.Context
	lastError       string
	tunnelConnected bool
	cancel          context.CancelFunc
	closeOnce       sync.Once
	closed          chan struct{}
	closeError      error
	allowedHosts    map[string]bool
	startJobs       map[string]context.CancelFunc
}

func NewManager(opts ManagerOptions) *Manager {
	if opts.Listen == "" {
		opts.Listen = "127.0.0.1:9400"
	}
	if opts.WorkspaceRoot == "" {
		opts.WorkspaceRoot = "/workspace"
	}
	driver := opts.Driver
	if driver == nil {
		driver = &codeServerDriver{processes: map[string]*managedCodeServerProcess{}, config: opts.Config}
	}
	return &Manager{opts: opts, instances: map[string]*ProjectInstance{}, proxies: map[string]*httputil.ReverseProxy{}, driver: driver, ctx: context.Background(), closed: make(chan struct{}), allowedHosts: localHosts(), startJobs: map[string]context.CancelFunc{}}
}
func (m *Manager) Start(ctx context.Context) (string, error) {
	m.ctx, m.cancel = context.WithCancel(ctx)
	ctx = m.ctx
	listener, err := net.Listen("tcp", m.opts.Listen)
	if err != nil {
		return "", err
	}
	m.server = &http.Server{Handler: m, ReadHeaderTimeout: 15 * time.Second}
	go func() { _ = m.server.Serve(listener) }()
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = m.Close(shutdown)
	}()

	// Keep the overview available even during an API outage; no anonymous clone fallback.
	if err := m.Refresh(ctx); err != nil {
		m.setError(err)
	}
	go m.syncLoop(ctx)

	return "http://" + listener.Addr().String(), nil
}

// Close completes cleanup before the CLI process can exit.
func (m *Manager) Close(ctx context.Context) error {
	m.closeOnce.Do(func() {
		if m.cancel != nil {
			m.cancel()
		}
		if m.server != nil {
			m.closeError = m.server.Shutdown(ctx)
		}
		m.operations.Lock()
		m.mu.RLock()
		instances := make([]ProjectInstance, 0, len(m.instances))
		for _, instance := range m.instances {
			instances = append(instances, *instance)
		}
		m.mu.RUnlock()
		for i := range instances {
			if err := m.driver.Stop(ctx, &instances[i]); err != nil && m.closeError == nil {
				m.closeError = err
			}
		}
		m.operations.Unlock()
		close(m.closed)
	})
	select {
	case <-m.closed:
		return m.closeError
	case <-ctx.Done():
		return ctx.Err()
	}
}

func localHosts() map[string]bool {
	hosts := map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true}
	if name, err := os.Hostname(); err == nil {
		hosts[strings.ToLower(name)] = true
		hosts[strings.ToLower(name)+".local"] = true
	}
	if addresses, err := net.InterfaceAddrs(); err == nil {
		for _, address := range addresses {
			if network, ok := address.(*net.IPNet); ok {
				hosts[network.IP.String()] = true
			}
		}
	}
	return hosts
}
func (m *Manager) allowedHost(raw string) bool {
	parsed, err := url.Parse("http://" + raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return false
	}
	host := strings.ToLower(parsed.Hostname())
	if m.allowedHosts[host] {
		return true
	}
	m.mu.RLock()
	public := m.manifest.PublicHostname
	m.mu.RUnlock()
	return public != "" && strings.EqualFold(raw, public)
}

func (m *Manager) setError(err error) { m.mu.Lock(); defer m.mu.Unlock(); m.lastError = err.Error() }
func (m *Manager) Refresh(ctx context.Context) error {
	var manifest Manifest
	if m.opts.ProjectsFile != "" {
		data, err := os.ReadFile(m.opts.ProjectsFile)
		if err != nil {
			return fmt.Errorf("read project manifest: %w", err)
		}
		if err := json.Unmarshal(data, &manifest); err != nil {
			return fmt.Errorf("invalid project manifest: %w", err)
		}
	} else {
		if err := m.agentRequest(ctx, "GET", "config", nil, &manifest); err != nil {
			return err
		}
	}
	if m.opts.ExtensionVSIX != "" {
		manifest.ExtensionVSIX = m.opts.ExtensionVSIX
	}
	seen := map[string]bool{}
	slugs := map[string]bool{}
	for _, p := range manifest.Projects {
		if p.ProjectID == "" || !safeSegment(p.ProjectSlug) || seen[p.ProjectID] || slugs[p.ProjectSlug] {
			return fmt.Errorf("invalid or duplicate project in agent manifest")
		}
		seen[p.ProjectID] = true
		slugs[p.ProjectSlug] = true
	}
	m.mu.Lock()
	m.manifest = manifest
	m.lastError = ""
	revoked := make([]ProjectInstance, 0)
	for id, instance := range m.instances {
		if !seen[id] {
			revoked = append(revoked, *instance)
			delete(m.instances, id)
			delete(m.proxies, id)
		}
	}
	for id, cancel := range m.startJobs {
		if !seen[id] {
			cancel()
		}
	}
	m.mu.Unlock()
	// Routing is revoked before waiting for a clone/start to stop. The per-job
	// context also prevents a revoked project from being published after cloning.
	if len(revoked) > 0 {
		m.operations.Lock()
		defer m.operations.Unlock()
		for i := range revoked {
			if err := m.driver.Stop(ctx, &revoked[i]); err != nil {
				return fmt.Errorf("stop revoked project: %w", err)
			}
		}
	}

	return nil
}
func (m *Manager) syncLoop(ctx context.Context) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	for {
		if m.opts.Config.AgentToken != "" {
			m.heartbeat(ctx)
		}
		m.checkHealth(ctx)
		if m.opts.AutoStart {
			m.mu.RLock()
			id := m.manifest.PrimaryProjectID
			m.mu.RUnlock()
			if id != "" {
				if _, err := m.StartProject(ctx, id); err != nil {
					m.setError(err)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := m.Refresh(ctx); err != nil {
				m.setError(err)
			}
		}
	}
}
func (m *Manager) heartbeat(ctx context.Context) {
	var response struct {
		Pending []ManagedProject `json:"pendingCloneProjects"`
	}
	err := m.agentRequest(ctx, "POST", "heartbeat", map[string]any{"agentToken": m.opts.Config.AgentToken, "version": "mp-cli", "remoteDevEnabled": true, "operatingSystem": runtime.GOOS}, &response)
	if err != nil {
		m.setError(err)
		return
	}
	for _, p := range response.Pending {
		// Pending clone operations are explicit customer actions. Validate against the current assignment.
		m.mu.RLock()
		assigned := false
		for _, entry := range m.manifest.Projects {
			if entry.ProjectID == p.ProjectID {
				assigned = true
				break
			}
		}
		m.mu.RUnlock()
		if !assigned {
			continue
		}
		m.operations.Lock()
		err := m.prepareProject(ctx, p)
		m.operations.Unlock()
		if err != nil {
			m.setError(err)
			continue
		}
		_ = m.agentRequest(ctx, "POST", "clone-complete", map[string]string{"projectId": p.ProjectID}, nil)
	}
}
func (m *Manager) agentRequest(ctx context.Context, method, path string, body any, out any) error {
	cfg := m.opts.Config
	id, kind, header := cfg.WorkspaceID, "workspace-agent", "X-Workspace-Agent-Token"
	if id == "" {
		id, kind, header = cfg.ComputerID, "computer-agent", "X-Computer-Agent-Token"
	}
	if id == "" || cfg.AgentToken == "" {
		return fmt.Errorf("agent identity is required")
	}
	endpoint := strings.TrimRight(cfg.BackendURL, "/") + "/" + kind + "/" + url.PathEscape(id) + "/" + path
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = strings.NewReader(string(data))
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, reader)
	if err != nil {
		return err
	}
	req.Header.Set(header, cfg.AgentToken)
	req.Header.Set("Content-Type", "application/json")
	client := cfg.HTTP
	if client == nil {
		client = &http.Client{Timeout: 20 * time.Second}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("agent API unavailable: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("agent %s: HTTP %d", path, resp.StatusCode)
	}
	if out != nil {
		return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
	}
	return nil
}
func safeSegment(value string) bool {
	return value != "" && value != "." && value != ".." && !strings.ContainsAny(value, "/\\\x00")
}
func (m *Manager) projectPath(p ManagedProject) string {
	// Local manifests supply canonical paths. Backend workspace roots are home-relative;
	// cloud images use their explicit mounted workspace root instead.
	if m.opts.ProjectsFile != "" && p.WorkspaceRoot != "" {
		return filepath.Clean(p.WorkspaceRoot)
	}
	return filepath.Join(m.opts.WorkspaceRoot, p.ProjectSlug)
}
func (m *Manager) prepareProject(ctx context.Context, p ManagedProject) error {
	root := m.projectPath(p)
	if len(p.Repositories) == 0 {
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			return fmt.Errorf("project has no clone repositories or existing local directory")
		}
		return nil
	}
	m.mu.RLock()
	gitlabBase := m.manifest.GitlabBaseURL
	m.mu.RUnlock()
	var results []projectclone.RepositoryResult
	for _, repo := range p.Repositories {
		rel := repo.RelativePath
		if rel == "" {
			rel = projectclone.LocalRepositoryRelativePath(repo)
		}
		if !safeRelativePath(rel) {
			return fmt.Errorf("invalid repository destination")
		}
		cloneURL := strings.TrimSpace(repo.CloneURL)
		if cloneURL == "" {
			return fmt.Errorf("repository %s has no clone URL", repo.Name)
		}
		req := BootstrapRequest{CloneURL: cloneURL, Destination: filepath.Join(root, filepath.FromSlash(rel)), BackendURL: m.opts.Config.BackendURL, WorkspaceID: m.opts.Config.WorkspaceID, ComputerID: m.opts.Config.ComputerID, AgentToken: m.opts.Config.AgentToken, GitlabBaseURL: gitlabBase}
		// Desktop projects are already cloned through the CLI's authenticated clone command.
		if err := RunBootstrap(ctx, req); err != nil {
			return fmt.Errorf("prepare %s: %w", repo.Name, err)
		}
		results = append(results, projectclone.RepositoryResult{Name: repo.Name, Path: rel, Action: projectclone.ActionCloned})
	}
	if m.opts.Setup != nil {
		return m.opts.Setup(root, results)
	}
	_, err := projectclone.SetupProject(root, results, func(string) {})
	return err
}
func safeRelativePath(path string) bool {
	clean := filepath.Clean(filepath.FromSlash(path))
	return path != "" && !filepath.IsAbs(clean) && clean != "." && clean != ".." && !strings.HasPrefix(clean, ".."+string(filepath.Separator))
}
func (m *Manager) StartProject(ctx context.Context, ref string) (*ProjectInstance, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	m.mu.RLock()
	var project ManagedProject
	for _, p := range m.manifest.Projects {
		if p.ProjectID == ref || p.ProjectSlug == ref {
			project = p
			break
		}
	}
	extension := m.manifest.ExtensionVSIX
	existing := m.instances[project.ProjectID]
	m.mu.RUnlock()
	if existing != nil && existing.Status == "running" && existing.WorkspacePath == m.projectPath(project) {
		if health, ok := m.driver.(interface {
			Health(context.Context, *ProjectInstance) bool
		}); !ok || health.Health(ctx, existing) {
			copy := *existing
			return &copy, nil
		}
	}
	if existing != nil && existing.UpstreamPort > 0 {
		if err := m.driver.Stop(ctx, existing); err != nil {
			return nil, err
		}
		m.mu.Lock()
		delete(m.proxies, project.ProjectID)
		m.mu.Unlock()
	}

	if project.ProjectID == "" {
		return nil, fmt.Errorf("project is not assigned to this agent")
	}
	ctx, cancel := context.WithCancel(ctx)
	m.mu.Lock()
	stillAssigned := false
	for _, entry := range m.manifest.Projects {
		if entry.ProjectID == project.ProjectID {
			stillAssigned = true
			break
		}
	}
	if !stillAssigned {
		m.mu.Unlock()
		cancel()
		return nil, fmt.Errorf("project assignment was revoked")
	}
	m.startJobs[project.ProjectID] = cancel
	m.mu.Unlock()
	defer func() { cancel(); m.mu.Lock(); delete(m.startJobs, project.ProjectID); m.mu.Unlock() }()
	_ = m.reportStatus(ctx, project.ProjectID, "starting", "")
	if err := m.prepareProject(ctx, project); err != nil {
		_ = m.reportStatus(ctx, project.ProjectID, "error", err.Error())
		return nil, err
	}
	if extension == "" {
		return nil, fmt.Errorf("MainPath extension package is not configured")
	}
	m.mu.RLock()
	assigned := false
	for _, current := range m.manifest.Projects {
		if current.ProjectID == project.ProjectID {
			assigned = true
			break
		}
	}
	m.mu.RUnlock()
	if !assigned || ctx.Err() != nil {
		return nil, fmt.Errorf("project assignment was revoked")
	}
	instance, err := m.driver.Start(ctx, project, m.projectPath(project), extension)
	if err != nil {
		_ = m.reportStatus(ctx, project.ProjectID, "error", err.Error())
		return nil, err
	}
	instance.ProjectID = project.ProjectID
	instance.ProjectSlug = project.ProjectSlug
	instance.Status = "running"
	instance.URL = "/project/" + url.PathEscape(project.ProjectSlug) + "/"
	instance.WorkspacePath = m.projectPath(project)
	if !instance.ExtensionReady {
		return nil, fmt.Errorf("MainPath extension was not verified")
	}
	target, _ := url.Parse("http://127.0.0.1:" + strconv.Itoa(instance.UpstreamPort))
	proxy := httputil.NewSingleHostReverseProxy(target)
	original := proxy.Director
	proxy.Director = func(r *http.Request) {
		original(r)
		prefix := "/project/" + project.ProjectSlug
		r.URL.Path = strings.TrimPrefix(r.URL.Path, prefix)
		if r.URL.Path == "" {
			r.URL.Path = "/"
		}
		r.Host = target.Host
		if r.Header.Get("Origin") != "" {
			r.Header.Set("Origin", target.Scheme+"://"+target.Host)
		}
	}
	m.mu.Lock()
	assigned = false
	for _, current := range m.manifest.Projects {
		if current.ProjectID == project.ProjectID {
			assigned = true
			break
		}
	}
	if !assigned || ctx.Err() != nil {
		m.mu.Unlock()
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = m.driver.Stop(cleanup, instance)
		return nil, fmt.Errorf("project assignment was revoked")
	}
	m.instances[project.ProjectID] = instance
	m.proxies[project.ProjectID] = proxy
	m.mu.Unlock()

	_ = m.reportStatus(ctx, project.ProjectID, "running", "")
	copy := *instance
	return &copy, nil
}
func (m *Manager) reportStatus(ctx context.Context, id, status, message string) error {
	if m.opts.Config.WorkspaceID == "" {
		return nil
	}
	return m.agentRequest(ctx, "POST", "code-server-status", map[string]string{"projectId": id, "status": status, "error": message}, nil)
}

// QueueStart keeps cloning and code-server preparation outside the gateway's
// individual HTTP request timeout. The browser polls verified project status.
func (m *Manager) QueueStart(ref string) (*ProjectInstance, error) {
	m.checkHealth(m.ctx)
	m.mu.Lock()
	var project ManagedProject
	for _, entry := range m.manifest.Projects {
		if entry.ProjectID == ref || entry.ProjectSlug == ref {
			project = entry
			break
		}
	}
	if project.ProjectID == "" {
		m.mu.Unlock()
		return nil, fmt.Errorf("project is not assigned to this agent")
	}
	if current := m.instances[project.ProjectID]; current != nil && (current.Status == "running" || current.Status == "starting") {
		copy := *current
		m.mu.Unlock()
		return &copy, nil
	}
	state := &ProjectInstance{ProjectID: project.ProjectID, ProjectSlug: project.ProjectSlug, Status: "starting", URL: "/project/" + url.PathEscape(project.ProjectSlug) + "/", WorkspacePath: m.projectPath(project)}
	m.instances[project.ProjectID] = state
	copy := *state
	m.mu.Unlock()
	go func() {
		if _, err := m.StartProject(m.ctx, project.ProjectID); err != nil {
			m.mu.Lock()
			failed := *state
			failed.Status = "error"
			failed.LastError = err.Error()
			assigned := false
			for _, current := range m.manifest.Projects {
				if current.ProjectID == project.ProjectID {
					assigned = true
					break
				}
			}
			if assigned {
				m.instances[project.ProjectID] = &failed
			}
			m.lastError = err.Error()
			m.mu.Unlock()
		}
	}()
	return &copy, nil
}

func (m *Manager) StopProject(ctx context.Context, ref string) (*ProjectInstance, error) {
	m.operations.Lock()
	defer m.operations.Unlock()
	m.mu.RLock()
	var instance *ProjectInstance
	for _, entry := range m.instances {
		if entry.ProjectID == ref || entry.ProjectSlug == ref {
			copy := *entry
			instance = &copy
			break
		}
	}
	m.mu.RUnlock()
	if instance == nil {
		return nil, fmt.Errorf("project is not running")
	}
	if err := m.driver.Stop(ctx, instance); err != nil {
		return nil, err
	}
	instance.Status = "stopped"
	m.mu.Lock()
	m.instances[instance.ProjectID] = instance
	delete(m.proxies, instance.ProjectID)
	m.mu.Unlock()
	_ = m.reportStatus(ctx, instance.ProjectID, "stopped", "")
	return instance, nil
}
func (m *Manager) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if !m.allowedHost(r.Host) || !m.sameOrigin(r) {
		http.Error(w, "request origin is not permitted", http.StatusForbidden)
		return
	}
	if r.URL.Path == "/health" {
		m.mu.RLock()
		connected := m.tunnelConnected
		m.mu.RUnlock()
		writeJSON(w, map[string]any{"ok": true, "service": "mainpath-cli-remote-dev", "tunnelConnected": connected, "workspaceId": m.opts.Config.WorkspaceID, "computerId": m.opts.Config.ComputerID})
		return
	}
	if r.URL.Path == "/status" {
		m.checkHealth(r.Context())
		m.mu.RLock()
		instances := make([]ProjectInstance, 0, len(m.instances))
		for _, item := range m.instances {
			instances = append(instances, *item)
		}
		m.mu.RUnlock()
		writeJSON(w, map[string]any{"instances": instances})
		return
	}
	if r.URL.Path == "/api/overview/projects" {
		m.checkHealth(r.Context())
		m.mu.RLock()
		projects := m.overviewProjectsLocked()
		m.mu.RUnlock()
		writeJSON(w, map[string]any{"projects": projects})
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/api/agent")
	if strings.HasPrefix(path, "/projects/") && r.Method == "POST" {
		parts := strings.Split(strings.TrimPrefix(path, "/projects/"), "/")
		if len(parts) != 2 {
			http.NotFound(w, r)
			return
		}
		var body struct {
			ProjectID string `json:"projectId"`
		}
		_ = json.NewDecoder(io.LimitReader(r.Body, 1<<16)).Decode(&body)
		ref := parts[0]
		m.mu.RLock()
		assigned := false
		for _, project := range m.manifest.Projects {
			if project.ProjectSlug == ref || project.ProjectID == ref {
				assigned = true
				break
			}
		}
		m.mu.RUnlock()
		if !assigned {
			http.Error(w, "project is not assigned to this agent", http.StatusForbidden)
			return
		}
		if body.ProjectID != "" {
			m.mu.RLock()
			valid := false
			for _, p := range m.manifest.Projects {
				if p.ProjectID == body.ProjectID && p.ProjectSlug == ref {
					valid = true
				}
			}
			m.mu.RUnlock()
			if !valid {
				http.Error(w, "project selection does not match", http.StatusConflict)
				return
			}
			ref = body.ProjectID
		}
		var instance *ProjectInstance
		var err error
		switch parts[1] {
		case "start":
			instance, err = m.QueueStart(ref)
		case "stop":
			instance, err = m.StopProject(m.ctx, ref)
		default:
			http.NotFound(w, r)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		if parts[1] == "start" && instance.Status == "starting" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusAccepted)
		}
		writeJSON(w, instance)
		return
	}
	if m.opts.NativeSidecar != "" && (r.URL.Path == "/rdp" || strings.HasPrefix(r.URL.Path, "/rdp/") || r.URL.Path == "/desktop/ws") {
		target, err := url.Parse(m.opts.NativeSidecar)
		if err != nil || target.Hostname() != "127.0.0.1" || target.Scheme != "http" {
			http.Error(w, "native desktop bridge is unavailable", http.StatusBadGateway)
			return
		}
		httputil.NewSingleHostReverseProxy(target).ServeHTTP(w, r)
		return
	}

	if strings.HasPrefix(r.URL.Path, "/project/") {
		rest := strings.TrimPrefix(r.URL.Path, "/project/")
		slug, tail, hasSlash := strings.Cut(rest, "/")
		m.mu.RLock()
		var selected *ManagedProject
		for _, project := range m.manifest.Projects {
			if project.ProjectSlug == slug {
				copy := project
				selected = &copy
				break
			}
		}
		var proxy *httputil.ReverseProxy
		for id, instance := range m.instances {
			if instance.ProjectSlug == slug && instance.Status == "running" {
				proxy = m.proxies[id]
				break
			}
		}
		m.mu.RUnlock()
		if selected == nil {
			http.Error(w, "project is not assigned to this agent", http.StatusForbidden)
			return
		}
		if !hasSlash {
			http.Redirect(w, r, r.URL.Path+"/", http.StatusMovedPermanently)
			return
		}
		if proxy == nil {
			// An authenticated deep link opens a selected-project preparation page.
			// GET never starts a process. Assets, HEAD and WebSocket upgrades keep
			// their offline response; only the page button makes an explicit POST.
			if r.Method == http.MethodGet && tail == "" &&
				r.URL.EscapedPath() == "/project/"+url.PathEscape(slug)+"/" &&
				!strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_ = projectStartTemplate.Execute(w, selected)
				return
			}
			http.Error(w, "Start this project from the workspace overview.", http.StatusServiceUnavailable)
			return
		}
		proxy.ServeHTTP(w, r)
		return
	}
	// code-server may request its stable build prefix without the project prefix.
	if strings.HasPrefix(r.URL.Path, "/stable-") {
		referer, _ := url.Parse(r.Referer())
		parts := strings.Split(strings.TrimPrefix(referer.Path, "/project/"), "/")
		if strings.HasPrefix(referer.Path, "/project/") && len(parts) > 0 {
			m.mu.RLock()
			var proxy *httputil.ReverseProxy
			for id, instance := range m.instances {
				if instance.ProjectSlug == parts[0] {
					proxy = m.proxies[id]
					break
				}
			}
			m.mu.RUnlock()
			if proxy != nil {
				proxy.ServeHTTP(w, r)
				return
			}
		}
	}
	if r.URL.Path == "/" && r.Method == "GET" {
		m.mu.RLock()
		data := map[string]any{"Manifest": m.manifest, "Projects": m.overviewProjectsLocked(), "Error": m.lastError}
		m.mu.RUnlock()
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = overviewTemplate.Execute(w, data)
		return
	}
	http.NotFound(w, r)
}
func (m *Manager) sameOrigin(r *http.Request) bool {
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	parsed, err := url.Parse(origin)
	if err != nil || parsed.Scheme != "http" && parsed.Scheme != "https" || parsed.User != nil {
		return false
	}
	return m.allowedHost(parsed.Host)
}

func (m *Manager) overviewProjectsLocked() []map[string]any {
	out := make([]map[string]any, 0, len(m.manifest.Projects))
	for _, p := range m.manifest.Projects {
		status := "stopped"
		extension := false
		lastError := ""
		if instance := m.instances[p.ProjectID]; instance != nil {
			status = instance.Status
			extension = instance.ExtensionReady
			lastError = instance.LastError
		}
		out = append(out, map[string]any{"projectId": p.ProjectID, "projectSlug": p.ProjectSlug, "projectName": p.ProjectName, "status": status, "extensionReady": extension, "lastError": lastError, "remoteUrl": "/project/" + url.PathEscape(p.ProjectSlug) + "/"})
	}
	return out
}
func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(value)
}

// Both the overview and a selected-project deep link use the same explicit
// start/poll flow; neither embeds an agent credential in the page.
const projectActionScript = `document.querySelectorAll('button[data-action]').forEach(button=>button.onclick=async()=>{button.disabled=true;const message=document.querySelector('#message');message.textContent='Preparing project and MainPath extension…';try{const response=await fetch('/projects/'+encodeURIComponent(button.dataset.slug)+'/'+button.dataset.action,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({projectId:button.dataset.project})});if(!response.ok)throw Error(await response.text());const project=await response.json();if(button.dataset.action==='start'){for(let attempt=0;attempt<900;attempt++){const status=await fetch('/api/overview/projects');if(!status.ok)throw Error('Project status is temporarily unavailable. Reload to check progress.');const overview=await status.json();const current=overview.projects.find(item=>item.projectId===button.dataset.project);if(!current)throw Error('This project is no longer assigned to this workspace.');if(current?.status==='running'&&current.extensionReady){location.href=current.remoteUrl;return}if(current?.status==='error')throw Error(current.lastError||'Project could not be started');await new Promise(resolve=>setTimeout(resolve,2000))}throw Error('Preparation is still running. Reload to check progress.')}else location.reload()}catch(error){message.textContent=error.message;button.disabled=false}})`

var projectStartTemplate = template.Must(template.New("project-start").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>{{.ProjectName}} · MainPath Workspace</title><style>body{margin:0;background:#151b24;color:#eef2f8;font:16px system-ui}main{max-width:640px;margin:72px auto;padding:28px}a{color:#9fc8ff}h1{font-size:36px}p{color:#b4c2d7;line-height:1.6}button{background:#72afff;color:#102239;border:0;border-radius:10px;padding:14px 20px;font:600 16px system-ui;cursor:pointer}button:disabled{opacity:.5}#message{white-space:pre-wrap}</style><main><a href="/">All projects</a><h1>{{.ProjectName}}</h1><p>Prepare this project's complete checkout and MainPath extension, then open it in browser VS Code.</p><button data-project="{{.ProjectID}}" data-slug="{{.ProjectSlug}}" data-action="start">Prepare and open VS Code</button><p id="message" role="status" aria-live="polite"></p></main><script>` + projectActionScript + `</script></html>`))

var overviewTemplate = template.Must(template.New("overview").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1"><title>MainPath Workspace</title><style>body{margin:0;background:#151b24;color:#eef2f8;font:16px system-ui}main{max-width:1000px;margin:64px auto;padding:24px}header{margin-bottom:36px}h1{font-size:36px;margin:12px 0}p{color:#aebbd0;line-height:1.6}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(280px,1fr));gap:20px}article{background:#202936;border:1px solid #37465b;border-radius:18px;padding:24px}button,a{display:inline-block;background:#72afff;color:#102239;border:0;border-radius:9px;padding:12px 18px;font:600 14px system-ui;text-decoration:none;cursor:pointer}button:disabled{opacity:.5}small{color:#b1c8e9}.error{color:#ffc09f}#message{white-space:pre-wrap}</style><main><header><small>{{.Manifest.OrganizationName}} · {{.Manifest.UserName}}</small><h1>MainPath Workspace</h1><p>Choose a project. Start opens its complete checkout in browser VS Code with the MainPath extension. In VS Code, choose “MainPath: Service starten” or ask your AI to run <code>mp run-local</code>.</p>{{if .Error}}<p class="error">{{.Error}}</p>{{end}}</header><div class="grid">{{range .Projects}}<article><h2>{{.projectName}}</h2><p>{{.status}}{{if .extensionReady}} · MainPath extension ready{{end}}</p><button data-project="{{.projectId}}" data-slug="{{.projectSlug}}" data-action="start">Start project</button> <a href="{{.remoteUrl}}">Open VS Code</a>{{if eq .status "running"}}<p><button data-project="{{.projectId}}" data-slug="{{.projectSlug}}" data-action="stop">Stop</button></p>{{end}}</article>{{else}}<p>No project is assigned yet. Assign one in MainPath, then reload.</p>{{end}}</div><p id="message" role="status"></p></main><script>` + projectActionScript + `</script></html>`))

// codeServerDriver uses native code-server when installed, Docker otherwise.
// Every instance is tagged by project id; foreign containers are never removed.
type codeServerDriver struct {
	processes map[string]*managedCodeServerProcess
	mu        sync.RWMutex
	config    Config
}

func (d *codeServerDriver) Start(ctx context.Context, p ManagedProject, root, extension string) (_ *ProjectInstance, startError error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	listener.Close()
	digest := sha256.Sum256([]byte(p.ProjectID + "|" + root))
	name := fmt.Sprintf("mp-code-server-%x", digest[:8])
	stateBase, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	state := filepath.Join(stateBase, "mainpath", "remote-dev", name)
	if err := os.MkdirAll(state, 0o700); err != nil {
		return nil, err
	}
	extensionDir := filepath.Join(state, "extensions")
	userDir := filepath.Join(state, "user-data")
	common := []string{"--auth", "none", "--bind-addr", fmt.Sprintf("0.0.0.0:%d", port), "--user-data-dir", userDir, "--extensions-dir", extensionDir}
	instance := &ProjectInstance{ProjectID: p.ProjectID, ProjectSlug: p.ProjectSlug, UpstreamPort: port, WorkspacePath: root}
	startedHere := false
	defer func() {
		if startError != nil && instance.AgentContextPath != "" {
			_ = os.Remove(instance.AgentContextPath)
		}
		if startError != nil && startedHere {
			stopCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = d.Stop(stopCtx, instance)
		}
	}()
	native, nativeErr := resolveCodeServerExecutable()
	if nativeErr == nil && os.Getenv("MP_CODE_SERVER_MODE") != "docker" {
		if err := installNativeExtension(ctx, native, extension, userDir, extensionDir); err != nil {
			return nil, err
		}
		common[3] = fmt.Sprintf("127.0.0.1:%d", port)
		cmd := exec.Command(native, append(common, root)...)
		cmd.Env = agentEnvironment(d.config)
		configureCodeServerProcess(cmd)
		log, err := os.OpenFile(filepath.Join(state, "code-server.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
		if err != nil {
			return nil, err
		}
		cmd.Stdout = log
		cmd.Stderr = log
		if err := cmd.Start(); err != nil {
			log.Close()
			return nil, err
		}
		startedHere = true
		managed := &managedCodeServerProcess{command: cmd, done: make(chan struct{})}
		d.mu.Lock()
		d.processes[p.ProjectID] = managed
		d.mu.Unlock()
		go func() { _ = cmd.Wait(); _ = log.Close(); close(managed.done) }()
	} else {
		containerRoot, containerState := root, state
		if runtime.GOOS == "windows" {
			containerRoot = "/workspace/project"
			containerState = "/workspace/mainpath-state"
		}
		userDir = filepath.ToSlash(filepath.Join(containerState, "user-data"))
		extensionDir = filepath.ToSlash(filepath.Join(containerState, "extensions"))
		common = []string{"--auth", "none", "--bind-addr", fmt.Sprintf("0.0.0.0:%d", port), "--user-data-dir", userDir, "--extensions-dir", extensionDir}
		instance.ContainerName = name
		contextPath := filepath.Join(state, "agent-context.json")
		instance.AgentContextPath = contextPath
		authContext, _ := json.Marshal(BootstrapRequest{BackendURL: d.config.BackendURL, WorkspaceID: d.config.WorkspaceID, ComputerID: d.config.ComputerID, AgentToken: d.config.AgentToken, GitlabBaseURL: os.Getenv("MP_GITLAB_URL")})
		if err := os.WriteFile(contextPath, authContext, 0o600); err != nil {
			return nil, err
		}
		if err := os.Chmod(contextPath, 0o600); err != nil {
			return nil, err
		}
		// Reuse only our own labelled container after an agent restart. Do not wipe it.
		inspect, inspectErr := commandOutput(ctx, "docker", "inspect", "--format", "{{index .Config.Labels \"mainpath.remote.project\"}}", name)
		if inspectErr == nil {
			if strings.TrimSpace(string(inspect)) != p.ProjectID {
				return nil, fmt.Errorf("code-server container belongs to another project")
			}
			portOut, err := commandOutput(ctx, "docker", "inspect", "--format", "{{index .Config.Labels \"mainpath.remote.port\"}}", name)
			if err != nil {
				return nil, err
			}
			existingPort, err := strconv.Atoi(strings.TrimSpace(string(portOut)))
			if err != nil {
				return nil, fmt.Errorf("invalid code-server container port")
			}
			inspection, err := commandOutput(ctx, "docker", "inspect", name)
			if err != nil {
				return nil, err
			}
			expectedArgs := append([]string{}, common...)
			expectedArgs[3] = fmt.Sprintf("0.0.0.0:%d", existingPort)
			expectedArgs = append(expectedArgs, containerRoot)
			if err := validateCodeServerContainer(inspection, p.ProjectID, root, containerRoot, state, containerState, contextPath, expectedArgs); err != nil {
				return nil, err
			}
			port = existingPort
			instance.UpstreamPort = port
			if _, err := commandOutput(ctx, "docker", "start", name); err != nil {
				return nil, fmt.Errorf("start code-server: %w", err)
			}
			startedHere = true
		} else {
			image := strings.TrimSpace(os.Getenv("MP_CODE_SERVER_IMAGE"))
			if image == "" {
				image = "codercom/code-server:latest"
			}
			args := []string{"run", "-d", "--name", name, "--restart", "unless-stopped", "--label", "mainpath.remote.project=" + p.ProjectID, "--label", fmt.Sprintf("mainpath.remote.port=%d", port), "-p", fmt.Sprintf("127.0.0.1:%d:%d", port, port), "-v", root + ":" + containerRoot, "-v", state + ":" + containerState, "-v", "/var/run/docker.sock:/var/run/docker.sock", "-v", contextPath + ":/run/mainpath-agent-context.json:ro", "-e", "MP_AGENT_CONTEXT_FILE=/run/mainpath-agent-context.json", "-e", "HOME=" + containerState, "-e", "XDG_CONFIG_HOME=" + containerState + "/config"}
			if userContext := os.Getenv("MP_USER_CONTEXT_FILE"); userContext != "" {
				args = append(args, "-v", filepath.Dir(userContext)+":/run/mainpath-user-context:ro", "-e", "MP_USER_CONTEXT_FILE=/run/mainpath-user-context/"+filepath.Base(userContext))
			}
			if runtime.GOOS != "windows" {
				args = append(args, "--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()))
			}
			args = append(args, image)
			args = append(args, common...)
			args = append(args, containerRoot)
			command := exec.CommandContext(ctx, "docker", args...)
			command.Env = agentEnvironment(d.config)
			if _, err := command.CombinedOutput(); err != nil {
				return nil, fmt.Errorf("start code-server: %w", err)
			}
			startedHere = true
		}
		if _, err := commandOutput(ctx, "docker", "exec", "--user", "root", name, "sh", "-c", "set -eu; if ! command -v mp >/dev/null 2>&1; then installer=$(mktemp); trap 'rm -f \"$installer\"' EXIT; curl -fsSL https://www.mainpath.ai/install.sh -o \"$installer\"; sh \"$installer\" --dir /usr/local/bin --no-modify-path; fi; command -v mp >/dev/null; mp remote-dev git-credential --help >/dev/null"); err != nil {
			return nil, fmt.Errorf("install MainPath CLI in code-server: %w", err)
		}
		if err := installContainerExtension(ctx, name, extension, userDir, extensionDir); err != nil {
			return nil, err
		}
	}
	if err := waitForCodeServer(ctx, port); err != nil {
		return nil, err
	}
	instance.ExtensionReady = true
	return instance, nil
}
func waitForCodeServer(ctx context.Context, port int) error {
	client := &http.Client{Timeout: 2 * time.Second}
	for attempt := 0; attempt < 60; attempt++ {
		req, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://127.0.0.1:%d/healthz", port), nil)
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return nil
			}
		}
		timer := time.NewTimer(time.Second)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	return fmt.Errorf("code-server did not become healthy")
}
func installNativeExtension(ctx context.Context, native, extension, userDir, extensionDir string) error {
	path, temporary, err := prepareExtension(ctx, extension)
	if err != nil {
		return err
	}
	if temporary {
		defer os.Remove(path)
	}
	options := []string{"--user-data-dir", userDir, "--extensions-dir", extensionDir}
	if _, err := commandOutput(ctx, native, append(options, "--install-extension", path)...); err != nil {
		return fmt.Errorf("install MainPath extension: %w", err)
	}
	output, err := commandOutput(ctx, native, append(options, "--list-extensions")...)
	if err != nil || !ExtensionListed(string(output)) {
		return fmt.Errorf("MainPath extension is absent from code-server")
	}
	return nil
}
func installContainerExtension(ctx context.Context, name, extension, userDir, extensionDir string) error {
	path, temporary, err := prepareExtension(ctx, extension)
	if err != nil {
		return err
	}
	if temporary {
		defer os.Remove(path)
	}
	if _, err := commandOutput(ctx, "docker", "cp", path, name+":/tmp/mainpath-extension.vsix"); err != nil {
		return fmt.Errorf("copy MainPath extension: %w", err)
	}
	options := []string{"exec", name, "code-server", "--user-data-dir", userDir, "--extensions-dir", extensionDir}
	if _, err := commandOutput(ctx, "docker", append(options, "--install-extension", "/tmp/mainpath-extension.vsix")...); err != nil {
		return fmt.Errorf("install MainPath extension: %w", err)
	}
	output, err := commandOutput(ctx, "docker", append(options, "--list-extensions")...)
	if err != nil || !ExtensionListed(string(output)) {
		return fmt.Errorf("MainPath extension is absent from code-server")
	}
	return nil
}
func (d *codeServerDriver) Stop(ctx context.Context, instance *ProjectInstance) error {
	defer func() {
		if instance.AgentContextPath != "" {
			_ = os.Remove(instance.AgentContextPath)
		}
	}()
	if instance.ContainerName != "" {
		label, err := commandOutput(ctx, "docker", "inspect", "--format", "{{index .Config.Labels \"mainpath.remote.project\"}}", instance.ContainerName)
		if err != nil {
			return err
		}
		if strings.TrimSpace(string(label)) != instance.ProjectID {
			return fmt.Errorf("refusing to stop another project's container")
		}
		_, err = commandOutput(ctx, "docker", "stop", instance.ContainerName)
		return err
	}
	d.mu.Lock()
	process := d.processes[instance.ProjectID]
	delete(d.processes, instance.ProjectID)
	d.mu.Unlock()
	if process != nil {
		return stopCodeServerProcess(ctx, process.command, process.done)
	}

	return nil
}

func validateCodeServerContainer(raw []byte, projectID, root, containerRoot, state, containerState, contextPath string, args []string) error {
	var rows []struct {
		Config struct {
			Cmd    []string
			Env    []string
			Labels map[string]string
		}
		Mounts []struct {
			Source      string
			Destination string
			RW          bool
		}
	}
	if err := json.Unmarshal(raw, &rows); err != nil || len(rows) != 1 {
		return fmt.Errorf("invalid existing code-server container")
	}
	row := rows[0]
	if row.Config.Labels["mainpath.remote.project"] != projectID {
		return fmt.Errorf("code-server container belongs to another project")
	}
	for _, variable := range row.Config.Env {
		if strings.HasPrefix(variable, "MP_WORKSPACE_AGENT_TOKEN=") || strings.HasPrefix(variable, "MP_COMPUTER_AGENT_TOKEN=") {
			return fmt.Errorf("existing code-server container has obsolete persistent credentials")
		}
	}
	if strings.Join(row.Config.Cmd, "\x00") != strings.Join(args, "\x00") {
		return fmt.Errorf("existing code-server container opens a different folder or configuration")
	}
	required := map[string]string{containerRoot: root, containerState: state, "/run/mainpath-agent-context.json": contextPath}
	if userContext := os.Getenv("MP_USER_CONTEXT_FILE"); userContext != "" {
		required["/run/mainpath-user-context"] = filepath.Dir(userContext)
	}
	for _, mount := range row.Mounts {
		if expected, ok := required[mount.Destination]; ok {
			if filepath.Clean(mount.Source) != filepath.Clean(expected) {
				return fmt.Errorf("existing code-server container mounts a different project")
			}
			if (mount.Destination == "/run/mainpath-agent-context.json" || mount.Destination == "/run/mainpath-user-context") && mount.RW {
				return fmt.Errorf("agent credential context must be read-only")
			}
			delete(required, mount.Destination)
		}
	}
	if len(required) > 0 {
		return fmt.Errorf("existing code-server container is missing required project mounts")
	}
	return nil
}

func agentEnvironment(cfg Config) []string {
	return append(os.Environ(), "MP_BACKEND_URL="+cfg.BackendURL, "MP_WORKSPACE_ID="+cfg.WorkspaceID, "MP_WORKSPACE_AGENT_TOKEN="+cfg.AgentToken, "MP_COMPUTER_ID="+cfg.ComputerID, "MP_COMPUTER_AGENT_TOKEN="+cfg.AgentToken)
}

func (m *Manager) SetTunnelConnected(connected bool) {
	m.mu.Lock()
	m.tunnelConnected = connected
	m.mu.Unlock()
}

func resolveCodeServerExecutable() (string, error) {
	home, _ := os.UserHomeDir()
	candidates := []string{"code-server", filepath.Join(home, ".local", "bin", "code-server"), "/opt/homebrew/bin/code-server", "/usr/local/bin/code-server", "/home/linuxbrew/.linuxbrew/bin/code-server"}
	for _, candidate := range candidates {
		if resolved, err := exec.LookPath(candidate); err == nil {
			return resolved, nil
		}
	}
	return "", fmt.Errorf("code-server executable is unavailable")
}
func CheckTools(ctx context.Context) map[string]any {
	_, nativeErr := resolveCodeServerExecutable()
	dockerErr := exec.CommandContext(ctx, "docker", "info", "--format", "{{.ServerVersion}}").Run()
	return map[string]any{"codeServerAvailable": nativeErr == nil || dockerErr == nil, "nativeCodeServer": nativeErr == nil, "docker": dockerErr == nil}
}

type managedCodeServerProcess struct {
	command *exec.Cmd
	done    chan struct{}
}

func (d *codeServerDriver) Health(ctx context.Context, instance *ProjectInstance) bool {
	if instance.ContainerName == "" {
		d.mu.RLock()
		process := d.processes[instance.ProjectID]
		d.mu.RUnlock()
		if process == nil {
			return false
		}
		select {
		case <-process.done:
			return false
		default:
		}
	}
	client := &http.Client{Timeout: time.Second}
	request, _ := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("http://127.0.0.1:%d/healthz", instance.UpstreamPort), nil)
	response, err := client.Do(request)
	if err != nil {
		return false
	}
	response.Body.Close()
	return response.StatusCode == 200
}
func (m *Manager) checkHealth(ctx context.Context) {
	health, ok := m.driver.(interface {
		Health(context.Context, *ProjectInstance) bool
	})
	if !ok {
		return
	}
	m.mu.RLock()
	instances := make([]ProjectInstance, 0, len(m.instances))
	for _, instance := range m.instances {
		if instance.Status == "running" {
			instances = append(instances, *instance)
		}
	}
	m.mu.RUnlock()
	var wait sync.WaitGroup
	for i := range instances {
		instance := instances[i]
		wait.Add(1)
		go func() {
			defer wait.Done()
			if health.Health(ctx, &instance) {
				return
			}
			m.mu.Lock()
			current := m.instances[instance.ProjectID]
			if current != nil && current.Status == "running" && current.UpstreamPort == instance.UpstreamPort {
				copy := *current
				copy.Status = "error"
				copy.LastError = "code-server is no longer healthy; start the project again"
				m.instances[instance.ProjectID] = &copy
				delete(m.proxies, instance.ProjectID)
			}
			m.mu.Unlock()
		}()
	}
	wait.Wait()
}
