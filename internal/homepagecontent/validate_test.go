package homepagecontent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHasConfig(t *testing.T) {
	repoRoot := filepath.Join("testdata", "valid")
	if !HasConfig(repoRoot) {
		t.Fatal("expected homepage content config")
	}
	if HasConfig(t.TempDir()) {
		t.Fatal("expected no homepage content config")
	}
}

func TestValidateValidFixture(t *testing.T) {
	repoRoot := setupFixtureRepo(t, "valid")
	issues := Validate(repoRoot)
	if len(issues) != 0 {
		t.Fatalf("issues = %#v, want none", issues)
	}
}

func TestValidateInvalidVersion(t *testing.T) {
	repoRoot := setupFixtureRepo(t, "invalid-version")
	issues := Validate(repoRoot)
	if len(issues) == 0 {
		t.Fatal("expected validation issues")
	}
	foundVersion := false
	for _, issue := range issues {
		if issue.Path == ConfigPath && issue.Message == "settings.platform.version muss 3 sein" {
			foundVersion = true
		}
	}
	if !foundVersion {
		t.Fatalf("expected version issue, got %#v", issues)
	}
}

func TestValidateInvalidComponentReference(t *testing.T) {
	repoRoot := setupFixtureRepo(t, "valid")
	pagesPath := filepath.Join(repoRoot, ConfigPath)
	data, err := os.ReadFile(pagesPath)
	if err != nil {
		t.Fatalf("read pages yml: %v", err)
	}
	updated := string(data) + "\ncontent:\n  - name: broken\n    type: file\n    path: data/broken.yaml\n    fields:\n      - name: item\n        component: missing-component\n"
	if err := os.WriteFile(pagesPath, []byte(updated), 0o644); err != nil {
		t.Fatalf("write pages yml: %v", err)
	}

	issues := Validate(repoRoot)
	if len(issues) == 0 {
		t.Fatal("expected validation issues")
	}
}

func TestShouldValidateStaged(t *testing.T) {
	cases := []struct {
		staged []string
		want   bool
	}{
		{[]string{"README.md"}, false},
		{[]string{".pages.yml"}, true},
		{[]string{"data/index.yaml"}, true},
		{[]string{"content/blog/post.md"}, true},
	}
	for _, tc := range cases {
		if got := ShouldValidateStaged(tc.staged); got != tc.want {
			t.Fatalf("ShouldValidateStaged(%v) = %v, want %v", tc.staged, got, tc.want)
		}
	}
}

func setupFixtureRepo(t *testing.T, name string) string {
	t.Helper()
	src := filepath.Join("testdata", name)
	dst := t.TempDir()
	copyDir(t, src, dst)
	return dst
}

func copyDir(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, info.Mode())
	})
	if err != nil {
		t.Fatalf("copy fixture dir: %v", err)
	}
}
