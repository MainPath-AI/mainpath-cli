package stackdetect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectHugoFolder(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "hugo.toml"), "baseURL = 'https://example.com'\n")
	mustWrite(t, filepath.Join(root, "content", "_index.md"), "# Home\n")

	repos, err := Detect(root)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(repos) != 1 {
		t.Fatalf("got %d repos, want 1: %+v", len(repos), repos)
	}
	if repos[0].Type != TypeHomepage || repos[0].TechStack != "hugo" {
		t.Fatalf("got %s/%s, want homepage/hugo", repos[0].Type, repos[0].TechStack)
	}
}

func TestDetectFlutterPubspec(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "pubspec.yaml"), ""+
		"name: hello\n"+
		"environment:\n"+
		"  sdk: '>=3.0.0 <4.0.0'\n"+
		"flutter:\n"+
		"  uses-material-design: true\n")
	mustWrite(t, filepath.Join(root, "lib", "main.dart"), "void main() {}\n")

	repos, err := Detect(root)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(repos) != 1 || repos[0].Type != TypeApp || repos[0].TechStack != "flutter" {
		t.Fatalf("got %+v, want app/flutter", repos)
	}
}

func TestDetectUnknownStack(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "package.json"), `{"name":"express-app","dependencies":{"express":"^4.0.0"}}`)
	mustWrite(t, filepath.Join(root, "index.js"), "console.log('hi')\n")

	_, err := Detect(root)
	if err == nil {
		t.Fatal("expected unsupported stack error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "unsupported stack") {
		t.Fatalf("error %q should mention unsupported stack", msg)
	}
	for _, stack := range []string{"flutter", "hugo", "nestjs", "fastapi"} {
		if !strings.Contains(msg, stack) {
			t.Fatalf("error %q should list %s", msg, stack)
		}
	}
}

func TestDetectUnknownExpressWithMain(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "package.json"), `{"name":"express-app","main":"index.js","dependencies":{"express":"^4.0.0"}}`)
	_, err := Detect(root)
	if err == nil {
		t.Fatal("express app must not be classified as npm package")
	}
}

func TestDetectReadmeOnlyIsNotGenericRepo(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "README.md"), "# Notes\n")
	if _, err := Detect(root); err == nil {
		t.Fatal("a README-only folder must not be detected as generic-repo")
	}
}

func TestDetectEmptyDir(t *testing.T) {
	root := t.TempDir()
	_, err := Detect(root)
	if err == nil {
		t.Fatal("expected error for empty dir")
	}
	if !strings.Contains(err.Error(), FormatAllowed()) {
		t.Fatalf("error should include allowed stacks, got %q", err.Error())
	}
}

func TestDetectSiblingHugoAndNest(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "homepage", "hugo.yaml"), "baseURL: https://example.com\n")
	mustWrite(t, filepath.Join(root, "homepage", "content", "_index.md"), "# Home\n")
	mustWrite(t, filepath.Join(root, "backend", "nest-cli.json"), `{"collection":"@nestjs/schematics"}`)
	mustWrite(t, filepath.Join(root, "backend", "package.json"), `{"name":"api","dependencies":{"@nestjs/core":"^11.0.0"}}`)

	repos, err := Detect(root)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	got := map[string]string{}
	for _, repo := range repos {
		got[repo.RelPath] = repo.Type + "/" + repo.TechStack
	}
	if got["homepage"] != "homepage/hugo" {
		t.Fatalf("homepage = %q, repos=%+v", got["homepage"], repos)
	}
	if got["backend"] != "backend/nestjs" {
		t.Fatalf("backend = %q, repos=%+v", got["backend"], repos)
	}
}

func TestDetectUnknownSiblingFails(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "homepage", "hugo.toml"), "baseURL = 'https://example.com'\n")
	mustWrite(t, filepath.Join(root, "homepage", "content", "_index.md"), "# Home\n")
	mustWrite(t, filepath.Join(root, "legacy", "package.json"), `{"name":"rails-ui","dependencies":{"express":"1"}}`)

	_, err := Detect(root)
	if err == nil {
		t.Fatal("expected error because legacy/ is unsupported")
	}
	if !strings.Contains(err.Error(), "legacy") {
		t.Fatalf("error should name unknown path, got %q", err.Error())
	}
}

func TestDetectDartPackageWithoutFlutter(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "pubspec.yaml"), ""+
		"name: shared\n"+
		"environment:\n"+
		"  sdk: '>=3.0.0 <4.0.0'\n")
	repos, err := Detect(root)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(repos) != 1 || repos[0].Type != TypePackage || repos[0].TechStack != "dart-package" {
		t.Fatalf("got %+v, want package/dart-package", repos)
	}
}

func TestIsAllowed(t *testing.T) {
	if !IsAllowed("homepage", "hugo") {
		t.Fatal("hugo should be allowed")
	}
	if IsAllowed("homepage", "jekyll") {
		t.Fatal("jekyll should not be allowed")
	}
	if !IsAllowed("app", "native-macos") {
		t.Fatal("native-macos should be allowed")
	}
	if !IsAllowed("app", "native-windows") {
		t.Fatal("native-windows should be allowed")
	}
	if !IsAllowed("package", "generic-repo") {
		t.Fatal("generic-repo should be allowed")
	}
}

func TestDetectNativeMacosMarker(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, ".native-macos"), "")
	mustWrite(t, filepath.Join(root, "macos", "App.xcodeproj", "project.pbxproj"), "")
	repos, err := Detect(root)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(repos) != 1 || repos[0].Type != TypeApp || repos[0].TechStack != "native-macos" {
		t.Fatalf("got %+v, want app/native-macos", repos)
	}
}

func TestDetectNativeWindowsMarker(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, ".native-windows"), "")
	mustWrite(t, filepath.Join(root, "windows", "App.csproj"), "<Project />\n")
	repos, err := Detect(root)
	if err != nil {
		t.Fatalf("Detect: %v", err)
	}
	if len(repos) != 1 || repos[0].Type != TypeApp || repos[0].TechStack != "native-windows" {
		t.Fatalf("got %+v, want app/native-windows", repos)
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
