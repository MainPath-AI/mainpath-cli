// Package appmetadata validates App Store / Play listing assets for static and
// whitelabel mobile apps. Used by `mp app metadata-check`.
package appmetadata

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

type Issue struct {
	Path    string
	Message string
}

type Options struct {
	// Root is the app repository root (CI_PROJECT_DIR / git root).
	Root string
	// VariantFilter limits whitelabel checks (comma-separated IDs). Empty = all.
	VariantFilter string
	// NeedIOS / NeedAndroid force platform checks when either is true.
	NeedIOS     bool
	NeedAndroid bool
}

func ResolveRoot(cwd string) (string, error) {
	for _, key := range []string{"CI_PROJECT_DIR", "PROJECT_ROOT"} {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return filepath.Clean(v), nil
		}
	}
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	return filepath.Clean(cwd), nil
}

func IsWhitelabel(root string) bool {
	entries, err := os.ReadDir(config.ProjectFile(root, "variants"))
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			return true
		}
	}
	return false
}

func IsAppRepo(root string) bool {
	if fileExists(root, "pubspec.yaml") {
		return true
	}
	if fileExists(root, ".native-ios") || fileExists(root, ".native-android") || fileExists(root, ".native-macos") || fileExists(root, ".native-windows") {
		return true
	}
	if dirExists(root, "ios") || dirExists(root, "android") {
		return true
	}
	if fileExists(root, "package.json") {
		data, err := os.ReadFile(filepath.Join(root, "package.json"))
		if err == nil && strings.Contains(string(data), `"expo"`) {
			return true
		}
	}
	return false
}

func Check(opts Options) []Issue {
	root := opts.Root
	if root == "" {
		return []Issue{{Path: ".", Message: "repository root is empty"}}
	}
	if !IsAppRepo(root) {
		return []Issue{{Path: root, Message: "kein App-Repository erkannt (pubspec.yaml / expo / ios / android)"}}
	}

	needs := ResolvePlatformNeeds(root, opts)
	if needs.WebOnly {
		return nil
	}

	if IsWhitelabel(root) {
		return checkWhitelabel(root, opts.VariantFilter, needs.IOS, needs.Android)
	}
	return checkStatic(root, needs.IOS, needs.Android)
}

func checkWhitelabel(root, filter string, needIOS, needAndroid bool) []Issue {
	variantsDir := config.ProjectFile(root, "variants")
	entries, err := os.ReadDir(variantsDir)
	if err != nil {
		return []Issue{{Path: rel(root, variantsDir), Message: "Verzeichnis fehlt"}}
	}

	allow := parseFilter(filter)
	if envFilter := strings.TrimSpace(os.Getenv("WHITELABEL_PRETEST_VARIANTS")); len(allow) == 0 && envFilter != "" {
		allow = parseFilter(envFilter)
	}

	var issues []Issue
	checked := 0
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		id := e.Name()
		if len(allow) > 0 && !allow[id] {
			continue
		}
		checked++
		variantDir := filepath.Join(variantsDir, id)
		issues = append(issues, checkVariant(root, variantDir, id, needIOS, needAndroid)...)
	}
	if checked == 0 {
		issues = append(issues, Issue{
			Path:    rel(root, variantsDir),
			Message: "keine Whitelabel-Varianten zum Prüfen (Filter leer oder keine Treffer)",
		})
	}
	return issues
}

