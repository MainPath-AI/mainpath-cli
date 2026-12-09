package appmetadata

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsWhitelabel(t *testing.T) {
	root := t.TempDir()
	if IsWhitelabel(root) {
		t.Fatal("expected false")
	}
	mustMkdir(t, filepath.Join(root, ".application-platform", "variants", "kvb-live"))
	if !IsWhitelabel(root) {
		t.Fatal("expected true")
	}
}

func writeWhitelabelStoreLocale(t *testing.T, variantDir, locale string) {
	t.Helper()
	ios := filepath.Join(variantDir, "ios", "fastlane", "metadata", locale)
	mustWrite(t, filepath.Join(ios, "name.txt"), "Name")
	mustWrite(t, filepath.Join(ios, "subtitle.txt"), "Subtitle")
	mustWrite(t, filepath.Join(ios, "description.txt"), "Description text")
	mustWrite(t, filepath.Join(ios, "keywords.txt"), "keywords")
	mustWrite(t, filepath.Join(ios, "promotional_text.txt"), "Promo")
	mustWrite(t, filepath.Join(ios, "support_url.txt"), "https://example.com/support")
	mustWrite(t, filepath.Join(ios, "marketing_url.txt"), "https://example.com/")
	mustWrite(t, filepath.Join(ios, "privacy_url.txt"), "https://example.com/privacy")
	android := filepath.Join(variantDir, "android", "fastlane", "metadata", locale)
	mustWrite(t, filepath.Join(android, "title.txt"), "Name")
	mustWrite(t, filepath.Join(android, "short_description.txt"), "Subtitle")
	mustWrite(t, filepath.Join(android, "full_description.txt"), "Description text")
	mustWrite(t, filepath.Join(android, "support_url.txt"), "https://example.com/support")
	mustWrite(t, filepath.Join(android, "marketing_url.txt"), "https://example.com/")
	mustWrite(t, filepath.Join(android, "privacy_url.txt"), "https://example.com/privacy")
}

func TestCheckWhitelabelRequiresURLsPerLocale(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "pubspec.yaml"), "name: demo\n")
	v := filepath.Join(root, ".application-platform", "variants", "demo")
	mustWrite(t, filepath.Join(v, "variant.json"), `{"system_properties":{"id":"demo"}}`)
	mustWrite(t, filepath.Join(v, "app-icon.png"), "png")
	ios := filepath.Join(v, "ios", "fastlane", "metadata", "de-DE")
	mustWrite(t, filepath.Join(ios, "name.txt"), "content-long-enough")
	mustWrite(t, filepath.Join(ios, "subtitle.txt"), "content-long-enough")
	mustWrite(t, filepath.Join(ios, "description.txt"), "content-long-enough")
	mustWrite(t, filepath.Join(ios, "keywords.txt"), "content-long-enough")
	mustWrite(t, filepath.Join(ios, "promotional_text.txt"), "content-long-enough")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "title.txt"), "Name")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "short_description.txt"), "Short")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "full_description.txt"), "Full")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "phoneScreenshots", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "featureGraphic.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "sevenInchScreenshots", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "ios", "fastlane", "screenshots", "de-DE", "a.png"), "x")

	issues := Check(Options{Root: root, NeedIOS: true, NeedAndroid: true})
	if len(issues) == 0 {
		t.Fatal("expected URL issues")
	}
	found := false
	for _, issue := range issues {
		if filepath.Base(issue.Path) == "support_url.txt" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected support_url issue, got %#v", issues)
	}
}

func TestCheckWhitelabelOK(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "package.json"), `{"dependencies":{"expo":"1.0.0"}}`)
	v := filepath.Join(root, ".application-platform", "variants", "kvb-live")
	mustWrite(t, filepath.Join(v, "variant.json"), `{}`)
	mustWrite(t, filepath.Join(v, "app-icon.png"), "png")
	for _, locale := range []string{"de-DE", "es-ES"} {
		writeWhitelabelStoreLocale(t, v, locale)
	}
	mustWrite(t, filepath.Join(v, "ios", "fastlane", "screenshots", "de-DE", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "phoneScreenshots", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "featureGraphic.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "sevenInchScreenshots", "a.png"), "x")

	issues := Check(Options{Root: root, NeedIOS: true, NeedAndroid: true})
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %#v", issues)
	}
}

