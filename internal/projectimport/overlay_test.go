package projectimport

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestOverlayLeavesGeneratedFilesAlone(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()

	mustWrite(t, filepath.Join(src, "content", "_index.md"), "# Local home\n")
	mustWrite(t, filepath.Join(src, ".gitlab-ci.yml"), "user-ci: true\n")
	mustWrite(t, filepath.Join(src, "env", "local.generated.env"), "FROM_USER=1\n")
	mustWrite(t, filepath.Join(src, "env", "local.custom.env"), "FROM_USER_CUSTOM=1\n")
	mustWrite(t, filepath.Join(src, ".application-platform", "run-local.json"), `{"version":1,"techStack":"user"}`)
	mustWrite(t, filepath.Join(src, "README.md"), "local readme\n")

	mustWrite(t, filepath.Join(dst, ".gitlab-ci.yml"), "platform-ci: true\n")
	mustWrite(t, filepath.Join(dst, "env", "local.generated.env"), "FROM_PLATFORM=1\n")
	mustWrite(t, filepath.Join(dst, ".application-platform", "run-local.json"), `{"version":1,"techStack":"hugo"}`)
	mustWrite(t, filepath.Join(dst, "README.md"), "scaffold readme\n")

	stats, err := OverlayTree(src, dst)
	if err != nil {
		t.Fatalf("OverlayTree: %v", err)
	}
	if stats.Copied == 0 {
		t.Fatal("expected copied files")
	}
	if stats.Skipped == 0 {
		t.Fatal("expected skipped generated files")
	}

	assertFile(t, filepath.Join(dst, ".gitlab-ci.yml"), "platform-ci: true\n")
	assertFile(t, filepath.Join(dst, "env", "local.generated.env"), "FROM_PLATFORM=1\n")
	assertFile(t, filepath.Join(dst, ".application-platform", "run-local.json"), `{"version":1,"techStack":"hugo"}`)
	assertFile(t, filepath.Join(dst, "env", "local.custom.env"), "FROM_USER_CUSTOM=1\n")
	assertFile(t, filepath.Join(dst, "content", "_index.md"), "# Local home\n")
	assertFile(t, filepath.Join(dst, "README.md"), "local readme\n")
}

func TestOverlaySkipsGitDir(t *testing.T) {
	src := t.TempDir()
	dst := t.TempDir()
	mustWrite(t, filepath.Join(src, ".git", "HEAD"), "user-head\n")
	mustWrite(t, filepath.Join(src, "app.go"), "package app\n")
	mustWrite(t, filepath.Join(dst, ".git", "HEAD"), "platform-head\n")

	if _, err := OverlayTree(src, dst); err != nil {
		t.Fatalf("OverlayTree: %v", err)
	}
	assertFile(t, filepath.Join(dst, ".git", "HEAD"), "platform-head\n")
	assertFile(t, filepath.Join(dst, "app.go"), "package app\n")
}

func TestIsProtectedRel(t *testing.T) {
	if !IsProtectedRel(".gitlab-ci.yml", false, nil) {
		t.Fatal("expected .gitlab-ci.yml protected")
	}
	if !IsProtectedRel("env/dev.generated.env", false, nil) {
		t.Fatal("expected generated env protected")
	}
	if IsProtectedRel("env/local.custom.env", false, nil) {
		t.Fatal("custom env should be writable")
	}
	if IsProtectedRel("content/_index.md", false, nil) {
		t.Fatal("content should be writable")
	}
}

func mustWrite(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertFile(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(got) != want {
		t.Fatalf("%s = %q, want %q", path, string(got), want)
	}
}

func TestProtectedGlobsIncludeGeneratedEnv(t *testing.T) {
	joined := strings.Join(protectedGlobs(), "\n")
	if !strings.Contains(joined, "env/*.generated.env") {
		t.Fatalf("missing generated env glob in %s", joined)
	}
	if !strings.Contains(joined, ".gitlab-ci.yml") {
		t.Fatalf("missing gitlab-ci glob in %s", joined)
	}
}
