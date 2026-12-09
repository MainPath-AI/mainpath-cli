package whitelabel

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestWriteExistingAndroidMipmaps(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "app-icon.png")
	mustWriteColorPNG(t, src, 16, color.RGBA{R: 0xF9, G: 0xA2, B: 0x1B, A: 0xFF})
	dest := filepath.Join(root, "android", "app", "src", "main", "res", "mipmap-mdpi", "ic_launcher.png")
	mustWriteColorPNG(t, dest, 8, color.RGBA{R: 0xE2, G: 0x00, B: 0x1A, A: 0xFF})
	n, err := WriteExistingAndroidMipmaps(root, src)
	if err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("wrote %d files, want 1", n)
	}
	f, err := os.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	if img.Bounds().Dx() != 48 || img.Bounds().Dy() != 48 {
		t.Fatalf("size %v, want 48x48 mdpi", img.Bounds())
	}
}

func mustWriteColorPNG(t *testing.T, path string, size int, col color.RGBA) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			img.SetRGBA(x, y, col)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		t.Fatal(err)
	}
}