func TestCheckWebOnlySkipsStoreMetadata(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "pubspec.yaml"), "name: webonly\n")
	mustWrite(t, filepath.Join(root, ".application-platform", "run-local.json"), `{
  "version": 1,
  "category": "apps",
  "techStack": "flutter",
  "mobile": {
    "hasIos": false,
    "hasAndroid": false,
    "hasWeb": true,
    "targets": ["chrome"]
  }
}`)
	mustMkdir(t, filepath.Join(root, "ios"))
	mustMkdir(t, filepath.Join(root, "android"))
	mustMkdir(t, filepath.Join(root, "ios", "fastlane", "metadata"))

	issues := Check(Options{Root: root})
	if len(issues) != 0 {
		t.Fatalf("expected no issues for web-only app, got %#v", issues)
	}
}

func TestResolvePlatformNeedsFromEnv(t *testing.T) {
	root := t.TempDir()
	t.Setenv("IS_IOS_APP", "true")
	t.Setenv("IS_ANDROID_APP", "false")

	needs := ResolvePlatformNeeds(root, Options{})
	if !needs.IOS || needs.Android || needs.WebOnly {
		t.Fatalf("unexpected needs: %#v", needs)
	}
}

func TestHasTranslationLayoutIssues(t *testing.T) {
	if HasTranslationLayoutIssues([]Issue{{Path: "variant.json", Message: "Datei fehlt"}}) {
		t.Fatal("expected false for non-translation issues")
	}
	if !HasTranslationLayoutIssues([]Issue{
		{Path: ".application-platform/variants/demo-live/ios/fastlane/metadata", Message: "keine Locale-Ordner"},
	}) {
		t.Fatal("expected true when fastlane metadata is missing")
	}
	help := WhitelabelTranslationLayoutHelp()
	for _, needle := range []string{"ios/fastlane/metadata/", "android/fastlane/metadata/", "support_url.txt", "de-DE", "app-icon.png"} {
		if !strings.Contains(help, needle) {
			t.Fatalf("layout help missing %q:\n%s", needle, help)
		}
	}
}

func TestCheckMissingTranslationsIncludesLayoutHint(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "pubspec.yaml"), "name: demo\n")
	v := filepath.Join(root, ".application-platform", "variants", "demo")
	mustWrite(t, filepath.Join(v, "variant.json"), `{}`)
	mustWrite(t, filepath.Join(v, "app-icon.png"), "png")
	mustWrite(t, filepath.Join(v, "ios", "fastlane", "screenshots", "de-DE", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "phoneScreenshots", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "featureGraphic.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "sevenInchScreenshots", "a.png"), "x")

	issues := Check(Options{Root: root, NeedIOS: true, NeedAndroid: true})
	if !HasTranslationLayoutIssues(issues) {
		t.Fatalf("expected fastlane metadata layout issues, got %#v", issues)
	}
}

func TestCheckAcceptsVariantGoldenScreenshots(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "pubspec.yaml"), "name: demo\n")
	v := filepath.Join(root, ".application-platform", "variants", "berlin")
	mustWrite(t, filepath.Join(v, "variant.json"), `{}`)
	mustWrite(t, filepath.Join(v, "app-icon.png"), "png")
	writeWhitelabelStoreLocale(t, v, "de-DE")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "featureGraphic.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "de-DE", "images", "sevenInchScreenshots", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "ios", "fastlane", "screenshots", "de-DE", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "screenshots", "de-DE", "a.png"), "x")

	issues := Check(Options{Root: root, NeedIOS: true, NeedAndroid: true})
	if len(issues) != 0 {
		t.Fatalf("unexpected issues: %#v", issues)
	}
}

