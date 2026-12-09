package screenshot

import (
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
	xdraw "golang.org/x/image/draw"
)

// Frameit only matches a fixed set of resolutions. iPhone 17 Pro / Pro Max
// already match; iPad Pro 13" (M5) is 2064×2752 and must be scaled to the
// 12.9" frame (2048×2732). Android emulator shots are captured at Pixel 5.
func frameitSize(slot DeviceSlot) (int, int) {
	switch slot {
	case SlotIPhone69:
		return 1320, 2868
	case SlotIPhone63:
		return 1206, 2622
	case SlotIPad13:
		return 2048, 2732
	case SlotAndroidTablet7:
		return 1200, 1920
	case SlotAndroidTablet10:
		return 1600, 2560
	default:
		return 1080, 2340
	}
}

func NormalizeGoldensForFrameit(opts Options) error {
	src := GoldensScreenshotsDir(opts)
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
		dir := filepath.Join(src, e.Name())
		if err := normalizeLocaleDir(dir); err != nil {
			return err
		}
	}
	return nil
}

func normalizeLocaleDir(dir string) error {
	if err := removeStaleMockScreenshots(dir); err != nil {
		return err
	}
	imgs, err := listImages(dir)
	if err != nil {
		return err
	}
	for _, img := range imgs {
		base := filepath.Base(img)
		lower := strings.ToLower(base)
		if strings.Contains(lower, "_framed") || strings.Contains(lower, "_figma") {
			continue
		}
		slot, kind, ok := classifyScreenshot(base)
		if !ok {
			continue
		}
		dest := img
		if slot == SlotAndroidPhone && !strings.HasPrefix(lower, androidStoreDeviceName) {
			dest = filepath.Join(dir, androidStoreDeviceName+"-"+string(kind)+filepath.Ext(base))
			if _, err := os.Stat(dest); err == nil {
				_ = os.Remove(img)
				output.Info("entfernt Mock %s", base)
				continue
			}
		}
		if err := resizePNGToSlot(img, dest, slot); err != nil {
			return fmt.Errorf("%s: %w", img, err)
		}
		if dest != img {
			if err := os.Remove(img); err != nil && !os.IsNotExist(err) {
				return err
			}
			output.Info("umbenannt %s → %s", base, filepath.Base(dest))
		}
	}
	return nil
}

func resizePNGToSlot(srcPath, destPath string, slot DeviceSlot) error {
	tw, th := frameitSize(slot)
	f, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	src, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	b := src.Bounds()
	if b.Dx() == tw && b.Dy() == th && srcPath == destPath {
		return nil
	}
	if b.Dx() == tw && b.Dy() == th {
		return copyFile(srcPath, destPath)
	}
	dst := image.NewRGBA(image.Rect(0, 0, tw, th))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Src, nil)
	if err := savePNG(destPath, dst); err != nil {
		return err
	}
	output.Info("skaliert %s auf %dx%d", filepath.Base(destPath), tw, th)
	return nil
}

func removeStaleMockScreenshots(dir string) error {
	imgs, err := listImages(dir)
	if err != nil {
		return err
	}
	for _, img := range imgs {
		base := strings.ToLower(filepath.Base(img))
		if strings.Contains(base, "samsung_galaxy_s21_plus") {
			if err := os.Remove(img); err != nil && !os.IsNotExist(err) {
				return err
			}
			output.Info("entfernt Mock %s", filepath.Base(img))
		}
	}
	return nil
}

func clearRawScreenshots(dir string) error {
	imgs, err := listImages(dir)
	if err != nil {
		return err
	}
	for _, img := range imgs {
		base := strings.ToLower(filepath.Base(img))
		if strings.Contains(base, "_framed") || strings.Contains(base, "_figma") {
			continue
		}
		if err := os.Remove(img); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func clearRawScreenshotTree(root string) error {
	entries, err := os.ReadDir(root)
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
		if err := clearRawScreenshots(filepath.Join(root, e.Name())); err != nil {
			return err
		}
	}
	return nil
}

func pngSize(path string) (int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	cfg, err := png.DecodeConfig(f)
	if err != nil {
		return 0, 0, err
	}
	return cfg.Width, cfg.Height, nil
}
