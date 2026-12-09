package appmetadata

import (
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

// VariantFastlaneDir is the Fastlane root inside a whitelabel variant.
// Combined apps use <variant>/<ios|android>/fastlane; single-platform apps
// may flatten to <variant>/fastlane.
func VariantFastlaneDir(variantDir, platform string) string {
	platform = strings.TrimSpace(strings.ToLower(platform))
	prefixed := filepath.Join(variantDir, platform, "fastlane")
	if dirExists(prefixed) {
		return prefixed
	}
	flat := filepath.Join(variantDir, "fastlane")
	if dirExists(flat) {
		return flat
	}
	return prefixed
}

func VariantMetadataDir(variantDir, platform string) string {
	return filepath.Join(VariantFastlaneDir(variantDir, platform), "metadata")
}

func VariantIOSScreenshotsDir(variantDir string) string {
	return filepath.Join(VariantFastlaneDir(variantDir, "ios"), "screenshots")
}

func VariantAndroidPhoneScreenshotsDir(variantDir, locale string) string {
	return filepath.Join(VariantMetadataDir(variantDir, "android"), hyphenLocale(locale), "images", "phoneScreenshots")
}

// GoldensScreenshotsDir is where `mp app screenshot generate` writes raw shots.
// Whitelabel: .application-platform/variants/<id>/<platform>/fastlane/screenshots
// Static:     test/goldens/fastlane/screenshots
func GoldensScreenshotsDir(root, variant, platform string) string {
	platform = strings.TrimSpace(strings.ToLower(platform))
	if strings.TrimSpace(variant) == "" {
		return filepath.Join(root, "test", "goldens", "fastlane", "screenshots")
	}
	vdir := config.ProjectFile(root, "variants", variant)
	return filepath.Join(VariantFastlaneDir(vdir, platform), "screenshots")
}

// GoldensFigmaDir is the Figma-framed export directory (same as store figma frames).
// iOS:     .../fastlane/screenshots-figma/<locale>/
// Android: .../fastlane/metadata/<locale>/images-figma/
func GoldensFigmaDir(root, variant, platform, locale string) string {
	loc := hyphenLocale(locale)
	platform = strings.TrimSpace(strings.ToLower(platform))
	if strings.TrimSpace(variant) == "" {
		if platform == "android" {
			return filepath.Join(root, "android", "fastlane", "metadata", loc, "images-figma")
		}
		return filepath.Join(root, "ios", "fastlane", "screenshots-figma", loc)
	}
	vdir := config.ProjectFile(root, "variants", variant)
	fastlane := VariantFastlaneDir(vdir, platform)
	if platform == "android" {
		return filepath.Join(fastlane, "metadata", loc, "images-figma")
	}
	return filepath.Join(fastlane, "screenshots-figma", loc)
}

func hyphenLocale(locale string) string {
	return strings.ReplaceAll(locale, "_", "-")
}
