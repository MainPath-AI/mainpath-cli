package confirm

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestPlanUsesOnlyToolsTheProjectNeeds(t *testing.T) {
	appAndAPI := Plan([]Repo{
		{TechStack: "flutter", Versions: []Version{{Plugin: "flutter", Version: "3.35.1"}}},
		{TechStack: "nestjs", NeedsDocker: true, Versions: []Version{{Plugin: "nodejs", Version: "22.14.0"}}},
	}, "linux")
	if got, want := toolIDs(appAndAPI), []string{"git", "asdf", "flutter@3.35.1", "nodejs@22.14.0", "docker"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("app+api = %v, want %v", got, want)
	}

	homepage := Plan([]Repo{
		{TechStack: "hugo", Versions: []Version{{Plugin: "hugo", Version: "0.145.0"}}},
	}, "linux")
	if got, want := toolIDs(homepage), []string{"git", "asdf", "hugo@0.145.0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("homepage = %v, want %v", got, want)
	}

	iosLinux := toolIDs(Plan([]Repo{{TechStack: "native-ios", HasIos: true}}, "linux"))
	if got, want := iosLinux, []string{"git"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ios on linux = %v, want %v", got, want)
	}
	iosMac := toolIDs(Plan([]Repo{{TechStack: "native-ios", HasIos: true}}, "darwin"))
	if got, want := iosMac, []string{"git", "xcodebuild"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("ios on mac = %v, want %v", got, want)
	}

	windows := toolIDs(Plan([]Repo{{TechStack: "flutter", Versions: []Version{{Plugin: "flutter", Version: "3.35.1"}}}}, "windows"))
	if got, want := windows, []string{"git", "flutter@3.35.1"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("windows = %v, want %v", got, want)
	}
}

