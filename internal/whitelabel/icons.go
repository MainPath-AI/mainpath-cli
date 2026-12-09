package whitelabel

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/image/draw"
)

var androidDensities = map[string]int{
	"mipmap-mdpi":    48,
	"mipmap-hdpi":    72,
	"mipmap-xhdpi":   96,
	"mipmap-xxhdpi":  144,
	"mipmap-xxxhdpi": 192,
}

type SeedIconsOptions struct {
	Workdir    string
	VariantDir string
	IconPath   string
}

func SeedIcons(opts SeedIconsOptions) (string, error) {
	androidNote, err := SeedAndroidIcons(opts)
	if err != nil {
		return "", err
	}
	iosNote, err := SeedIOSIcons(opts)
	if err != nil {
		return "", err
	}
	switch {
	case androidNote != "" && iosNote != "":
		return androidNote + "; " + iosNote, nil
	case iosNote != "":
		return iosNote, nil
	default:
		return androidNote, nil
	}
}

func SeedIOSIcons(opts SeedIconsOptions) (string, error) {
	src, err := resolveIcon(opts)
	if err != nil {
		return "", err
	}
	if src == "" {
		return "", nil
	}
	metaIcon := filepath.Join(opts.Workdir, "ios", "fastlane", "metadata", "app_icon.png")
	if err := copyRawFile(src, metaIcon); err != nil {
		return "", err
	}
	written := 0
	err = filepath.WalkDir(opts.Workdir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() || d.Name() != "AppIcon.appiconset" {
			return nil
		}
		dest := filepath.Join(path, "icon.png")
		if _, err := os.Stat(filepath.Join(path, "AppIcon.png")); err == nil {
			if _, err := os.Stat(filepath.Join(path, "icon.png")); err != nil {
				dest = filepath.Join(path, "AppIcon.png")
			}
		}
		if err := copyRawFile(src, dest); err != nil {
			return err
		}
		written++
		return nil
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (iconsets=%d)", metaIcon, written), nil
}

func copyRawFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0o644)
}

func SeedAndroidIcons(opts SeedIconsOptions) (string, error) {
	src, err := resolveIcon(opts)
	if err != nil {
		return "", err
	}
	if src == "" {
		return "", nil
	}
	img, err := decodePNG(src)
	if err != nil {
		return "", err
	}
	img = squarePad(img)
	metaIcon := filepath.Join(opts.Workdir, "android", "fastlane", "metadata", "app_icon.png")
	if err := os.MkdirAll(filepath.Dir(metaIcon), 0o755); err != nil {
		return "", err
	}
	if err := writeResizedPNG(img, metaIcon, 1024); err != nil {
		return "", err
	}
	store := scaleImage(img, 512)
	metaRoot := filepath.Join(opts.Workdir, "android", "fastlane", "metadata")
	written := 0
	if entries, err := os.ReadDir(metaRoot); err == nil {
		for _, entry := range entries {
			imagesDir := filepath.Join(metaRoot, entry.Name(), "images")
			if info, err := os.Stat(imagesDir); err == nil && info.IsDir() {
				if err := writePNG(filepath.Join(imagesDir, "icon.png"), store); err != nil {
					return "", err
				}
				written++
			}
		}
	}
	for _, locale := range []string{"en-US", "de-DE"} {
		out := filepath.Join(metaRoot, locale, "images", "icon.png")
		if _, err := os.Stat(out); err == nil {
			continue
		}
		if err := writePNG(out, store); err != nil {
			return "", err
		}
		written++
	}
	resRoot := filepath.Join(opts.Workdir, "android", "app", "src", "main", "res")
	if err := writeAllAndroidMipmaps(resRoot, img); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (play icons=%d)", metaIcon, written), nil
}

// WriteExistingAndroidMipmaps resizes the variant icon into launcher PNGs that
// already exist, so screenshot generate can overlay Berlin (etc.) and restore.
func WriteExistingAndroidMipmaps(workdir, iconPNG string) (int, error) {
	img, err := decodePNG(iconPNG)
	if err != nil {
		return 0, err
	}
	img = squarePad(img)
	dests := AndroidLauncherPNGPaths(workdir)
	for _, dest := range dests {
		size := mipmapSizeForPath(dest)
		if size <= 0 {
			continue
		}
		if err := writePNG(dest, scaleImage(img, size)); err != nil {
			return 0, err
		}
	}
	return len(dests), nil
}

func AndroidLauncherPNGPaths(workdir string) []string {
	var dests []string
	_ = filepath.WalkDir(workdir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "build", ".gradle", "DerivedData":
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		if name != "ic_launcher.png" && name != "ic_launcher_round.png" {
			return nil
		}
		if !strings.Contains(filepath.ToSlash(path), "/mipmap-") {
			return nil
		}
		dests = append(dests, path)
		return nil
	})
	return dests
}

func mipmapSizeForPath(path string) int {
	folder := filepath.Base(filepath.Dir(path))
	if size, ok := androidDensities[folder]; ok {
		return size
	}
	return 192
}

func writeAllAndroidMipmaps(resRoot string, img image.Image) error {
	for folder, size := range androidDensities {
		resized := scaleImage(img, size)
		outDir := filepath.Join(resRoot, folder)
		if err := os.MkdirAll(outDir, 0o755); err != nil {
			return err
		}
		for _, name := range []string{"ic_launcher.png", "ic_launcher_round.png"} {
			if err := writePNG(filepath.Join(outDir, name), resized); err != nil {
				return err
			}
		}
	}
	return nil
}

func resolveIcon(opts SeedIconsOptions) (string, error) {
	candidates := []string{}
	if opts.IconPath != "" {
		candidates = append(candidates, opts.IconPath)
	}
	if opts.VariantDir != "" {
		candidates = append(candidates, filepath.Join(opts.VariantDir, "app-icon.png"))
	}
	candidates = append(candidates, filepath.Join(opts.Workdir, "android", "fastlane", "metadata", "app_icon.png"))
	for _, path := range candidates {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path, nil
		}
	}
	return "", nil
}

func decodePNG(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	img, err := png.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return img, nil
}

func squarePad(img image.Image) image.Image {
	bounds := img.Bounds()
	side := bounds.Dx()
	if bounds.Dy() > side {
		side = bounds.Dy()
	}
	out := image.NewRGBA(image.Rect(0, 0, side, side))
	offsetX := (side - bounds.Dx()) / 2
	offsetY := (side - bounds.Dy()) / 2
	draw.Draw(out, image.Rect(offsetX, offsetY, offsetX+bounds.Dx(), offsetY+bounds.Dy()), img, bounds.Min, draw.Src)
	return out
}

func scaleImage(img image.Image, size int) image.Image {
	out := image.NewRGBA(image.Rect(0, 0, size, size))
	draw.CatmullRom.Scale(out, out.Bounds(), img, img.Bounds(), draw.Over, nil)
	return out
}

func writeResizedPNG(img image.Image, path string, size int) error {
	return writePNG(path, scaleImage(img, size))
}

func writePNG(path string, img image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return png.Encode(file, img)
}
