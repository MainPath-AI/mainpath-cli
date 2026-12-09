package whitelabel

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"
)

var iosTranslationKeyByFile = map[string]string{
	"name.txt":             "app_name",
	"subtitle.txt":         "app_subtitle",
	"description.txt":      "app_description",
	"keywords.txt":         "app_keywords",
	"release_notes.txt":    "release_notes",
	"promotional_text.txt": "promotional_text",
	"support_url.txt":      "support_url",
	"marketing_url.txt":    "marketing_url",
	"privacy_url.txt":      "privacy_url",
}

var androidTranslationKeyByFile = map[string]string{
	"title.txt":             "app_name",
	"short_description.txt": "app_subtitle",
	"full_description.txt":  "app_description",
	"keywords.txt":          "app_keywords",
	"recent_changes.txt":    "release_notes",
	"promotional_text.txt":  "promotional_text",
	"support_url.txt":       "support_url",
	"marketing_url.txt":     "marketing_url",
	"privacy_url.txt":       "privacy_url",
}

var iosFieldLimits = map[string]int{
	"name.txt":             30,
	"subtitle.txt":         30,
	"keywords.txt":         100,
	"promotional_text.txt": 170,
	"description.txt":      4000,
	"release_notes.txt":    4000,
}

var androidFieldLimits = map[string]int{
	"title.txt":             50,
	"short_description.txt": 80,
	"full_description.txt":  4000,
	"recent_changes.txt":    500,
}

var iosLocaleDirOverrides = map[string]string{
	"it_IT": "it",
	"pl_PL": "pl",
}

type MaterializeOptions struct {
	Workdir      string
	VariantDir   string
	Translations map[string]map[string]string
	Platforms    []string
	TitleStyle   string
	DisplayName  string
	CityID       string
	CityName     string
}

type MaterializeResult struct {
	IOSFiles     int
	AndroidFiles int
}

func MaterializeStoreMetadata(opts MaterializeOptions) (MaterializeResult, error) {
	platforms := map[string]struct{}{}
	if len(opts.Platforms) == 0 {
		platforms["ios"] = struct{}{}
		platforms["android"] = struct{}{}
	}
	for _, platform := range opts.Platforms {
		platform = strings.TrimSpace(strings.ToLower(platform))
		if platform != "" {
			platforms[platform] = struct{}{}
		}
	}

	var result MaterializeResult
	if _, ok := platforms["ios"]; ok {
		n, err := materializePlatform(opts, "ios")
		if err != nil {
			return result, err
		}
		result.IOSFiles = n
	}
	if _, ok := platforms["android"]; ok {
		n, err := materializePlatform(opts, "android")
		if err != nil {
			return result, err
		}
		result.AndroidFiles = n
	}
	return result, nil
}

func materializePlatform(opts MaterializeOptions, platform string) (int, error) {
	src := variantMetadataDir(opts.VariantDir, platform)
	dest := filepath.Join(opts.Workdir, platform, "fastlane", "metadata")
	if hasLocaleMetadata(src, platform) {
		return copyMetadataTree(src, dest, platform)
	}
	return writeLegacyMetadata(opts, dest, platform)
}

func variantMetadataDir(variantDir, platform string) string {
	prefixed := filepath.Join(variantDir, platform, "fastlane", "metadata")
	if hasLocaleMetadata(prefixed, platform) {
		return prefixed
	}
	flat := filepath.Join(variantDir, "fastlane", "metadata")
	if hasLocaleMetadata(flat, platform) {
		return flat
	}
	return prefixed
}

func hasLocaleMetadata(metaDir, platform string) bool {
	entries, err := os.ReadDir(metaDir)
	if err != nil {
		return false
	}
	required := "name.txt"
	if platform == "android" {
		required = "title.txt"
	}
	for _, entry := range entries {
		if !entry.IsDir() || isNonLocaleDir(entry.Name()) {
			continue
		}
		if fileNonEmpty(filepath.Join(metaDir, entry.Name(), required)) {
			return true
		}
		if platform == "ios" && fileNonEmpty(filepath.Join(metaDir, entry.Name(), "title.txt")) {
			return true
		}
		if platform == "android" && fileNonEmpty(filepath.Join(metaDir, entry.Name(), "name.txt")) {
			return true
		}
	}
	return false
}

func isNonLocaleDir(name string) bool {
	switch name {
	case "review_information", "images", "changelogs":
		return true
	}
	return strings.Contains(name, ".")
}

func copyMetadataTree(src, dest, platform string) (int, error) {
	written := 0
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dest, 0o755)
		}
		parts := strings.Split(rel, string(filepath.Separator))
		if len(parts) > 0 && !isNonLocaleDir(parts[0]) {
			if platform == "ios" {
				parts[0] = iosLocaleDir(parts[0])
			} else {
				parts[0] = androidLocaleDir(parts[0])
			}
		}
		target := filepath.Join(append([]string{dest}, parts...)...)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}
		written++
		return nil
	})
	return written, err
}

