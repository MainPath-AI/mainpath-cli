package projectimport

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func testGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func TestImportResumesAfterUnknownCreateAndRejectedPush(t *testing.T) {
	for _, alreadyPushed := range []bool{false, true} {
		t.Run(fmt.Sprintf("remoteAlreadyContainsCommit=%t", alreadyPushed), func(t *testing.T) {
			checkImportRetry(t, alreadyPushed)
		})
	}
}

func checkImportRetry(t *testing.T, alreadyPushed bool) {
	t.Helper()
	for _, key := range []string{"GIT_AUTHOR_NAME", "GIT_COMMITTER_NAME"} {
		t.Setenv(key, "Import QA")
	}
	for _, key := range []string{"GIT_AUTHOR_EMAIL", "GIT_COMMITTER_EMAIL"} {
		t.Setenv(key, "import@example.test")
	}
	base := t.TempDir()
	remote := filepath.Join(base, "upstream")
	source := filepath.Join(base, "source")
	writeTestFile(t, filepath.Join(remote, ".application-platform", "run-local.json"), `{"version":1,"category":"homepages","techStack":"hugo"}`)
	writeTestFile(t, filepath.Join(remote, ".gitlab-ci.yml"), "generated")
	testGit(t, remote, "init", "-b", "main")
	testGit(t, remote, "add", ".")
	testGit(t, remote, "commit", "-m", "template")
	initial := testGit(t, remote, "rev-parse", "HEAD")
	writeTestFile(t, filepath.Join(source, "hugo.toml"), "title = 'import'\n")
	writeTestFile(t, filepath.Join(source, ".gitlab-ci.yml"), "local")

	var createIDs []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/my/organizations/org/projects/import-requests/") {
			if r.Method != "GET" {
				t.Error("status must be read only")
			}
			if len(createIDs) == 0 {
				fmt.Fprint(w, `{"status":"notStarted"}`)
			} else if alreadyPushed {
				fmt.Fprint(w, `{"status":"ready","projectId":"project-id"}`)
			} else {
				fmt.Fprint(w, `{"status":"pending","projectId":"project-id"}`)
			}
			return
		}
		switch r.URL.Path {
		case "/my/organizations/org/projects":
			fmt.Fprint(w, `[{"id":"project-id","slug":"demo","name":"Demo","organizationId":"org"}]`)
		case "/auth/me":
			fmt.Fprint(w, `{"id":"owner"}`)
		case "/my/organizations/org/projects/create-project":
			var req apapi.ProjectCreateRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
				return
			}
			createIDs = append(createIDs, req.ImportRequestID)
			if len(createIDs) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			if len(createIDs) != 2 || createIDs[0] != createIDs[1] {
				t.Error("retried with a different identity or issued an extra create")
			}
			fmt.Fprint(w, `{"project":{"id":"project-id","slug":"demo","name":"Demo","organizationId":"org"}}`)
		case "/my/iac/pending-provisions":
			fmt.Fprint(w, "[]")
		case "/my/projects/project-id/iac/last-sync":
			fmt.Fprint(w, "{}")
		case "/my/local-app/projects/project-id/clone-repositories":
			json.NewEncoder(w).Encode(map[string]any{"repositories": []apapi.ProjectCloneRepository{{Name: "hugo", ComponentType: "homepage", TechStack: "hugo", CloneURL: remote}}})
		case "/auth/gitlab/config":
			fmt.Fprint(w, `{"webOrigin":"https://git.example.test"}`)
		default:
			t.Errorf("unexpected route %s", r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	client := apapi.NewClient(&auth.StoredCredentials{BackendURL: server.URL, APIKey: "test", OrganizationID: "org", OrganizationSlug: "org"})
	opts := Options{Path: source, Name: "Demo", WorkspaceRoot: filepath.Join(base, "workspace"), GitToken: "test", SkipSetup: true, Mappings: []Mapping{{Path: ".", Type: "homepage", TechStack: "hugo"}}}
	state := filepath.Join(base, "state")
	run := func() (*Result, error) { return importLocal(context.Background(), client, opts, state) }
	first, err := run()
	uuid4 := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	if err == nil || first == nil || first.Phase != "create" || !uuid4.MatchString(first.ResumeID) {
		t.Fatalf("unknown creation: %#v %v", first, err)
	}
	opts.ResumeID = "wrong"
	if _, err = run(); err == nil {
		t.Fatal("accepted mismatched import identity")
	}
	opts.ResumeID = first.ResumeID
	second, err := run()
	if err == nil || second == nil || second.Project.ID != "project-id" || len(second.Overlays) != 1 || second.Overlays[0].Phase != "push" {
		t.Fatalf("push was not checkpointed: %#v %v", second, err)
	}
	if got := testGit(t, remote, "rev-parse", "HEAD"); got != initial {
		t.Fatalf("rejected push changed remote: %s", got)
	}
	commit := second.Overlays[0].CommitSHA
	testGit(t, remote, "config", "receive.denyCurrentBranch", "updateInstead")
	// Simulate a lost acknowledgment after origin has already accepted the push.
	if alreadyPushed {
		staging := filepath.Join(filepath.Dir(second.Clone.ProjectPath), ".mainpath-import-"+second.ResumeID, second.Project.Slug, "hugo")
		testGit(t, staging, "push", "origin", commit+":refs/heads/main")
	}
	// A workspace created while the import was paused belongs to its creator.
	writeTestFile(t, filepath.Join(second.Clone.ProjectPath, "personal.txt"), "user file")
	if _, err := run(); err == nil {
		t.Fatal("replaced an unrelated checkout")
	}
	if err := os.Rename(second.Clone.ProjectPath, filepath.Join(base, "other-workspace")); err != nil {
		t.Fatal(err)
	}
	opts.ResumeID = "" // A normal repeated CLI invocation also resumes.
	done, err := run()
	if err != nil || done.Phase != "complete" || done.ResumeID != first.ResumeID || done.Overlays[0].RemoteSHA != commit {
		t.Fatalf("resume: %#v %v", done, err)
	}
	replay, err := run()
	if err != nil || replay.Overlays[0].CommitSHA != commit || testGit(t, remote, "rev-list", "--count", "HEAD") != "2" {
		t.Fatalf("completed replay: %#v %v", replay, err)
	}
	if got := testGit(t, remote, "show", "HEAD:.gitlab-ci.yml"); got != "generated" {
		t.Fatalf("changed pipeline: %s", got)
	}
	if got := testGit(t, remote, "show", "HEAD:hugo.toml"); got != "title = 'import'" {
		t.Fatalf("source missing: %s", got)
	}
	if err := os.Rename(done.Clone.ProjectPath, filepath.Join(base, "moved")); err != nil {
		t.Fatal(err)
	}
	expectedCreates := 2
	if alreadyPushed {
		expectedCreates = 1
	}
	if _, err = run(); err == nil || len(createIDs) != expectedCreates {
		t.Fatalf("reported missing workspace as complete or recreated project: %v", err)
	}
}

