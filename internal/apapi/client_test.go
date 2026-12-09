package apapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestListWorkspaces(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/my/workspaces" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-token" {
			t.Fatalf("missing auth header")
		}
		_, _ = w.Write([]byte(`[{"id":"ws-1","slug":"demo","name":"Demo","flavor":"ubuntu","scope":"project","projectId":"p1","projectSlug":"demo","projectName":"Demo","projectIds":[],"userId":"u1","assigneeName":"User","assigneeEmail":"u@example.com","assigneeUsername":"user","vmStarted":true,"agentHealthy":true,"createdAt":"2026-01-01T00:00:00.000Z"}]`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	workspaces, err := client.ListWorkspaces()
	if err != nil {
		t.Fatalf("ListWorkspaces: %v", err)
	}
	if len(workspaces) != 1 || workspaces[0].ID != "ws-1" {
		t.Fatalf("unexpected workspaces: %+v", workspaces)
	}
}

func TestCreateProject(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/my/organizations/org-1/projects/create-project" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var req ProjectCreateRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Name != "Demo" {
			t.Fatalf("name = %q", req.Name)
		}
		_, _ = w.Write([]byte(`{"project":{"id":"p1","createdAt":"2026-01-01T00:00:00.000Z","organizationId":"org-1","slug":"demo","name":"Demo","gitlabGroupPath":"","hostingMode":"none"},"sync":{"branch":"main","commitId":"abc"}}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	result, err := client.CreateProject(ProjectCreateRequest{Name: "Demo"})
	if err != nil {
		t.Fatalf("CreateProject: %v", err)
	}
	if result.Project.ID != "p1" {
		t.Fatalf("project id = %q", result.Project.ID)
	}
}

func TestListComputers(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"computers":[{"id":"c1","organizationId":"org-1","userId":"u1","deviceId":"d1","randomHostname":"abc","displayName":"Mac","publicHostname":"abc.example.com","overviewUrl":"https://example.com","remoteDevEnabled":true,"agentHealthy":true,"assigneeName":"User","assigneeEmail":"u@example.com","assigneeUsername":"user","canAccess":true,"createdAt":"2026-01-01T00:00:00.000Z"}]}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	computers, err := client.ListComputers()
	if err != nil {
		t.Fatalf("ListComputers: %v", err)
	}
	if len(computers) != 1 || computers[0].ID != "c1" {
		t.Fatalf("unexpected computers: %+v", computers)
	}
}

func TestImportAndroidKeystore(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/my/projects/p1/android-keystores" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var req ImportAndroidKeystoreRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.FrontendConfigurationID != "android" || req.VariantID != "demo-live" {
			t.Fatalf("unexpected ids: %+v", req)
		}
		if req.KeystoreBase64 == "" || req.KeystorePassword == "" {
			t.Fatalf("missing keystore payload")
		}
		_, _ = w.Write([]byte(`{"source":"imported","alias":"upload","sha1":"BD:58:DA:AE"}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	status, err := client.ImportAndroidKeystore("p1", ImportAndroidKeystoreRequest{
		FrontendConfigurationID: "android",
		VariantID:               "demo-live",
		KeystoreBase64:          "ZGF0YQ==",
		KeystorePassword:        "secret",
		KeyAlias:                "upload",
	})
	if err != nil {
		t.Fatalf("ImportAndroidKeystore: %v", err)
	}
	if status.Source != "imported" || status.SHA1 == nil || *status.SHA1 != "BD:58:DA:AE" {
		t.Fatalf("unexpected status: %+v", status)
	}
}

func TestStartProjectLoadTest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/my/projects/p1/load-tests" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var req StartK6LoadTestRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Environment != "dev" || req.Scenario != "load-api" || req.Profile != "load" {
			t.Fatalf("unexpected body: %+v", req)
		}
		_, _ = w.Write([]byte(`{"id":"run-1","projectId":"p1","pipelineId":42,"environment":"dev","scenario":"load-api","profile":"load","status":"pending","startedAt":"2026-08-17T11:00:00.000Z","hasReport":false}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	run, err := client.StartProjectLoadTest("p1", StartK6LoadTestRequest{
		Environment: "dev",
		Scenario:    "load-api",
		Profile:     "load",
	})
	if err != nil {
		t.Fatalf("StartProjectLoadTest: %v", err)
	}
	if run.ID != "run-1" || run.PipelineID != 42 {
		t.Fatalf("unexpected run: %+v", run)
	}
}

func TestListProjectLoadTests(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/my/projects/p1/load-tests" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"scenarios":[{"id":"load-api","title":"Backend API load","file":"k6/load/api.js","profile":"load","defaultVus":10,"prodAllowed":true}],"runs":[]}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	overview, err := client.ListProjectLoadTests("p1")
	if err != nil {
		t.Fatalf("ListProjectLoadTests: %v", err)
	}
	if len(overview.Scenarios) != 1 || overview.Scenarios[0].ID != "load-api" {
		t.Fatalf("unexpected overview: %+v", overview)
	}
}

func TestDeleteProjectLoadTest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/my/projects/p1/load-tests/run-1" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"deleted":true,"id":"run-1"}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	if err := client.DeleteProjectLoadTest("p1", "run-1"); err != nil {
		t.Fatalf("DeleteProjectLoadTest: %v", err)
	}
}

func TestUploadProjectExportZip(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/my/projects/p1/export-zip" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		if r.FormValue("recipientEmail") != "developer@example.com" {
			t.Fatalf("recipient = %q", r.FormValue("recipientEmail"))
		}
		if r.FormValue("encrypted") != "false" {
			t.Fatalf("encrypted = %q", r.FormValue("encrypted"))
		}
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Fatal(err)
		}
		defer file.Close()
		if header.Filename != "project-export-sample-app.zip" {
			t.Fatalf("filename = %q", header.Filename)
		}
		_, _ = w.Write([]byte(`{"sentTo":"developer@example.com","filename":"project-export-sample-app.zip","expiresAt":"2026-10-10T12:00:00.000Z"}`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	delivery, err := client.UploadProjectExportZip(
		"p1",
		[]byte("PK\x03\x04"),
		"project-export-sample-app.zip",
		"developer@example.com",
		"de",
		"",
		false,
		false,
	)
	if err != nil {
		t.Fatalf("UploadProjectExportZip: %v", err)
	}
	if delivery.SentTo != "developer@example.com" {
		t.Fatalf("sentTo = %q", delivery.SentTo)
	}
}

func TestCreateWorkspaceSendsCologneAndOvh(t *testing.T) {
	for _, location := range []string{"cologne", "ovh"} {
		t.Run(location, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/my/organizations/org-1/workspaces/create-workspace" {
					t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
				}
				var req WorkspaceCreateRequest
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
					t.Fatal(err)
				}
				if req.Location == nil || *req.Location != location {
					t.Fatalf("location = %#v", req.Location)
				}
				if req.Flavor != "ubuntu" || req.UserID != "user-1" {
					t.Fatalf("request = %+v", req)
				}
				_, _ = w.Write([]byte(`{"workspace":{"id":"ws-1","name":"desk","flavor":"ubuntu","location":"` + location + `","scope":"user","vmStarted":false,"agentHealthy":false,"createdAt":"2026-01-01T00:00:00.000Z"},"sync":{"branch":"main","commitId":"abc"}}`))
			}))
			t.Cleanup(server.Close)

			client := NewClient(&auth.StoredCredentials{
				BackendURL:     server.URL,
				AccessToken:    "test-token",
				OrganizationID: "org-1",
			})
			result, err := client.CreateWorkspace(WorkspaceCreateRequest{
				UserID:   "user-1",
				Flavor:   "ubuntu",
				Location: &location,
			})
			if err != nil {
				t.Fatalf("CreateWorkspace: %v", err)
			}
			if result.Workspace.Location != location {
				t.Fatalf("workspace location = %q", result.Workspace.Location)
			}
		})
	}
}

func TestListOrganizationWorkspaces(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/my/organizations/org-1/workspaces" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`[{"id":"ws-1","name":"Desk","flavor":"ubuntu","location":"ovh","scope":"user","vmStarted":true,"agentHealthy":true,"createdAt":"2026-01-01T00:00:00.000Z"}]`))
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "test-token",
		OrganizationID: "org-1",
	})
	workspaces, err := client.ListOrganizationWorkspaces()
	if err != nil {
		t.Fatalf("ListOrganizationWorkspaces: %v", err)
	}
	if len(workspaces) != 1 || workspaces[0].Location != "ovh" {
		t.Fatalf("unexpected workspaces: %+v", workspaces)
	}
}