func TestCheckRejectsHTTPURL(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "pubspec.yaml"), "name: x\n")
	v := filepath.Join(root, ".application-platform", "variants", "a")
	mustWrite(t, filepath.Join(v, "variant.json"), `{}`)
	mustWrite(t, filepath.Join(v, "app-icon.png"), "png")
	writeWhitelabelStoreLocale(t, v, "en-US")
	mustWrite(t, filepath.Join(v, "ios", "fastlane", "metadata", "en-US", "support_url.txt"), "http://insecure.example")
	mustWrite(t, filepath.Join(root, "test", "goldens", "fastlane", "screenshots", "en_US", "a.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "en-US", "images", "featureGraphic.png"), "x")
	mustWrite(t, filepath.Join(v, "android", "fastlane", "metadata", "en-US", "images", "sevenInchScreenshots", "a.png"), "x")

	issues := Check(Options{Root: root, NeedIOS: true, NeedAndroid: true})
	found := false
	for _, issue := range issues {
		if filepath.Base(issue.Path) == "support_url.txt" && issue.Message == "muss mit https:// beginnen" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected https issue, got %#v", issues)
	}
}

func TestCheckStaticIOSSkipsScreenshotsWhenTriggerExists(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, ".native-ios"), "")
	mustWrite(t, filepath.Join(root, ScreenshotTriggerFile), "")
	meta := filepath.Join(root, "ios", "fastlane", "metadata")
	mustWrite(t, filepath.Join(meta, "primary_category.txt"), "UTILITIES")
	mustWrite(t, filepath.Join(meta, "secondary_category.txt"), "ENTERTAINMENT")
	mustWrite(t, filepath.Join(meta, "copyright.txt"), "2026")
	loc := filepath.Join(meta, "de-DE")
	mustWrite(t, filepath.Join(loc, "name.txt"), "AI Radio")
	mustWrite(t, filepath.Join(loc, "subtitle.txt"), "Radio")
	mustWrite(t, filepath.Join(loc, "description.txt"), "Beschreibung")
	mustWrite(t, filepath.Join(loc, "keywords.txt"), "radio")
	mustWrite(t, filepath.Join(loc, "promotional_text.txt"), "Promo")
	mustWrite(t, filepath.Join(loc, "support_url.txt"), "https://example.com/support")
	mustWrite(t, filepath.Join(loc, "marketing_url.txt"), "https://example.com/")
	mustWrite(t, filepath.Join(loc, "privacy_url.txt"), "https://example.com/privacy")

	issues := Check(Options{Root: root, NeedIOS: true})
	for _, issue := range issues {
		if strings.Contains(issue.Message, "Screenshots") {
			t.Fatalf("did not expect screenshot issue with trigger file, got %#v", issues)
		}
	}
	if len(issues) != 0 {
		t.Fatalf("expected metadata-only pass, got %#v", issues)
	}
}

func TestCheckStaticIOSRequiresScreenshotsWithoutTrigger(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, ".native-ios"), "")
	meta := filepath.Join(root, "ios", "fastlane", "metadata")
	mustWrite(t, filepath.Join(meta, "primary_category.txt"), "UTILITIES")
	mustWrite(t, filepath.Join(meta, "secondary_category.txt"), "ENTERTAINMENT")
	mustWrite(t, filepath.Join(meta, "copyright.txt"), "2026")
	loc := filepath.Join(meta, "de-DE")
	mustWrite(t, filepath.Join(loc, "name.txt"), "AI Radio")
	mustWrite(t, filepath.Join(loc, "subtitle.txt"), "Radio")
	mustWrite(t, filepath.Join(loc, "description.txt"), "Beschreibung")
	mustWrite(t, filepath.Join(loc, "keywords.txt"), "radio")
	mustWrite(t, filepath.Join(loc, "promotional_text.txt"), "Promo")
	mustWrite(t, filepath.Join(loc, "support_url.txt"), "https://example.com/support")
	mustWrite(t, filepath.Join(loc, "marketing_url.txt"), "https://example.com/")
	mustWrite(t, filepath.Join(loc, "privacy_url.txt"), "https://example.com/privacy")

	issues := Check(Options{Root: root, NeedIOS: true})
	found := false
	for _, issue := range issues {
		if strings.Contains(issue.Message, "Screenshots") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected screenshot issue without trigger, got %#v", issues)
	}
}

func mustMkdir(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	mustMkdir(t, filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
