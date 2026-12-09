package precommit

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func TestFindProtectedFiles(t *testing.T) {
	globs := config.ApplicationPlatformProtectedGlobs()
	staged := []string{
		".gitlab-ci.yml",
		"src/main.go",
		".application-platform/run-local.json",
		".application-platform/README.md",
		".application-platform/variants/berlin/variant.json",
		".application-platform/variants/berlin/ios/fastlane/screenshots/de-DE/a.png",
	}
	blocked := findProtectedFiles(staged, append([]string{".gitlab-ci.yml"}, globs...))
	want := map[string]bool{
		".gitlab-ci.yml":                                     true,
		".application-platform/run-local.json":               true,
		".application-platform/README.md":                    true,
		".application-platform/variants/berlin/variant.json": true,
	}
	if len(blocked) != 4 {
		t.Fatalf("blocked = %v, want 4 entries", blocked)
	}
	for _, path := range blocked {
		if !want[path] {
			t.Fatalf("unexpected blocked file %s in %v", path, blocked)
		}
	}
}

func TestIsGitopsCustomYAML(t *testing.T) {
	cases := map[string]bool{
		"configurations/prod/custom.yaml":                         true,
		"gitops-configuration/configurations/dev/custom.yaml":     true,
		"configurations/prod/generated.yaml":                      false,
		"gitops-configuration/configurations/prod/generated.yaml": false,
		"src/custom.yaml": false,
	}
	for path, want := range cases {
		if got := isGitopsCustomYAML(path); got != want {
			t.Fatalf("isGitopsCustomYAML(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestIsGitopsSecretsYAML(t *testing.T) {
	cases := map[string]bool{
		"configurations/prod/custom.yaml":                        true,
		"configurations/dev/generated.yaml":                      true,
		"gitops-configuration/configurations/dev/generated.yaml": true,
		"src/custom.yaml":                                        false,
		"configurations/prod/versions.yaml":                      false,
	}
	for path, want := range cases {
		if got := isGitopsSecretsYAML(path); got != want {
			t.Fatalf("isGitopsSecretsYAML(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestIsGitopsGeneratedYAML(t *testing.T) {
	cases := map[string]bool{
		"configurations/dev/generated.yaml":                       true,
		"gitops-configuration/configurations/prod/generated.yaml": true,
		"configurations/dev/custom.yaml":                          false,
	}
	for path, want := range cases {
		if got := isGitopsGeneratedYAML(path); got != want {
			t.Fatalf("isGitopsGeneratedYAML(%q) = %v, want %v", path, got, want)
		}
	}
}

func TestProtectedGlobMatching(t *testing.T) {
	globs := config.RewriteLegacyApplicationPlatformGlob([]string{
		".gitlab-ci.yml",
		".application-platform/**",
		"env/*.generated.env",
	})
	files := []string{
		".gitlab-ci.yml",
		".application-platform/run-local.json",
		".application-platform/README.md",
		".application-platform/variants/berlin/variant.json",
		"env/local.generated.env",
		"env/local.custom.env",
		".application-platform/variants/berlin/ios/fastlane/screenshots/de-DE/a.png",
	}
	for _, file := range files {
		matched := false
		for _, glob := range globs {
			ok, _ := doublestar.Match(glob, file)
			if ok {
				matched = true
				break
			}
		}
		switch file {
		case "env/local.custom.env",
			".application-platform/variants/berlin/ios/fastlane/screenshots/de-DE/a.png":
			if matched {
				t.Fatalf("%s should not match protected globs %v", file, globs)
			}
		default:
			if !matched {
				t.Fatalf("expected %q to match a protected glob %v", file, globs)
			}
		}
	}
}

func TestProtectedGlobsHomepageRepo(t *testing.T) {
	repoRoot := filepath.Join("..", "homepagecontent", "testdata", "valid")
	rctx := &repo.Context{
		Root: repoRoot,
		Config: &config.RunLocal{
			Category:  "homepages",
			TechStack: "hugo",
		},
	}
	globs, err := protectedGlobs(rctx)
	if err != nil {
		t.Fatalf("protectedGlobs: %v", err)
	}
	for _, glob := range globs {
		if glob == ".application-platform/**" ||
			glob == ".application-platform/run-local.json" ||
			glob == ".application-platform/README.md" ||
			glob == ".application-platform/**/variant.json" {
			t.Fatalf("homepage repo should not protect %s, got %v", glob, globs)
		}
	}
	staged := []string{".pages.yml"}
	blocked := findProtectedFiles(staged, globs)
	if len(blocked) != 0 {
		t.Fatalf("blocked = %v, want none for homepage content path", blocked)
	}
}

func TestFindPackageJSONWithoutLockFile(t *testing.T) {
	repoRoot := initTestGitRepo(t)

	writeFile(t, repoRoot, "package.json", `{"name":"root"}`)
	missing, err := findPackageJSONWithoutLockFile(repoRoot)
	if err != nil {
		t.Fatalf("findPackageJSONWithoutLockFile: %v", err)
	}
	if len(missing) != 1 || missing[0] != "package.json" {
		t.Fatalf("missing = %v, want [package.json]", missing)
	}

	writeFile(t, repoRoot, "package-lock.json", `{}`)
	gitAdd(t, repoRoot, "package-lock.json")
	missing, err = findPackageJSONWithoutLockFile(repoRoot)
	if err != nil {
		t.Fatalf("findPackageJSONWithoutLockFile: %v", err)
	}
	if len(missing) != 0 {
		t.Fatalf("missing = %v, want none", missing)
	}

	writeFile(t, repoRoot, "backend/package.json", `{"name":"backend"}`)
	gitAdd(t, repoRoot, "backend/package.json")
	missing, err = findPackageJSONWithoutLockFile(repoRoot)
	if err != nil {
		t.Fatalf("findPackageJSONWithoutLockFile: %v", err)
	}
	if len(missing) != 1 || missing[0] != "backend/package.json" {
		t.Fatalf("missing = %v, want [backend/package.json]", missing)
	}
}

func initTestGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	runGit(t, dir, "init")
	runGit(t, dir, "config", "user.email", "test@example.com")
	runGit(t, dir, "config", "user.name", "Test User")
	return dir
}

func writeFile(t *testing.T, root, relPath, content string) {
	t.Helper()
	path := filepath.Join(root, relPath)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	gitAdd(t, root, relPath)
}

func gitAdd(t *testing.T, root, relPath string) {
	t.Helper()
	runGit(t, root, "add", relPath)
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}