func checkVariant(root, variantDir, id string, needIOS, needAndroid bool) []Issue {
	var issues []Issue
	if !fileExists(variantDir, "variant.json") {
		issues = append(issues, Issue{Path: rel(root, filepath.Join(variantDir, "variant.json")), Message: "Datei fehlt"})
	}
	icon := filepath.Join(variantDir, "app-icon.png")
	if !fileNonEmpty(icon) {
		issues = append(issues, Issue{Path: rel(root, icon), Message: "Datei fehlt oder leer"})
	}

	if needIOS {
		issues = append(issues, checkIOSLocaleTree(root, VariantMetadataDir(variantDir, "ios"), true)...)
	}
	if needAndroid {
		issues = append(issues, checkAndroidLocaleTree(root, VariantMetadataDir(variantDir, "android"), true)...)
	}

	deferShots := ScreenshotsDeferred(root)
	if needIOS && !deferShots {
		if !hasIOSScreenshots(root, variantDir) {
			issues = append(issues, Issue{
				Path:    rel(root, VariantIOSScreenshotsDir(variantDir)),
				Message: "keine iOS-Screenshots (ios/fastlane/screenshots)",
			})
		}
	}
	if needAndroid {
		issues = append(issues, checkAndroidScreenshots(root, variantDir, deferShots)...)
	}
	return issues
}

func checkIOSLocaleTree(root, meta string, skipRootFiles bool) []Issue {
	var issues []Issue
	if !dirExists(meta) {
		return []Issue{{Path: rel(root, meta), Message: "Verzeichnis fehlt"}}
	}
	if !skipRootFiles {
		for _, name := range []string{"primary_category.txt", "secondary_category.txt", "copyright.txt"} {
			path := filepath.Join(meta, name)
			if !fileNonEmpty(path) {
				issues = append(issues, Issue{Path: rel(root, path), Message: "fehlt oder leer"})
			}
		}
	}
	locales, err := os.ReadDir(meta)
	if err != nil {
		return append(issues, Issue{Path: rel(root, meta), Message: err.Error()})
	}
	localeCount := 0
	for _, e := range locales {
		if !e.IsDir() || e.Name() == "review_information" || strings.Contains(e.Name(), ".") || e.Name() == "images" {
			continue
		}
		localeCount++
		issues = append(issues, checkIOSLocaleDir(root, filepath.Join(meta, e.Name()))...)
	}
	if localeCount == 0 {
		issues = append(issues, Issue{Path: rel(root, meta), Message: "keine Locale-Ordner"})
	}
	return issues
}

func checkIOSLocaleDir(root, localeDir string) []Issue {
	var issues []Issue
	relDir := rel(root, localeDir)
	for _, req := range []struct {
		file   string
		maxLen int
		https  bool
	}{
		{file: "name.txt", maxLen: 50},
		{file: "subtitle.txt", maxLen: 30},
		{file: "description.txt", maxLen: 4000},
		{file: "keywords.txt", maxLen: 100},
		{file: "promotional_text.txt", maxLen: 170},
		{file: "support_url.txt", maxLen: 200, https: true},
		{file: "marketing_url.txt", maxLen: 200, https: true},
		{file: "privacy_url.txt", maxLen: 200, https: true},
	} {
		path := filepath.Join(localeDir, req.file)
		if !fileNonEmpty(path) {
			issues = append(issues, Issue{Path: filepath.Join(relDir, req.file), Message: "fehlt oder leer"})
			continue
		}
		text := readTrimmed(path)
		if req.https && !isHTTPSURL(text) {
			issues = append(issues, Issue{Path: filepath.Join(relDir, req.file), Message: "muss mit https:// beginnen"})
		}
		if req.maxLen > 0 && len(text) > req.maxLen {
			issues = append(issues, Issue{Path: filepath.Join(relDir, req.file), Message: fmt.Sprintf("zu lang: %d (max %d)", len(text), req.maxLen)})
		}
	}
	return issues
}

func checkAndroidLocaleTree(root, meta string, requireURLs bool) []Issue {
	var issues []Issue
	if !dirExists(meta) {
		return []Issue{{Path: rel(root, meta), Message: "Verzeichnis fehlt"}}
	}
	locales, err := os.ReadDir(meta)
	if err != nil {
		return []Issue{{Path: rel(root, meta), Message: err.Error()}}
	}
	localeCount := 0
	for _, e := range locales {
		if !e.IsDir() || e.Name() == "images" || e.Name() == "changelogs" {
			continue
		}
		localeCount++
		issues = append(issues, checkAndroidLocaleDir(root, filepath.Join(meta, e.Name()), requireURLs)...)
	}
	if localeCount == 0 {
		issues = append(issues, Issue{Path: rel(root, meta), Message: "keine Locale-Ordner"})
	}
	return issues
}

