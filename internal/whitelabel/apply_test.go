package whitelabel

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyAppIconForHugoAndIOSIconset(t *testing.T) {
	root := t.TempDir()
	variantDir := filepath.Join(root, "variant")
	workdir := filepath.Join(root, "work")
	mustWrite(t, filepath.Join(variantDir, "app-icon.png"), "png-bytes")
	iconset := filepath.Join(workdir, "ios", "App", "Assets.xcassets", "AppIcon.appiconset")
	if err := os.MkdirAll(iconset, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := CopyAppIcon(CopyAppIconOptions{Workdir: workdir, VariantDir: variantDir, TechStack: "hugo"}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(workdir, "assets", "img", "app-icon.png")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(iconset, "icon.png")); err != nil {
		t.Fatal(err)
	}
}

func TestInferNativeConfigKind(t *testing.T) {
	if got := InferNativeConfigKind("/tmp/CityConfig.json"); got != "city" {
		t.Fatalf("got %q", got)
	}
	if got := InferNativeConfigKind("/tmp/OpnvConfig.json"); got != "provider" {
		t.Fatalf("got %q", got)
	}
	if got := InferNativeConfigKind("/tmp/app.json"); got != "generic" {
		t.Fatalf("got %q", got)
	}
}
