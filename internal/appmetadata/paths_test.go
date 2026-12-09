package appmetadata

import (
	"path/filepath"
	"testing"
)

func TestGoldensScreenshotsDir(t *testing.T) {
	root := "/tmp/app"
	got := GoldensScreenshotsDir(root, "berlin", "ios")
	want := filepath.Join(root, ".application-platform", "variants", "berlin", "ios", "fastlane", "screenshots")
	if got != want {
		t.Fatalf("%s", got)
	}
	got = GoldensScreenshotsDir(root, "berlin", "android")
	want = filepath.Join(root, ".application-platform", "variants", "berlin", "android", "fastlane", "screenshots")
	if got != want {
		t.Fatalf("%s", got)
	}
	got = GoldensScreenshotsDir(root, "", "android")
	want = filepath.Join(root, "test", "goldens", "fastlane", "screenshots")
	if got != want {
		t.Fatalf("%s", got)
	}
}

func TestGoldensFigmaDir(t *testing.T) {
	root := "/tmp/app"
	got := GoldensFigmaDir(root, "berlin", "ios", "de_DE")
	want := filepath.Join(root, ".application-platform", "variants", "berlin", "ios", "fastlane", "screenshots-figma", "de-DE")
	if got != want {
		t.Fatalf("%s", got)
	}
	got = GoldensFigmaDir(root, "berlin", "android", "en-US")
	want = filepath.Join(root, ".application-platform", "variants", "berlin", "android", "fastlane", "metadata", "en-US", "images-figma")
	if got != want {
		t.Fatalf("%s", got)
	}
}

func TestVariantFastlaneDirPrefersPlatformPrefix(t *testing.T) {
	root := t.TempDir()
	variant := filepath.Join(root, "berlin")
	mustMkdir(t, filepath.Join(variant, "ios", "fastlane"))
	got := VariantFastlaneDir(variant, "ios")
	if got != filepath.Join(variant, "ios", "fastlane") {
		t.Fatalf("%s", got)
	}
}

func TestVariantFastlaneDirFallsBackToFlat(t *testing.T) {
	root := t.TempDir()
	variant := filepath.Join(root, "berlin")
	mustMkdir(t, filepath.Join(variant, "fastlane"))
	got := VariantFastlaneDir(variant, "ios")
	if got != filepath.Join(variant, "fastlane") {
		t.Fatalf("%s", got)
	}
}