func checkAndroidLocaleDir(root, localeDir string, requireURLs bool) []Issue {
	var issues []Issue
	relDir := rel(root, localeDir)
	for _, name := range []string{"title.txt", "short_description.txt", "full_description.txt"} {
		if !fileNonEmpty(filepath.Join(localeDir, name)) {
			issues = append(issues, Issue{Path: filepath.Join(relDir, name), Message: "fehlt oder leer"})
		}
	}
	if !requireURLs {
		return issues
	}
	for _, name := range []string{"support_url.txt", "marketing_url.txt", "privacy_url.txt"} {
		path := filepath.Join(localeDir, name)
		if !fileNonEmpty(path) {
			issues = append(issues, Issue{Path: filepath.Join(relDir, name), Message: "fehlt oder leer"})
			continue
		}
		if !isHTTPSURL(readTrimmed(path)) {
			issues = append(issues, Issue{Path: filepath.Join(relDir, name), Message: "muss mit https:// beginnen"})
		}
	}
	return issues
}

func hasIOSScreenshots(root, variantDir string) bool {
	id := filepath.Base(variantDir)
	bases := []string{
		VariantIOSScreenshotsDir(variantDir),
		GoldensScreenshotsDir(root, id, "ios"),
		filepath.Join(root, "test", "goldens", "fastlane", "screenshots"),
	}
	for _, loc := range []string{"de_DE", "de-DE", "en_US", "en-US"} {
		for _, base := range bases {
			if hasImageUnder(filepath.Join(base, loc)) {
				return true
			}
		}
	}
	return hasRootGoldenToolkitScreenshots(root)
}

func checkAndroidScreenshots(root, variantDir string, deferShots bool) []Issue {
	var issues []Issue
	meta := VariantMetadataDir(variantDir, "android")
	id := filepath.Base(variantDir)
	phoneOK := false
	featureOK := false
	tabletOK := false
	iconOK := fileNonEmpty(filepath.Join(variantDir, "app-icon.png"))

	for _, loc := range []string{"de-DE", "de_DE", "en-US", "en_US"} {
		locDir := filepath.Join(meta, loc)
		if hasImageUnder(filepath.Join(locDir, "images", "phoneScreenshots")) {
			phoneOK = true
		}
		if fileExists(locDir, "images", "featureGraphic.png") || fileExists(locDir, "featureGraphic.png") {
			featureOK = true
		}
		if hasImageUnder(filepath.Join(locDir, "images", "sevenInchScreenshots")) ||
			hasImageUnder(filepath.Join(locDir, "images", "tenInchScreenshots")) {
			tabletOK = true
		}
		if fileNonEmpty(filepath.Join(locDir, "images", "icon.png")) {
			iconOK = true
		}
	}
	if fileExists(meta, "featureGraphic.png") || fileExists(meta, "images", "featureGraphic.png") {
		featureOK = true
	}
	if !phoneOK {
		for _, loc := range []string{"de_DE", "de-DE", "en_US", "en-US"} {
			if hasImageUnder(filepath.Join(GoldensScreenshotsDir(root, id, "android"), loc)) ||
				hasImageUnder(filepath.Join(root, "test", "goldens", "fastlane", "screenshots", loc)) {
				phoneOK = true
				break
			}
		}
	}
	if !phoneOK && hasRootGoldenToolkitScreenshots(root) {
		phoneOK = true
	}

	relMeta := rel(root, meta)
	if !deferShots && !phoneOK {
		issues = append(issues, Issue{Path: relMeta, Message: "keine Android phoneScreenshots (curated oder fastlane/screenshots)"})
	}
	if !featureOK {
		issues = append(issues, Issue{Path: relMeta, Message: "featureGraphic.png fehlt"})
	}
	if !deferShots && !tabletOK {
		issues = append(issues, Issue{Path: relMeta, Message: "keine Android tablet screenshots (sevenInch/tenInch)"})
	}
	if !iconOK {
		issues = append(issues, Issue{Path: rel(root, filepath.Join(variantDir, "app-icon.png")), Message: "Play listing icon fehlt"})
	}
	return issues
}

