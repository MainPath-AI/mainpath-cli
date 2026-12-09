package remotedev

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
)

type fixtureDriver struct {
	mu             sync.Mutex
	started        []string
	port           int
	extensionReady bool
	extension      string
}

func (d *fixtureDriver) Start(_ context.Context, p ManagedProject, root, extension string) (*ProjectInstance, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.started = append(d.started, p.ProjectID)
	d.extension = extension
	for _, repo := range p.Repositories {
		if _, err := os.Stat(filepath.Join(root, repo.Name, "README.md")); err != nil {
			return nil, fmt.Errorf("checkout not ready: %w", err)
		}
	}
	return &ProjectInstance{UpstreamPort: d.port, ExtensionReady: d.extensionReady}, nil
}
func (d *fixtureDriver) Stop(context.Context, *ProjectInstance) error { return nil }
func manifestFile(t *testing.T, manifest Manifest) string {
	t.Helper()
	data, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "projects.json")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
func TestManagerClonesCompleteProjectThenOpensExactFolder(t *testing.T) {
	origin := fixtureRepository(t)
	root := filepath.Join(t.TempDir(), "demo")
	project := ManagedProject{ProjectID: "demo-id", ProjectSlug: "demo", ProjectName: "Demo", WorkspaceRoot: root, Repositories: []apapi.ProjectCloneRepository{{Name: "backend", CloneURL: origin}, {Name: "frontend", CloneURL: origin}}}
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/index.html" || r.URL.Query().Get("folder") != root {
			t.Errorf("wrong code-server request %s", r.URL.String())
		}
		_, _ = io.WriteString(w, "exact project")
	}))
	defer upstream.Close()
	parsed, _ := url.Parse(upstream.URL)
	port, _ := strconv.Atoi(parsed.Port())
	driver := &fixtureDriver{port: port, extensionReady: true}
	manager := NewManager(ManagerOptions{ProjectsFile: manifestFile(t, Manifest{ExtensionVSIX: "https://example.invalid/mainpath.vsix", Projects: []ManagedProject{project}}), Driver: driver, Setup: func(string, []projectclone.RepositoryResult) error { return nil }})
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(manager)
	defer server.Close()
	response, err := http.Post(server.URL+"/projects/demo/start", "application/json", strings.NewReader(`{"projectId":"demo-id"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(response.Body)
		t.Fatalf("start: %s", body)
	}
	var instance ProjectInstance
	if err := json.NewDecoder(response.Body).Decode(&instance); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		manager.mu.RLock()
		current := manager.instances["demo-id"]
		if current != nil {
			instance = *current
		}
		manager.mu.RUnlock()
		if instance.Status == "running" {
			break
		}
		if instance.Status == "error" || time.Now().After(deadline) {
			t.Fatalf("project did not start: %+v", instance)
		}
		time.Sleep(5 * time.Millisecond)
	}
	if instance.WorkspacePath != root || instance.URL != "/project/demo/" || !instance.ExtensionReady {
		t.Fatalf("incorrect instance %+v", instance)
	}
	response2, err := http.Get(server.URL + instance.URL + "index.html?folder=" + url.QueryEscape(root))
	if err != nil {
		t.Fatal(err)
	}
	defer response2.Body.Close()
	body, _ := io.ReadAll(response2.Body)
	if string(body) != "exact project" {
		t.Fatalf("wrong proxy output %s", body)
	}
	if _, err := manager.StartProject(context.Background(), "unassigned"); err == nil {
		t.Fatal("unassigned project accepted")
	}
	if _, err := manager.StopProject(context.Background(), "demo-id"); err != nil {
		t.Fatal(err)
	}
}
func TestManagerDoesNotClaimRunningWithoutMainPathExtension(t *testing.T) {
	root := t.TempDir()
	driver := &fixtureDriver{extensionReady: false}
	manager := NewManager(ManagerOptions{ProjectsFile: manifestFile(t, Manifest{ExtensionVSIX: "/mainpath.vsix", Projects: []ManagedProject{{ProjectID: "id", ProjectSlug: "demo", WorkspaceRoot: root}}}), Driver: driver, Setup: func(string, []projectclone.RepositoryResult) error { return nil }})
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.StartProject(context.Background(), "id"); err == nil {
		t.Fatal("unverified extension accepted")
	}
	if len(manager.instances) != 0 {
		t.Fatal("failed start exposed as running")
	}
}
func TestManagerAutostartsOnlyExplicitPrimaryProject(t *testing.T) {
	origin := fixtureRepository(t)
	root := t.TempDir()
	projects := make([]ManagedProject, 31)
	for i := range projects {
		slug := fmt.Sprintf("project-%d", i)
		projects[i] = ManagedProject{ProjectID: slug, ProjectSlug: slug, WorkspaceRoot: filepath.Join(root, slug), Repositories: []apapi.ProjectCloneRepository{{Name: "homepage", CloneURL: origin}}}
	}
	driver := &fixtureDriver{extensionReady: true}
	manager := NewManager(ManagerOptions{Listen: "127.0.0.1:0", AutoStart: true, ProjectsFile: manifestFile(t, Manifest{PrimaryProjectID: "project-7", ExtensionVSIX: "/mainpath.vsix", Projects: projects}), Driver: driver, Setup: func(string, []projectclone.RepositoryResult) error { return nil }})
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if _, err := manager.Start(ctx); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for {
		driver.mu.Lock()
		started := append([]string(nil), driver.started...)
		driver.mu.Unlock()
		if len(started) > 0 {
			if len(started) != 1 || started[0] != "project-7" {
				t.Fatalf("unexpected auto clones: %v", started)
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("primary project did not start")
		}
		time.Sleep(5 * time.Millisecond)
	}
	for i := range projects {
		if i == 7 {
			continue
		}
		if _, err := os.Stat(projects[i].WorkspaceRoot); !os.IsNotExist(err) {
			t.Fatalf("unselected project %d was cloned", i)
		}
	}
}
func TestManagerRejectsCrossOriginStartAndMismatchedSelection(t *testing.T) {
	manager := NewManager(ManagerOptions{})
	manager.manifest = Manifest{PublicHostname: "workspace.mainpath.ai", Projects: []ManagedProject{{ProjectID: "id", ProjectSlug: "demo"}}}
	request := httptest.NewRequest("POST", "http://localhost:9400/projects/demo/start", strings.NewReader(`{"projectId":"id"}`))
	request.Header.Set("Origin", "https://foreign.invalid")
	response := httptest.NewRecorder()
	manager.ServeHTTP(response, request)
	if response.Code != 403 {
		t.Fatal("cross origin action accepted")
	}
	request = httptest.NewRequest("POST", "http://localhost:9400/projects/demo/start", strings.NewReader(`{"projectId":"other"}`))
	response = httptest.NewRecorder()
	manager.ServeHTTP(response, request)
	if response.Code != 409 {
		t.Fatal("mismatched selection accepted")
	}
}
func TestManagerDoesNotReplaceExistingForeignCheckout(t *testing.T) {
	root := t.TempDir()
	keep := filepath.Join(root, "homepage")
	if err := os.Mkdir(keep, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(keep, "keep"), []byte("local work"), 0o600); err != nil {
		t.Fatal(err)
	}
	manager := NewManager(ManagerOptions{ProjectsFile: manifestFile(t, Manifest{ExtensionVSIX: "/mainpath.vsix", Projects: []ManagedProject{{ProjectID: "id", ProjectSlug: "demo", WorkspaceRoot: root, Repositories: []apapi.ProjectCloneRepository{{Name: "homepage", CloneURL: fixtureRepository(t)}}}}}), Driver: &fixtureDriver{extensionReady: true}, Setup: func(string, []projectclone.RepositoryResult) error { return nil }})
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.StartProject(context.Background(), "id"); err == nil {
		t.Fatal("foreign directory accepted")
	}
	data, err := os.ReadFile(filepath.Join(keep, "keep"))
	if err != nil || string(data) != "local work" {
		t.Fatal("existing work changed")
	}
}

func TestManagerRejectsDNSRebindingAndCrossOriginWebSockets(t *testing.T) {
	manager := NewManager(ManagerOptions{})
	for _, target := range []string{"http://attacker.invalid:9400/status", "http://attacker.invalid:9400/projects/demo/start", "http://attacker.invalid:9400/rdp/tcp"} {
		request := httptest.NewRequest("GET", target, nil)
		request.Header.Set("Origin", "http://attacker.invalid:9400")
		request.Header.Set("Upgrade", "websocket")
		request.Header.Set("Connection", "Upgrade")
		response := httptest.NewRecorder()
		manager.ServeHTTP(response, request)
		if response.Code != http.StatusForbidden {
			t.Fatalf("host rebinding allowed for %s", target)
		}
	}
	request := httptest.NewRequest("GET", "http://127.0.0.1:9400/project/demo/", nil)
	request.Header.Set("Origin", "https://attacker.invalid")
	request.Header.Set("Upgrade", "websocket")
	response := httptest.NewRecorder()
	manager.ServeHTTP(response, request)
	if response.Code != http.StatusForbidden {
		t.Fatal("cross-origin websocket allowed")
	}
}
func TestDockerReuseRequiresExactCheckoutAndNoPersistentCredentials(t *testing.T) {
	args := []string{"--auth", "none", "/workspace/demo"}
	contextPath := "/state/agent-context.json"
	makeContainer := func(root string, env []string) []byte {
		data, _ := json.Marshal([]map[string]any{{"Config": map[string]any{"Cmd": args, "Env": env, "Labels": map[string]string{"mainpath.remote.project": "id"}}, "Mounts": []map[string]any{{"Source": root, "Destination": "/workspace/demo", "RW": true}, {"Source": "/state", "Destination": "/state", "RW": true}, {"Source": contextPath, "Destination": "/run/mainpath-agent-context.json", "RW": false}}}})
		return data
	}
	if err := validateCodeServerContainer(makeContainer("/workspace/demo", []string{"MP_AGENT_CONTEXT_FILE=/run/mainpath-agent-context.json"}), "id", "/workspace/demo", "/workspace/demo", "/state", "/state", contextPath, args); err != nil {
		t.Fatal(err)
	}
	if err := validateCodeServerContainer(makeContainer("/other/project", nil), "id", "/workspace/demo", "/workspace/demo", "/state", "/state", contextPath, args); err == nil {
		t.Fatal("wrong project mount accepted")
	}
	if err := validateCodeServerContainer(makeContainer("/workspace/demo", []string{"MP_WORKSPACE_AGENT_TOKEN=old"}), "id", "/workspace/demo", "/workspace/demo", "/state", "/state", contextPath, args); err == nil {
		t.Fatal("persistent obsolete credential accepted")
	}
}

type cleanupDriver struct {
	fixtureDriver
	stopped chan struct{}
}

func (d *cleanupDriver) Stop(context.Context, *ProjectInstance) error {
	time.Sleep(30 * time.Millisecond)
	close(d.stopped)
	return nil
}
func TestManagerCloseWaitsForOwnedChildren(t *testing.T) {
	driver := &cleanupDriver{stopped: make(chan struct{})}
	manager := NewManager(ManagerOptions{Driver: driver})
	manager.instances["id"] = &ProjectInstance{ProjectID: "id", Status: "running"}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := manager.Close(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case <-driver.stopped:
	default:
		t.Fatal("Close returned before child cleanup")
	}
}

type healthDriver struct {
	fixtureDriver
	healthy bool
}

func (d *healthDriver) Health(context.Context, *ProjectInstance) bool { return d.healthy }
func TestDeadCodeServerIsNotReportedRunning(t *testing.T) {
	driver := &healthDriver{healthy: false}
	manager := NewManager(ManagerOptions{Driver: driver})
	manager.instances["id"] = &ProjectInstance{ProjectID: "id", Status: "running", UpstreamPort: 1234}
	manager.checkHealth(context.Background())
	if manager.instances["id"].Status != "error" {
		t.Fatal("crashed code-server retained running status")
	}
}

type revocationDriver struct {
	fixtureDriver
	stopped []string
}

func (d *revocationDriver) Stop(_ context.Context, instance *ProjectInstance) error {
	d.stopped = append(d.stopped, instance.ProjectID)
	return nil
}
func TestManifestRevocationStopsOnlyOwnedInstanceAndDeniesRouting(t *testing.T) {
	root := t.TempDir()
	keep := filepath.Join(root, "local-work.txt")
	if err := os.WriteFile(keep, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	manifest := Manifest{ExtensionVSIX: "/mainpath.vsix", Projects: []ManagedProject{{ProjectID: "id", ProjectSlug: "demo", WorkspaceRoot: root}}}
	path := manifestFile(t, manifest)
	driver := &revocationDriver{fixtureDriver: fixtureDriver{extensionReady: true}}
	manager := NewManager(ManagerOptions{ProjectsFile: path, Driver: driver})
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if _, err := manager.StartProject(context.Background(), "id"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(`{"projects":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(driver.stopped) != 1 || driver.stopped[0] != "id" {
		t.Fatalf("incorrect stopped instances: %v", driver.stopped)
	}
	response := httptest.NewRecorder()
	manager.ServeHTTP(response, httptest.NewRequest("GET", "http://localhost:9400/project/demo/", nil))
	if response.Code != http.StatusForbidden {
		t.Fatalf("revoked route remained accessible: %d", response.Code)
	}
	if _, err := manager.QueueStart("id"); err == nil {
		t.Fatal("revoked project queued again")
	}
	if _, err := manager.StartProject(context.Background(), "id"); err == nil {
		t.Fatal("revoked project started again")
	}
	if data, err := os.ReadFile(keep); err != nil || string(data) != "keep" {
		t.Fatal("revocation changed local files")
	}
}

type cancellingStartDriver struct{ entered chan struct{} }

func (d *cancellingStartDriver) Start(ctx context.Context, _ ManagedProject, _, _ string) (*ProjectInstance, error) {
	close(d.entered)
	<-ctx.Done()
	return nil, ctx.Err()
}
func (d *cancellingStartDriver) Stop(context.Context, *ProjectInstance) error { return nil }
func TestRevocationCancelsAnInFlightProjectStart(t *testing.T) {
	manifest := Manifest{ExtensionVSIX: "/mainpath.vsix", Projects: []ManagedProject{{ProjectID: "id", ProjectSlug: "demo", WorkspaceRoot: t.TempDir()}}}
	path := manifestFile(t, manifest)
	driver := &cancellingStartDriver{entered: make(chan struct{})}
	manager := NewManager(ManagerOptions{ProjectsFile: path, Driver: driver})
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() { _, err := manager.StartProject(context.Background(), "id"); result <- err }()
	select {
	case <-driver.entered:
	case <-time.After(time.Second):
		t.Fatal("start did not begin")
	}
	if err := os.WriteFile(path, []byte(`{"projects":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if err == nil {
			t.Fatal("revoked start succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("revoked start was not cancelled")
	}
	if len(manager.instances) != 0 || len(manager.proxies) != 0 {
		t.Fatal("revoked start published an instance")
	}
}

func TestSelectedProjectDeepLinkPreparesOnlyAfterExplicitPost(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "selected editor is ready")
	}))
	defer upstream.Close()
	parsed, _ := url.Parse(upstream.URL)
	port, _ := strconv.Atoi(parsed.Port())
	root := t.TempDir()
	origin := fixtureRepository(t)
	repositories := []apapi.ProjectCloneRepository{{Name: "backend", CloneURL: origin}}
	projects := []ManagedProject{
		{ProjectID: "chosen-id", ProjectSlug: "chosen", ProjectName: "Chosen project", WorkspaceRoot: filepath.Join(root, "chosen"), Repositories: repositories},
		{ProjectID: "other-id", ProjectSlug: "other", ProjectName: "Other project", WorkspaceRoot: filepath.Join(root, "other"), Repositories: repositories},
	}
	driver := &fixtureDriver{port: port, extensionReady: true}
	manager := NewManager(ManagerOptions{Config: Config{AgentToken: "never-render-agent-credential"}, ProjectsFile: manifestFile(t, Manifest{ExtensionVSIX: "/mainpath.vsix", Projects: projects}), Driver: driver, Setup: func(string, []projectclone.RepositoryResult) error { return nil }})
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(manager)
	defer server.Close()
	page, err := http.Get(server.URL + "/project/chosen/")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(page.Body)
	page.Body.Close()
	if page.StatusCode != http.StatusOK || !strings.Contains(page.Header.Get("Content-Type"), "text/html") {
		t.Fatalf("selected project landing page unavailable: %d", page.StatusCode)
	}
	if !strings.Contains(string(body), `data-project="chosen-id"`) || !strings.Contains(string(body), `data-slug="chosen"`) || !strings.Contains(string(body), "Prepare and open VS Code") {
		t.Fatal("landing page did not target the selected project's explicit start action")
	}
	if strings.Contains(string(body), "other-id") || strings.Contains(string(body), "never-render-agent-credential") {
		t.Fatal("unrelated project or credential rendered in landing page")
	}
	driver.mu.Lock()
	before := len(driver.started)
	driver.mu.Unlock()
	if before != 0 {
		t.Fatal("GET started a project")
	}
	response, err := http.Post(server.URL+"/projects/chosen/start", "application/json", strings.NewReader(`{"projectId":"chosen-id"}`))
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != http.StatusAccepted {
		t.Fatalf("explicit start returned %d", response.StatusCode)
	}
	deadline := time.Now().Add(3 * time.Second)
	var ready ProjectInstance
	for {
		status, err := http.Get(server.URL + "/api/overview/projects")
		if err != nil {
			t.Fatal(err)
		}
		var overview struct {
			Projects []ProjectInstance `json:"projects"`
		}
		err = json.NewDecoder(status.Body).Decode(&overview)
		status.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		for _, current := range overview.Projects {
			if current.ProjectID == "chosen-id" {
				ready = current
			}
		}
		if ready.Status == "running" && ready.ExtensionReady {
			break
		}
		if ready.Status == "error" || time.Now().After(deadline) {
			t.Fatalf("selected project did not become ready: %+v", ready)
		}
		time.Sleep(5 * time.Millisecond)
	}
	editor, err := http.Get(server.URL + "/project/chosen/")
	if err != nil {
		t.Fatal(err)
	}
	content, _ := io.ReadAll(editor.Body)
	editor.Body.Close()
	if editor.StatusCode != http.StatusOK || string(content) != "selected editor is ready" {
		t.Fatal("ready project did not open its editor")
	}
	driver.mu.Lock()
	started := append([]string(nil), driver.started...)
	driver.mu.Unlock()
	if len(started) != 1 || started[0] != "chosen-id" {
		t.Fatalf("incorrect project started: %v", started)
	}
	if _, err := os.Stat(projects[1].WorkspaceRoot); !os.IsNotExist(err) {
		t.Fatal("unselected project files were prepared")
	}
}

func TestStoppedProjectAssetsAndWebSocketsNeverBecomeStartPages(t *testing.T) {
	driver := &fixtureDriver{extensionReady: true}
	manager := NewManager(ManagerOptions{Driver: driver})
	manager.manifest = Manifest{Projects: []ManagedProject{{ProjectID: "id", ProjectSlug: "chosen", ProjectName: `<script>bad()</script>`}}}
	for _, value := range []struct{ method, path, upgrade string }{
		{"GET", "/project/chosen/asset.js", ""},
		{"GET", "/project/chosen//", ""},
		{"GET", "/project/chosen%2f", ""},
		{"HEAD", "/project/chosen/", ""},
		{"POST", "/project/chosen/", ""},
		{"GET", "/project/chosen/", "websocket"},
	} {
		request := httptest.NewRequest(value.method, "http://localhost:9400"+value.path, nil)
		request.Header.Set("Upgrade", value.upgrade)
		response := httptest.NewRecorder()
		manager.ServeHTTP(response, request)
		if response.Code != http.StatusServiceUnavailable || strings.Contains(response.Body.String(), "data-action") {
			t.Fatalf("asset/method/upgrade unexpectedly served a start page: %+v: %d", value, response.Code)
		}
	}
	response := httptest.NewRecorder()
	manager.ServeHTTP(response, httptest.NewRequest("GET", "http://localhost:9400/project/chosen/", nil))
	if response.Code != http.StatusOK || strings.Contains(response.Body.String(), `<script>bad()</script>`) {
		t.Fatal("project name was not escaped")
	}
	if len(driver.started) != 0 || len(manager.instances) != 0 {
		t.Fatal("a read or WebSocket upgrade started a process")
	}
}

func TestRevokedOrUnassignedDeepLinkAndStartRemainForbidden(t *testing.T) {
	driver := &fixtureDriver{extensionReady: true}
	manifest := Manifest{Projects: []ManagedProject{{ProjectID: "chosen-id", ProjectSlug: "chosen", ProjectName: "Chosen"}}}
	path := manifestFile(t, manifest)
	manager := NewManager(ManagerOptions{Driver: driver, ProjectsFile: path})
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	landing := httptest.NewRecorder()
	manager.ServeHTTP(landing, httptest.NewRequest("GET", "http://localhost:9400/project/chosen/", nil))
	if landing.Code != http.StatusOK {
		t.Fatal("assigned deep link did not open")
	}
	if err := os.WriteFile(path, []byte(`{"projects":[]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := manager.Refresh(context.Background()); err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"chosen", "never-assigned"} {
		for _, method := range []string{"GET", "POST"} {
			url := "http://localhost:9400/project/" + target + "/"
			if method == "POST" {
				url = "http://localhost:9400/projects/" + target + "/start"
			}
			response := httptest.NewRecorder()
			manager.ServeHTTP(response, httptest.NewRequest(method, url, strings.NewReader(`{"projectId":"chosen-id"}`)))
			if response.Code != http.StatusForbidden {
				t.Fatalf("revoked/unassigned %s accepted: %d", method, response.Code)
			}
		}
	}
	if len(driver.started) != 0 || len(manager.instances) != 0 {
		t.Fatal("revoked or unassigned project was started")
	}
}
