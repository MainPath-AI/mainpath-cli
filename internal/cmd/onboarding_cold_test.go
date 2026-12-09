//go:build !windows

package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Each command runs as a separate CLI process with the minimal environment
// inherited by a cloud agent, without sourcing the user's shell profile.
func TestOnboardingToolsFromColdShell(t *testing.T) {
	if command := os.Getenv("MP_TEST_COLD_COMMAND"); command != "" {
		root := NewRootCmd("test", "0")
		root.SetArgs([]string{command})
		if err := root.Execute(); err != nil {
			t.Fatal(err)
		}
		return
	}
	home, project := t.TempDir(), t.TempDir()
	write := func(path, body string, mode os.FileMode) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(project, ".application-platform", "run-local.json"), `{"projectId":"project","techStack":"hugo"}`, 0600)
	write(filepath.Join(project, ".tool-versions"), "hugo 0.145.0\n", 0600)
	write(filepath.Join(project, ".sops.yaml"), "{}\n", 0600)
	systemBin := filepath.Join(home, "base-bin")
	write(filepath.Join(systemBin, "git"), "#!/bin/sh\nexit 0\n", 0700)
	hugo := filepath.Join(home, ".asdf", "installs", "hugo", "0.145.0", "bin", "hugo")
	write(hugo, "#!/bin/sh\nexit 0\n", 0700)
	write(filepath.Join(home, ".asdf", "bin", "asdf"), "#!/bin/sh\n[ \"$1 $2\" = 'which hugo' ] || exit 1\nprintf '%s\\n' \"$HOME/.asdf/installs/hugo/0.145.0/bin/hugo\"\n", 0700)
	if err := os.MkdirAll(filepath.Join(home, ".asdf", "shims"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(hugo, filepath.Join(home, ".asdf", "shims", "hugo")); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(home, ".local", "share", "ap", "tools", "sops"), "#!/bin/sh\nexit 0\n", 0700)
	var reports []map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/my/projects":
			fmt.Fprint(w, `[{"id":"project"}]`)
		case "/my/projects/project/setup-tools":
			var row map[string]any
			if err := json.NewDecoder(r.Body).Decode(&row); err != nil {
				t.Error(err)
			}
			reports = append(reports, row)
			fmt.Fprint(w, `{}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	run := func(name string) (string, error) {
		t.Helper()
		cmd := exec.Command(os.Args[0], "-test.run=^TestOnboardingToolsFromColdShell$", "-test.v")
		cmd.Dir = project
		cmd.Env = []string{"HOME=" + home, "PATH=" + systemBin, "TMPDIR=" + t.TempDir(), "AP_CLI_DISABLE_AUTO_UPDATE=1", "AP_BACKEND_URL=" + server.URL, "AP_API_KEY=test", "MP_TEST_COLD_COMMAND=" + name}
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	if out, err := run("confirm"); err != nil {
		t.Fatalf("confirm: %s", out)
	}
	if len(reports) == 0 || reports[len(reports)-1]["ready"] != true {
		t.Fatal("missing ready acknowledgement")
	}
	if out, err := run("doctor"); err != nil {
		t.Fatalf("cold doctor: %s", out)
	}
	if err := os.Remove(hugo); err != nil {
		t.Fatal(err)
	}
	if out, err := run("confirm"); err == nil || !strings.Contains(out, "Hugo") {
		t.Fatalf("confirm ignored broken executable: %s", out)
	}
	if reports[len(reports)-1]["ready"] != false {
		t.Fatal("broken executable marked ready")
	}
	if out, err := run("doctor"); err == nil || !strings.Contains(out, "Hugo") {
		t.Fatalf("doctor ignored broken executable: %s", out)
	}
}
