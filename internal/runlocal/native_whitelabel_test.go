package runlocal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func TestApplyNativeWhitelabelWritesGeneratedAppJSON(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", t.TempDir())

	mustWriteFile(t, filepath.Join(root, "ios", "DemoApp.xcodeproj", "project.pbxproj"), `
				INFOPLIST_KEY_CFBundleDisplayName = "Demo";
				PRODUCT_BUNDLE_IDENTIFIER = "de.example.demo";
`)
	mustWriteFile(t, filepath.Join(root, "ios", "DemoApp", "ContentView.swift"), "struct ContentView {}")
	mustWriteFile(t, filepath.Join(root, ".application-platform", "variants", "brand-a", "variant.json"), `{
		"system_properties": {"id": "brand-a", "name": "Brand A"},
		"properties": {"ios_bundle_id": "de.example.branda", "homepage_prod_url": "brand-a.example"}
	}`)

	rctx := &repo.Context{
		Root:   root,
		Config: &config.RunLocal{TechStack: "native-ios"},
	}
	if err := applyNativeWhitelabel(rctx, "brand-a"); err != nil {
		t.Fatal(err)
	}
	if rctx.Root == root {
		t.Fatal("expected run to switch onto the generated native workdir")
	}

	generated := readFileString(t, filepath.Join(root, ".application-platform", "generated", "app.json"))
	if !strings.Contains(generated, `"id": "brand-a"`) {
		t.Fatalf("source generated app.json missing variant:\n%s", generated)
	}
	bundled := readFileString(t, filepath.Join(rctx.Root, "ios", "DemoApp", "app.json"))
	if !strings.Contains(bundled, `"id": "brand-a"`) {
		t.Fatalf("bundled app.json missing variant:\n%s", bundled)
	}
	if _, err := os.Stat(filepath.Join(rctx.Root, "ios", "DemoApp", "OpnvConfig.json")); err == nil {
		t.Fatal("must not write OpnvConfig.json")
	}
	if _, err := os.Stat(filepath.Join(rctx.Root, "ios", "DemoApp", "assets", "app.json")); err == nil {
		t.Fatal("must not copy app.json into assets/ as well — Xcode would emit duplicate bundle outputs")
	}

	pbx := readFileString(t, filepath.Join(rctx.Root, "ios", "DemoApp.xcodeproj", "project.pbxproj"))
	if !strings.Contains(pbx, `PRODUCT_BUNDLE_IDENTIFIER = "de.example.branda";`) {
		t.Fatalf("bundle id not patched:\n%s", pbx)
	}
	if !strings.Contains(pbx, `INFOPLIST_KEY_CFBundleDisplayName = "Brand A";`) {
		t.Fatalf("display name not patched:\n%s", pbx)
	}
}

func TestApplyNativeWhitelabelAndroidPatchesApplicationID(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", t.TempDir())

	mustWriteFile(t, filepath.Join(root, "android", "gradlew"), "#!/bin/sh\n")
	mustWriteFile(t, filepath.Join(root, "android", "app", "build.gradle"), `
android {
    namespace 'de.example.demo'
    defaultConfig {
        applicationId "de.example.demo"
    }
}
`)
	mustWriteFile(t, filepath.Join(root, "android", "app", "src", "main", "AndroidManifest.xml"), `<manifest></manifest>`)
	mustWriteFile(t, filepath.Join(root, "android", "app", "src", "main", "res", "values", "strings.xml"), `<resources><string name="app_name">Demo</string></resources>`)
	mustWriteFile(t, filepath.Join(root, ".application-platform", "variants", "brand-a", "variant.json"), `{
		"system_properties": {"id": "brand-a", "name": "Brand A"},
		"properties": {"android_bundle_id": "de.example.branda"}
	}`)

	rctx := &repo.Context{
		Root:   root,
		Config: &config.RunLocal{TechStack: "native-android"},
	}
	if err := applyNativeWhitelabel(rctx, "brand-a"); err != nil {
		t.Fatal(err)
	}

	gradle := readFileString(t, filepath.Join(rctx.Root, "android", "app", "build.gradle"))
	if !strings.Contains(gradle, `applicationId "de.example.branda"`) {
		t.Fatalf("applicationId not patched:\n%s", gradle)
	}
	if !strings.Contains(gradle, `namespace 'de.example.demo'`) {
		t.Fatalf("namespace must stay aligned with source packages:\n%s", gradle)
	}
	appJSON := readFileString(t, filepath.Join(rctx.Root, "android", "app", "src", "main", "assets", "app.json"))
	if !strings.Contains(appJSON, `"id": "brand-a"`) {
		t.Fatalf("android app.json missing variant:\n%s", appJSON)
	}
	if _, err := os.Stat(filepath.Join(rctx.Root, "android", "app", "src", "main", "assets", "OpnvConfig.json")); err == nil {
		t.Fatal("must not write OpnvConfig.json")
	}
}

func TestApplyNativeWhitelabelNoopForFlutter(t *testing.T) {
	root := t.TempDir()
	rctx := &repo.Context{
		Root:   root,
		Config: &config.RunLocal{TechStack: "flutter"},
	}
	if err := applyNativeWhitelabel(rctx, "brand-a"); err != nil {
		t.Fatal(err)
	}
	if rctx.Root != root {
		t.Fatalf("flutter root changed to %s", rctx.Root)
	}
}

func TestNativeCopySkipExcludesGitAndVariants(t *testing.T) {
	skip := nativeCopySkipFunc(nativeCopyExcludes("native-ios"))
	if !skip(".git", true) {
		t.Fatal("expected .git to be skipped")
	}
	if !skip(filepath.Join(".application-platform", "variants"), true) {
		t.Fatal("expected variants tree to be skipped")
	}
	if skip(filepath.Join(".application-platform", "generated", "app.json"), false) {
		t.Fatal("generated app.json must be copied")
	}
}

func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFileString(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