func checkStatic(root string, needIOS, needAndroid bool) []Issue {
	var issues []Issue
	if needIOS {
		issues = append(issues, checkStaticIOS(root)...)
	}
	if needAndroid {
		issues = append(issues, checkStaticAndroid(root)...)
	}
	return issues
}

func checkStaticIOS(root string) []Issue {
	var issues []Issue
	meta := filepath.Join(root, "ios", "fastlane", "metadata")
	issues = append(issues, checkIOSLocaleTree(root, meta, false)...)

	shots := filepath.Join(root, "ios", "fastlane", "screenshots")
	if !ScreenshotsDeferred(root) &&
		!hasImageUnder(shots) &&
		!hasImageUnder(filepath.Join(root, "test", "goldens", "fastlane", "screenshots")) &&
		!hasRootGoldenToolkitScreenshots(root) {
		issues = append(issues, Issue{Path: rel(root, shots), Message: "keine iOS-Screenshots gefunden"})
	}
	return issues
}

func checkStaticAndroid(root string) []Issue {
	var issues []Issue
	meta := filepath.Join(root, "android", "fastlane", "metadata")
	issues = append(issues, checkAndroidLocaleTree(root, meta, false)...)

	phoneOK := false
	featureOK := false
	locales, err := os.ReadDir(meta)
	if err == nil {
		for _, e := range locales {
			if !e.IsDir() {
				continue
			}
			locDir := filepath.Join(meta, e.Name())
			if hasImageUnder(filepath.Join(locDir, "images", "phoneScreenshots")) {
				phoneOK = true
			}
			if fileExists(locDir, "images", "featureGraphic.png") {
				featureOK = true
			}
		}
	}
	if !dirExists(meta) {
		return issues
	}
	if !ScreenshotsDeferred(root) &&
		!phoneOK &&
		!hasImageUnder(filepath.Join(root, "test", "goldens", "fastlane", "screenshots")) &&
		!hasRootGoldenToolkitScreenshots(root) {
		issues = append(issues, Issue{Path: rel(root, meta), Message: "keine Android phoneScreenshots"})
	}
	if !featureOK {
		issues = append(issues, Issue{Path: rel(root, meta), Message: "featureGraphic.png fehlt"})
	}
	return issues
}

// ScreenshotTriggerFile marks a pipeline that will capture store screenshots.
// When present at the repo root, image assets are not required yet.
const ScreenshotTriggerFile = ".doppelt-digital-create-new-screenshots"

func ScreenshotsDeferred(root string) bool {
	return fileExists(root, ScreenshotTriggerFile)
}

func ReportIssues(issues []Issue) {
	for _, issue := range issues {
		fmt.Fprintf(os.Stderr, "  - %s: %s\n", issue.Path, issue.Message)
	}
	if HasStoreMetadataLayoutIssues(issues) {
		fmt.Fprint(os.Stderr, WhitelabelStoreMetadataLayoutHelp())
	}
}

// HasStoreMetadataLayoutIssues is true when findings point at missing Fastlane
// locale trees (ios/android fastlane/metadata).
func HasStoreMetadataLayoutIssues(issues []Issue) bool {
	for _, issue := range issues {
		if strings.Contains(issue.Path, "fastlane/metadata") ||
			strings.Contains(issue.Message, "Locale-Ordner") ||
			strings.Contains(issue.Message, "Verzeichnis fehlt") {
			return true
		}
	}
	return false
}

// HasTranslationLayoutIssues is kept as an alias for older callers/tests.
func HasTranslationLayoutIssues(issues []Issue) bool {
	return HasStoreMetadataLayoutIssues(issues)
}