func writeLegacyMetadata(opts MaterializeOptions, dest, platform string) (int, error) {
	translations := cloneTranslations(opts.Translations)
	translations = applyTitleFallbacks(translations, opts)

	overlayRoot := filepath.Join(opts.VariantDir, "translations")
	locales := map[string]struct{}{}
	for locale := range translations {
		locales[locale] = struct{}{}
	}
	if entries, err := os.ReadDir(overlayRoot); err == nil {
		for _, entry := range entries {
			if entry.IsDir() {
				locales[entry.Name()] = struct{}{}
			}
		}
	}

	written := 0
	for _, locale := range sortedKeys(locales) {
		localeTranslations := translations[locale]
		overlayDir := filepath.Join(overlayRoot, locale)
		if platform == "ios" {
			n, err := writePlatformLocale(
				filepath.Join(dest, iosLocaleDir(locale)),
				overlayDir,
				localeTranslations,
				iosTranslationKeyByFile,
				iosFieldLimits,
			)
			if err != nil {
				return written, err
			}
			written += n
			continue
		}
		androidDir := filepath.Join(dest, androidLocaleDir(locale))
		n, err := writePlatformLocale(androidDir, overlayDir, localeTranslations, androidTranslationKeyByFile, androidFieldLimits)
		if err != nil {
			return written, err
		}
		written += n
		notes := overlayText(filepath.Join(overlayDir, "recent_changes.txt"))
		if notes == "" && localeTranslations != nil {
			notes = localeTranslations["release_notes"]
		}
		if notes != "" {
			if err := writeTxt(filepath.Join(androidDir, "changelogs", "default.txt"), notes, androidFieldLimits["recent_changes.txt"]); err != nil {
				return written, err
			}
			written++
		}
	}
	return written, nil
}

func fileNonEmpty(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(data)) != ""
}

func writePlatformLocale(
	outDir, overlayDir string,
	localeTranslations map[string]string,
	keyByFile map[string]string,
	limits map[string]int,
) (int, error) {
	written := 0
	for fileName, key := range keyByFile {
		value := overlayText(filepath.Join(overlayDir, fileName))
		if value == "" && localeTranslations != nil {
			value = localeTranslations[key]
		}
		if value == "" {
			continue
		}
		if err := writeTxt(filepath.Join(outDir, fileName), value, limits[fileName]); err != nil {
			return written, err
		}
		written++
	}
	return written, nil
}

func overlayText(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func writeTxt(path, value string, limit int) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(clamp(value, limit)+"\n"), 0o644)
}

func clamp(value string, limit int) string {
	text := strings.TrimSpace(value)
	if limit <= 0 || utf8.RuneCountInString(text) <= limit {
		return text
	}
	runes := []rune(text)
	cut := strings.TrimRight(string(runes[:limit]), " \t")
	if idx := strings.LastIndex(cut, " "); idx > 0 {
		cut = strings.TrimRight(cut[:idx], " \t")
	}
	if cut == "" {
		return string(runes[:limit])
	}
	return cut
}

func iosLocaleDir(locale string) string {
	if override, ok := iosLocaleDirOverrides[locale]; ok {
		return override
	}
	return strings.ReplaceAll(locale, "_", "-")
}

func androidLocaleDir(locale string) string {
	return strings.ReplaceAll(locale, "_", "-")
}

func applyTitleFallbacks(translations map[string]map[string]string, opts MaterializeOptions) map[string]map[string]string {
	out := cloneTranslations(translations)
	if _, hasName := out["en_US"]["app_name"]; !hasName {
		if out["en_US"] == nil {
			out["en_US"] = map[string]string{}
		}
		out["en_US"]["app_name"] = defaultEnglishTitle(opts.DisplayName, opts.TitleStyle)
	}
	if _, hasName := out["de_DE"]["app_name"]; !hasName && opts.DisplayName != "" {
		if out["de_DE"] == nil {
			out["de_DE"] = map[string]string{}
		}
		out["de_DE"]["app_name"] = opts.DisplayName
	}
	return out
}

func defaultEnglishTitle(name, _ string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "App"
	}
	return name
}

func cloneTranslations(in map[string]map[string]string) map[string]map[string]string {
	out := map[string]map[string]string{}
	for locale, fields := range in {
		copied := map[string]string{}
		for key, value := range fields {
			copied[key] = value
		}
		out[locale] = copied
	}
	return out
}

func sortedKeys(in map[string]struct{}) []string {
	out := make([]string, 0, len(in))
	for key := range in {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}
