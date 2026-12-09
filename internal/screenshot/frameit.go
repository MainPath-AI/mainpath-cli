package screenshot

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func FrameFrameit(opts Options) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	locales := localeDirs(opts)
	if err := copyTitleStringsIntoLocales(opts, locales); err != nil {
		return err
	}
	if err := ensureFrameitFonts(opts.Root); err != nil {
		return err
	}
	if err := ensureFrameitBackground(opts.Root); err != nil {
		return err
	}
	src := GoldensScreenshotsDir(opts)
	if err := requireAnyLocaleImages(src, locales); err != nil {
		return err
	}
	if err := NormalizeGoldensForFrameit(opts); err != nil {
		return err
	}
	fastlane, env, err := findFastlane()
	if err != nil {
		return err
	}
	// Run inside the screenshots folder so background.png / fonts in the
	// goldens root are not picked up as "screenshots".
	output.Info("Frameit in %s (%s)", src, opts.Platform)
	frameArgs := []string{"frameit"}
	if opts.Platform == PlatformAndroid {
		frameArgs = append(frameArgs, "android")
	} else {
		frameArgs = append(frameArgs, "ios")
	}
	if err := runLoggedEnv(src, env, fastlane, frameArgs...); err != nil {
		return fmt.Errorf("fastlane frameit: %w", err)
	}
	copied := 0
	wroteIntoSrc := false
	for _, loc := range locales {
		destDir := framedFrameitDir(opts.Root, opts.Platform, opts.Variant, loc)
		seen := map[string]bool{}
		var framed []string
		srcDirs := []string{
			filepath.Join(src, localeHyphen(loc)),
			filepath.Join(src, localeUnderscore(loc)),
		}
		for _, locDir := range srcDirs {
			imgs, err := listImages(locDir)
			if err != nil {
				return err
			}
			for _, img := range imgs {
				base := filepath.Base(img)
				if !strings.Contains(strings.ToLower(base), "framed") || seen[base] {
					continue
				}
				seen[base] = true
				framed = append(framed, img)
			}
		}
		if len(framed) == 0 {
			continue
		}
		inPlace := false
		for _, locDir := range srcDirs {
			if dirsEqual(destDir, locDir) {
				inPlace = true
				break
			}
		}
		if inPlace {
			wroteIntoSrc = true
			copied += len(framed)
			continue
		}
		if err := replaceScreenshotDir(destDir, framed); err != nil {
			return err
		}
		copied += len(framed)
	}
	if copied == 0 {
		return fmt.Errorf("frameit hat keine *_framed.png erzeugt unter %s", src)
	}
	if !wroteIntoSrc {
		if err := removeFramedGoldens(src); err != nil {
			output.Warn("Konnte gerahmte Goldens nicht aufräumen: %v", err)
		}
	}
	output.OK("Frameit: %d gerahmte Screenshots", copied)
	return nil
}

func requireAnyLocaleImages(src string, locales []string) error {
	for _, loc := range locales {
		for _, dir := range []string{
			filepath.Join(src, localeHyphen(loc)),
			filepath.Join(src, localeUnderscore(loc)),
		} {
			if err := requireImages(dir); err == nil {
				return nil
			}
		}
	}
	return fmt.Errorf("keine Raw-Screenshots in %s — zuerst `mp app screenshot generate` ausführen", src)
}

func ensureFrameitFonts(root string) error {
	fontDir := filepath.Join(goldensRoot(root), "fonts")
	if err := os.MkdirAll(fontDir, 0o755); err != nil {
		return err
	}
	pairs := []struct{ dest, src string }{
		{filepath.Join(fontDir, "Helvetica-Bold.ttf"), "/System/Library/Fonts/Supplemental/Arial Bold.ttf"},
		{filepath.Join(fontDir, "Helvetica.ttf"), "/System/Library/Fonts/Supplemental/Arial.ttf"},
	}
	for _, p := range pairs {
		if _, err := os.Stat(p.dest); err == nil {
			continue
		}
		if _, err := os.Stat(p.src); err != nil {
			output.Warn("Font %s fehlt — Frameit-Titel können scheitern", p.src)
			continue
		}
		if err := copyFile(p.src, p.dest); err != nil {
			return err
		}
	}
	return nil
}

func replaceScreenshotDir(destDir string, files []string) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	entries, err := os.ReadDir(destDir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".webp":
			_ = os.Remove(filepath.Join(destDir, e.Name()))
		}
	}
	for _, img := range files {
		if err := copyFile(img, filepath.Join(destDir, filepath.Base(img))); err != nil {
			return err
		}
	}
	return nil
}

func removeFramedGoldens(src string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	for _, e := range entries {
		if !e.IsDir() || !looksLikeLocale(e.Name()) {
			continue
		}
		imgs, err := listImages(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}
		for _, img := range imgs {
			if strings.Contains(strings.ToLower(filepath.Base(img)), "_framed") {
				if err := os.Remove(img); err != nil && !os.IsNotExist(err) {
					return err
				}
			}
		}
	}
	return nil
}

func ensureFrameitBackground(root string) error {
	dest := filepath.Join(goldensRoot(root), "background.png")
	if _, err := os.Stat(dest); err == nil {
		return nil
	}
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	bg := color.RGBA{R: 0xF2, G: 0xF2, B: 0xF7, A: 0xFF}
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.Set(x, y, bg)
		}
	}
	return savePNG(dest, img)
}