// WhitelabelStoreMetadataLayoutHelp is printed once after store-metadata findings.
func WhitelabelStoreMetadataLayoutHelp() string {
	return `
Erwartete Whitelabel-Fastlane-Struktur (pro Variante, wie deliver/supply):

  .application-platform/variants/<variant-id>/
    variant.json
    app-icon.png
    ios/fastlane/metadata/
      <locale>/                    z. B. de-DE, en-US, es-ES, fr-FR, it, nl-NL, pl
        name.txt
        subtitle.txt
        description.txt
        keywords.txt
        promotional_text.txt
        release_notes.txt
        support_url.txt            muss mit https:// beginnen
        marketing_url.txt          muss mit https:// beginnen
        privacy_url.txt            muss mit https:// beginnen
    ios/fastlane/screenshots/<locale>/          (raw + Frameit)
    ios/fastlane/screenshots-figma/<locale>/    (Figma/Compositor)
    android/fastlane/metadata/
      <locale>/                    z. B. de-DE, en-US
        title.txt
        short_description.txt
        full_description.txt
        recent_changes.txt
        support_url.txt
        marketing_url.txt
        privacy_url.txt
        changelogs/default.txt
        images/phoneScreenshots/               (Frameit)
        images/sevenInchScreenshots/
        images/tenInchScreenshots/
        images-figma/                          (Figma/Compositor)
    android/fastlane/screenshots/<locale>/     (raw)

Store-Texte liegen in diesen Fastlane-Dateien, nicht unter translations/ und
nicht in variant.json. iOS-Locales nutzen Bindestrich (de-DE); it/pl wie bei
App Store Connect. Raw-Screenshots von "mp app screenshot generate" liegen
unter .application-platform/variants/<id>/…/fastlane/screenshots/, gerahmte
Store-Shots unter derselben Fastlane-Struktur (iOS) bzw. metadata/images
(Android).

`
}

func WhitelabelTranslationLayoutHelp() string {
	return WhitelabelStoreMetadataLayoutHelp()
}

func parseFilter(raw string) map[string]bool {
	out := map[string]bool{}
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			out[part] = true
		}
	}
	return out
}

func envTruthy(key string) bool {
	v, ok := os.LookupEnv(key)
	if !ok {
		return false
	}
	return envTruthyValue(v)
}

func envTruthyValue(v string) bool {
	v = strings.ToLower(strings.TrimSpace(v))
	return v == "true" || v == "1" || v == "yes"
}

func fileExists(parts ...string) bool {
	_, err := os.Stat(filepath.Join(parts...))
	return err == nil
}

func dirExists(parts ...string) bool {
	info, err := os.Stat(filepath.Join(parts...))
	return err == nil && info.IsDir()
}

func fileNonEmpty(path string) bool {
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	return strings.TrimSpace(string(data)) != ""
}

func anyNonEmpty(paths ...string) bool {
	for _, p := range paths {
		if fileNonEmpty(p) {
			return true
		}
	}
	return false
}

func readTrimmed(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func isHTTPSURL(s string) bool {
	return strings.HasPrefix(strings.ToLower(s), "https://")
}

func hasImageUnder(dir string) bool {
	var found bool
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		ext := strings.ToLower(filepath.Ext(d.Name()))
		switch ext {
		case ".png", ".jpg", ".jpeg", ".webp":
			found = true
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

// hasRootGoldenToolkitScreenshots detects golden_toolkit outputs like
// test/goldens/de_DE.02_home.iphone_14_pro_max.png (Frameit syncs these into
// fastlane/screenshots at build time; they need not be duplicated in git).
func hasRootGoldenToolkitScreenshots(root string) bool {
	entries, err := os.ReadDir(filepath.Join(root, "test", "goldens"))
	if err != nil {
		return false
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := strings.ToLower(filepath.Ext(name))
		if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
			continue
		}
		base := strings.TrimSuffix(name, filepath.Ext(name))
		// locale.screen.device
		if strings.Count(base, ".") >= 2 {
			return true
		}
	}
	return false
}

func rel(root, path string) string {
	r, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return r
}
