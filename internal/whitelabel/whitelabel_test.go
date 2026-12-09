package whitelabel

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestNormalizeTranslationsSkipsStringLocales(t *testing.T) {
	raw := map[string]any{
		"de_DE": map[string]any{"app_name": "BKK Live Fahrplan"},
		"en_US": "{app_name: Broken}",
	}
	got := NormalizeTranslations(raw)
	if got["de_DE"]["app_name"] != "BKK Live Fahrplan" {
		t.Fatalf("de_DE: %#v", got["de_DE"])
	}
	if _, ok := got["en_US"]; ok {
		t.Fatalf("string locale should be skipped, got %#v", got["en_US"])
	}
}

func TestMaterializePrefersVariantFastlaneMetadata(t *testing.T) {
	root := t.TempDir()
	variantDir := filepath.Join(root, "variant")
	workdir := filepath.Join(root, "work")
	mustWrite(t, filepath.Join(variantDir, "ios", "fastlane", "metadata", "de-DE", "name.txt"), "Fastlane Name\n")
	mustWrite(t, filepath.Join(variantDir, "translations", "de_DE", "name.txt"), "Overlay Name\n")
	result, err := MaterializeStoreMetadata(MaterializeOptions{
		Workdir:    workdir,
		VariantDir: variantDir,
		Translations: map[string]map[string]string{
			"de_DE": {"app_name": "JSON Name"},
		},
		Platforms: []string{"ios"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IOSFiles == 0 {
		t.Fatal("expected ios files")
	}
	got := readFile(t, filepath.Join(workdir, "ios", "fastlane", "metadata", "de-DE", "name.txt"))
	if got != "Fastlane Name\n" {
		t.Fatalf("got %q", got)
	}
}

func TestMaterializePrefersFlatFastlaneMetadata(t *testing.T) {
	root := t.TempDir()
	variantDir := filepath.Join(root, "variant")
	workdir := filepath.Join(root, "work")
	mustWrite(t, filepath.Join(variantDir, "fastlane", "metadata", "de-DE", "name.txt"), "Flat Name\n")
	result, err := MaterializeStoreMetadata(MaterializeOptions{
		Workdir:    workdir,
		VariantDir: variantDir,
		Platforms:  []string{"ios"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IOSFiles == 0 {
		t.Fatal("expected ios files")
	}
	got := readFile(t, filepath.Join(workdir, "ios", "fastlane", "metadata", "de-DE", "name.txt"))
	if got != "Flat Name\n" {
		t.Fatalf("got %q", got)
	}
}

func TestMaterializeFallsBackToTranslationsOverlay(t *testing.T) {
	root := t.TempDir()
	variantDir := filepath.Join(root, "variant")
	workdir := filepath.Join(root, "work")
	mustWrite(t, filepath.Join(variantDir, "translations", "de_DE", "name.txt"), "Overlay Name\n")
	result, err := MaterializeStoreMetadata(MaterializeOptions{
		Workdir:    workdir,
		VariantDir: variantDir,
		Translations: map[string]map[string]string{
			"de_DE": {"app_name": "JSON Name"},
		},
		Platforms: []string{"ios"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.IOSFiles == 0 {
		t.Fatal("expected ios files")
	}
	got := readFile(t, filepath.Join(workdir, "ios", "fastlane", "metadata", "de-DE", "name.txt"))
	if got != "Overlay Name\n" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildProviderConfigDoesNotInventMapCenter(t *testing.T) {
	variant := Variant{
		SystemProperties: map[string]any{"id": "acme-live", "name": "Acme Live"},
		Properties: map[string]any{
			"icon_color":        "#123456",
			"homepage_prod_url": "acme.example",
		},
	}
	cfg := BuildProviderConfig(variant)
	if _, ok := cfg["mapCenterLat"]; ok {
		t.Fatalf("map center must come from variant.json, got %#v", cfg["mapCenterLat"])
	}
	if cfg["primaryColorHex"] != "#123456" {
		t.Fatalf("color: %#v", cfg["primaryColorHex"])
	}
	raw, _ := json.Marshal(cfg)
	if string(raw) == "" {
		t.Fatal("empty")
	}
}

func TestWriteNativeConfigProvider(t *testing.T) {
	dir := t.TempDir()
	variantPath := filepath.Join(dir, "variant.json")
	mustWrite(t, variantPath, `{"system_properties":{"id":"acme-live","name":"Acme Live"},"properties":{"map_center_lat":52.52,"map_center_lng":13.405,"ios_bundle_id":"de.example.acme"}}`)
	out := filepath.Join(dir, "OpnvConfig.json")
	if err := WriteNativeConfig("provider", variantPath, out); err != nil {
		t.Fatal(err)
	}
	raw := readFile(t, out)
	var cfg map[string]any
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg["mapCenterLat"] != 52.52 {
		t.Fatalf("lat %#v", cfg["mapCenterLat"])
	}
	if cfg["providerId"] != "acme" {
		t.Fatalf("provider %#v", cfg["providerId"])
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}