func TestRunReportsPinnedToolsAndSkipsUnneededOnes(t *testing.T) {
	root := t.TempDir()
	writeRepo(t, filepath.Join(root, "app"), "flutter", "flutter 3.35.1\n", false)
	writeRepo(t, filepath.Join(root, "api"), "nestjs", "nodejs 22.14.0\n", true)
	manifest := `{
	  "project": {"id": "demo"},
	  "categories": [{"repositories": [
	    {"relativePath": "app", "techStack": {"id": "flutter"}},
	    {"relativePath": "api", "techStack": {"id": "nestjs"}},
	    {"relativePath": "../escape", "techStack": {"id": "flutter"}}
	  ]}]
	}`
	manifestDir := filepath.Join(root, "local-configuration", ".application-platform")
	if err := os.MkdirAll(manifestDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(manifestDir, "workspace.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}

	asdfReady := false
	var installed []string
	var reports []Report
	err := Run(Options{
		StartDir: filepath.Join(root, "app"),
		HostOS:   "linux",
		LookPath: func(name string) bool {
			return name == "git" || (name == "asdf" && asdfReady)
		},
		Installed: func(string, string) bool { return false },
		Verify:    func(Tool) error { return nil },
		Install: func(tool Tool) error {
			installed = append(installed, tool.ID)
			return nil
		},
		EnsureAsdf: func() error {
			asdfReady = true
			return nil
		},
		Resolve: func(ref string) (string, error) {
			if ref != "demo" {
				t.Fatalf("resolved %q", ref)
			}
			return "project-uuid", nil
		},
		Report: func(projectID string, report Report) error {
			if projectID != "project-uuid" {
				t.Fatalf("project %q", projectID)
			}
			copied := Report{Ready: report.Ready, Tools: append([]ReportedTool(nil), report.Tools...)}
			reports = append(reports, copied)
			return nil
		},
	})
	if err == nil || !strings.Contains(err.Error(), "Docker") {
		t.Fatalf("expected docker to stay missing, got %v", err)
	}
	if got, want := installed, []string{"flutter@3.35.1", "nodejs@22.14.0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("installed = %v, want %v", got, want)
	}
	if len(reports) < 2 {
		t.Fatalf("expected progress reports, got %d", len(reports))
	}
	if reports[0].Ready || reports[0].Tools[0].Status != StatusPending {
		t.Fatalf("first report = %+v", reports[0])
	}
	last := reports[len(reports)-1]
	if last.Ready {
		t.Fatal("docker missing should keep the report unfinished")
	}
	status := map[string]string{}
	for _, tool := range last.Tools {
		status[tool.ID] = tool.Status
	}
	if status["flutter@3.35.1"] != StatusInstalled || status["nodejs@22.14.0"] != StatusInstalled || status["docker"] != StatusMissing || status["git"] != StatusInstalled {
		t.Fatalf("final status = %v", status)
	}
}

func TestRunInstallsAndroidSDKWhenAdbIsMissing(t *testing.T) {
	root := t.TempDir()
	writeRepo(t, root, "react-native-expo", "nodejs 22.14.0\n", false)
	body := `{
	  "version": 1,
	  "projectId": "demo",
	  "techStack": "react-native-expo",
	  "expo": {"hasAndroid": true}
	}`
	if err := os.WriteFile(filepath.Join(root, ".application-platform", "run-local.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	adbReady := false
	ensured := false
	err := Run(Options{
		StartDir: root,
		HostOS:   "linux",
		LookPath: func(name string) bool {
			return name == "git" || name == "asdf" || (name == "adb" && adbReady)
		},
		Installed:  func(string, string) bool { return true },
		Verify:     func(Tool) error { return nil },
		EnsureAsdf: func() error { return nil },
		EnsureAndroid: func() error {
			ensured = true
			adbReady = true
			return nil
		},
		Resolve: func(string) (string, error) { return "project-uuid", nil },
		Report:  func(string, Report) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if !ensured {
		t.Fatal("expected the Android SDK installer to run")
	}
}

func writeRepo(t *testing.T, dir, stack, tools string, docker bool) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, ".application-platform"), 0o755); err != nil {
		t.Fatal(err)
	}
	needs := "false"
	if docker {
		needs = "true"
	}
	body := `{
	  "version": 1,
	  "projectId": "from-repo",
	  "techStack": "` + stack + `",
	  "backend": {"needsDocker": ` + needs + `}
	}`
	if err := os.WriteFile(filepath.Join(dir, ".application-platform", "run-local.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".tool-versions"), []byte(tools), 0o644); err != nil {
		t.Fatal(err)
	}
}

func toolIDs(tools []Tool) []string {
	ids := make([]string, len(tools))
	for i, tool := range tools {
		ids[i] = tool.ID
	}
	return ids
}

func TestExistingAdbStillEnsuresCompleteSDK(t *testing.T) {
	called := false
	err := installTool(Options{LookPath: func(string) bool { return true }, EnsureAndroid: func() error { called = true; return nil }}, Tool{ID: "adb"}, true)
	if err != nil || !called {
		t.Fatalf("complete SDK was not checked: called=%v err=%v", called, err)
	}
}

func TestLoadBothWorkspaceLayoutsFromChildDirectories(t *testing.T) {
	for _, layout := range []string{".", "local-configuration"} {
		t.Run(layout, func(t *testing.T) {
			root := t.TempDir()
			writeRepo(t, filepath.Join(root, "app"), "hugo", "hugo 0.145.0\n", false)
			manifestDir := filepath.Join(root, layout, ".application-platform")
			if err := os.MkdirAll(manifestDir, 0700); err != nil {
				t.Fatal(err)
			}
			manifest := `{"project":{"id":"actual-project"},"categories":[{"repositories":[{"relativePath":"app"}]}]}`
			if err := os.WriteFile(filepath.Join(manifestDir, "workspace.json"), []byte(manifest), 0600); err != nil {
				t.Fatal(err)
			}
			for _, start := range []string{filepath.Join(root, "app", ".application-platform"), manifestDir, root} {
				got, err := Load(start)
				if err != nil || got.ProjectRef != "actual-project" || len(got.Repos) != 1 || got.Repos[0].Root != filepath.Join(root, "app") {
					t.Fatalf("Load(%s): %#v, %v", start, got, err)
				}
			}
		})
	}
}

func TestWorkspaceIncludesSopsForSiblingGitopsCheckout(t *testing.T) {
	root := t.TempDir()
	writeRepo(t, filepath.Join(root, "app"), "hugo", "", false)
	manifestDir := filepath.Join(root, ".application-platform")
	if err := os.MkdirAll(manifestDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(manifestDir, "workspace.json"), []byte(`{"project":{"id":"demo"},"categories":[{"repositories":[{"relativePath":"app"}]}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	gitops := filepath.Join(root, "gitops-configuration")
	if err := os.Mkdir(gitops, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(gitops, ".sops.yaml"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if ids := toolIDs(Plan(loaded.Repos, "linux")); !reflect.DeepEqual(ids, []string{"git", "hugo", "sops"}) {
		t.Fatalf("project tools=%v", ids)
	}
}
