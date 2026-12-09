package screenshot

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/appmetadata"
	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

const (
	androidStoreDeviceName    = "google_pixel_5"
	androidTablet7DeviceName  = "Nexus_7"
	androidTablet10DeviceName = "google_pixel_slate"
)

func androidListingImagesDir(root string, variant, locale, folder string) string {
	loc := localeHyphen(locale)
	if variant != "" {
		vdir := config.ProjectFile(root, "variants", variant)
		fastlane := appmetadata.VariantFastlaneDir(vdir, "android")
		return filepath.Join(fastlane, "metadata", loc, "images", folder)
	}
	return filepath.Join(root, "android", "fastlane", "metadata", loc, "images", folder)
}

func androidListingFolders(slot DeviceSlot) []string {
	switch slot {
	case SlotAndroidPhone:
		return []string{"phoneScreenshots"}
	case SlotAndroidTablet7:
		return []string{"sevenInchScreenshots"}
	case SlotAndroidTablet10:
		return []string{"tenInchScreenshots"}
	default:
		return nil
	}
}

const (
	figmaConfigRel         = "test/goldens/screenshot-figma.json"
	figmaConfigProjectName = "screenshot-figma.json"
)

func looksLikeLocale(name string) bool {
	name = strings.TrimSpace(name)
	if len(name) != 5 {
		return false
	}
	sep := name[2]
	if sep != '-' && sep != '_' {
		return false
	}
	a, b := name[0], name[1]
	c, d := name[3], name[4]
	return a >= 'a' && a <= 'z' && b >= 'a' && b <= 'z' && c >= 'A' && c <= 'Z' && d >= 'A' && d <= 'Z'
}

func localeDirs(opts Options) []string {
	seen := map[string]bool{}
	var out []string
	candidates := []string{
		GoldensScreenshotsDir(opts),
		filepath.Join(opts.Root, "test", "goldens"),
	}
	if opts.Variant != "" {
		vdir := config.ProjectFile(opts.Root, "variants", opts.Variant)
		fastlane := appmetadata.VariantFastlaneDir(vdir, string(opts.Platform))
		if opts.Platform == PlatformIOS {
			candidates = append(candidates,
				filepath.Join(fastlane, "screenshots"),
				filepath.Join(fastlane, "metadata"),
			)
		} else {
			candidates = append(candidates,
				filepath.Join(fastlane, "metadata"),
				filepath.Join(fastlane, "screenshots"),
			)
		}
	}
	if opts.Platform == PlatformIOS {
		candidates = append(candidates,
			filepath.Join(opts.Root, "ios", "fastlane", "screenshots"),
			filepath.Join(opts.Root, "ios", "fastlane", "metadata"),
		)
	} else {
		candidates = append(candidates,
			filepath.Join(opts.Root, "android", "fastlane", "metadata"),
			filepath.Join(opts.Root, "android", "fastlane", "screenshots"),
		)
	}
	for _, dir := range candidates {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			if !looksLikeLocale(e.Name()) {
				continue
			}
			loc := localeHyphen(e.Name())
			if loc == "" || seen[loc] {
				continue
			}
			seen[loc] = true
			out = append(out, loc)
		}
	}
	if len(out) == 0 {
		return []string{"de-DE", "en-US"}
	}
	return out
}

func GoldensScreenshotsDir(opts Options) string {
	return appmetadata.GoldensScreenshotsDir(opts.Root, opts.Variant, string(opts.Platform))
}

func goldensFigmaDir(opts Options, locale string) string {
	return appmetadata.GoldensFigmaDir(opts.Root, opts.Variant, string(opts.Platform), locale)
}

func framedFrameitDir(root string, plat Platform, variant, locale string) string {
	if variant != "" {
		vdir := config.ProjectFile(root, "variants", variant)
		fastlane := appmetadata.VariantFastlaneDir(vdir, string(plat))
		if plat == PlatformIOS {
			return filepath.Join(fastlane, "screenshots", localeHyphen(locale))
		}
		return filepath.Join(fastlane, "metadata", localeHyphen(locale), "images", "phoneScreenshots")
	}
	if plat == PlatformIOS {
		return filepath.Join(root, "ios", "fastlane", "screenshots", localeHyphen(locale))
	}
	return filepath.Join(root, "android", "fastlane", "metadata", localeHyphen(locale), "images", "phoneScreenshots")
}

func framedFigmaDir(root string, plat Platform, variant, locale string) string {
	return appmetadata.GoldensFigmaDir(root, variant, string(plat), locale)
}

func dirsEqual(a, b string) bool {
	if a == "" || b == "" {
		return false
	}
	aa, errA := filepath.Abs(a)
	bb, errB := filepath.Abs(b)
	if errA != nil || errB != nil {
		return filepath.Clean(a) == filepath.Clean(b)
	}
	return filepath.Clean(aa) == filepath.Clean(bb)
}

func goldensRoot(root string) string {
	return filepath.Join(root, "test", "goldens")
}

func FigmaConfigPath(root string) string {
	preferred := filepath.Join(root, figmaConfigRel)
	if _, err := os.Stat(preferred); err == nil {
		return preferred
	}
	projectConfig := config.ProjectFile(root, figmaConfigProjectName)
	if _, err := os.Stat(projectConfig); err == nil {
		return projectConfig
	}
	return preferred
}

func localeHyphen(locale string) string {
	return strings.ReplaceAll(locale, "_", "-")
}

func localeUnderscore(locale string) string {
	return strings.ReplaceAll(locale, "-", "_")
}

func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}

func copyFile(src, dest string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return os.WriteFile(dest, data, 0o644)
}

func listImages(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(e.Name()))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".webp":
			out = append(out, filepath.Join(dir, e.Name()))
		}
	}
	return out, nil
}

func requireImages(dir string) error {
	imgs, err := listImages(dir)
	if err != nil {
		return err
	}
	if len(imgs) == 0 {
		return fmt.Errorf("keine Screenshots in %s — zuerst `mp app screenshot generate` ausführen", dir)
	}
	return nil
}