func TestImportJournalSerializesSameSourceAndSurvivesReopen(t *testing.T) {
	dir := t.TempDir()
	first, closeFirst, err := openJournal(dir, "binding", "plan", "")
	if err != nil {
		t.Fatal(err)
	}
	if _, unlock, err := openJournal(dir, "binding", "plan", ""); err == nil {
		unlock()
		t.Fatal("duplicate writer")
	}
	closeFirst()
	reopened, unlock, err := openJournal(dir, "binding", "plan", first.Result.ResumeID)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
	if reopened.Result.Phase != "create" || reopened.Result.ResumeID != first.Result.ResumeID {
		t.Fatalf("cannot resume previously reserved ID: %+v", reopened.Result)
	}
}

func TestImportRefusesUnrelatedChangesOnResume(t *testing.T) {
	dir, source := t.TempDir(), t.TempDir()
	testGit(t, dir, "init", "-b", "main")
	testGit(t, dir, "-c", "user.name=QA", "-c", "user.email=qa@example.test", "commit", "--allow-empty", "-m", "initial")
	writeTestFile(t, filepath.Join(source, "a.txt"), "original")
	writeTestFile(t, filepath.Join(dir, "a.txt"), "original")
	if err := verifyOverlayChanges(context.Background(), dir, source); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, filepath.Join(dir, "a.txt"), "personal change")
	if err := verifyOverlayChanges(context.Background(), dir, source); err == nil {
		t.Fatal("accepted locally modified overlay")
	}
}

func TestImportDoesNotPostToOldOrUnknownBackend(t *testing.T) {
	for _, response := range []struct {
		code int
		body string
	}{{404, ""}, {200, `{"status":"futureState"}`}, {200, `{"status":"ready"}`}} {
		t.Run(fmt.Sprint(response.code, response.body), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/my/organizations/org/projects/import-requests/test-id" {
					t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(response.code)
				fmt.Fprint(w, response.body)
			}))
			defer server.Close()
			client := apapi.NewClient(&auth.StoredCredentials{BackendURL: server.URL, APIKey: "test", OrganizationID: "org"})
			j := &journal{Result: Result{ResumeID: "test-id"}}
			if _, err := createOrResumeProject(client, apapi.ProjectCreateRequest{}, j); err == nil {
				t.Fatal("unsupported or incomplete import state was accepted")
			}
		})
	}
}
