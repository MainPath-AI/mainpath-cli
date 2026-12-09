package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestConfirmUsesSelectedEnvironmentAuthentication(t *testing.T) {
	t.Setenv("AP_BACKEND_URL", "https://selected.example.test")
	t.Setenv("AP_API_KEY", "setup-test-key")
	auth.SetCommandOverrides(auth.CommandOverrides{})
	t.Cleanup(func() { auth.SetCommandOverrides(auth.CommandOverrides{}) })
	client, err := signedInClient()
	if err != nil {
		t.Fatal(err)
	}
	if client.Credentials().BackendURL != "https://selected.example.test" || client.Credentials().APIKey != "setup-test-key" {
		t.Fatal("confirm ignored selected setup authentication")
	}
}

func TestConfirmSendsAttemptInEveryReportAndStillAcceptsOldCommands(t *testing.T) {
	t.Setenv("AP_CLI_DISABLE_AUTO_UPDATE", "1")
	t.Setenv("AP_API_KEY", "fixture")
	fixture := t.TempDir()
	dir := filepath.Join(fixture, ".application-platform")
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "run-local.json"), []byte(`{"projectId":"project-fixture"}`), 0600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(fixture)
	for _, attempt := range []string{"ae093ff3-9bf6-420b-a602-b72014b68487", ""} {
		var reports []map[string]any
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/my/projects":
				fmt.Fprint(w, `[{"id":"project-fixture"}]`)
			case "/my/projects/project-fixture/setup-tools":
				var body map[string]any
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				reports = append(reports, body)
				fmt.Fprint(w, `{}`)
			default:
				http.NotFound(w, r)
			}
		}))
		t.Setenv("AP_BACKEND_URL", server.URL)
		cmd := newConfirmCmd()
		args := []string{}
		if attempt != "" {
			args = append(args, "--setup-attempt", attempt)
		}
		cmd.SetArgs(args)
		err := cmd.Execute()
		server.Close()
		if err != nil || len(reports) < 3 || reports[len(reports)-1]["ready"] != true {
			t.Fatalf("reports=%v err=%v", reports, err)
		}
		for _, body := range reports {
			value, present := body["attemptId"]
			if attempt == "" && present || attempt != "" && value != attempt {
				t.Errorf("report attempt=%v (present %v), want %q", value, present, attempt)
			}
		}
	}
}
