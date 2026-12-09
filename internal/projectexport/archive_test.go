package projectexport

import (
	"os"
	"os/exec"
	"testing"
)

func TestLocalRemoteMatchesClone(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v (%s)", args, err, out)
		}
	}
	run("init")
	run("remote", "add", "origin", "https://gitlab.mainpath.ai/orgs/sample-app/sample-app/kunden-app.git")

	if localRemoteMatchesClone(dir, "") {
		// empty clone URL: local is acceptable
	} else {
		t.Fatal("empty clone URL should match local")
	}
	if localRemoteMatchesClone(dir, "https://gitlab.com/sample-app-group/kunden-app.git") {
		t.Fatal("platform origin must not count as gitlab.com clone")
	}

	run("remote", "set-url", "origin", "https://gitlab.com/sample-app-group/kunden-app.git")
	if !localRemoteMatchesClone(dir, "https://gitlab.com/sample-app-group/kunden-app.git") {
		t.Fatal("matching gitlab.com origin should be used")
	}
}
