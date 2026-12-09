package screenshot

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/whitelabel"
)

type overlayBackup struct {
	path string
	data []byte
	had  bool
}

func applyVariant(opts Options) ([]overlayBackup, error) {
	if !opts.Whitelabel() {
		return nil, nil
	}
	variantJSON, err := resolveCityVariantJSON(opts.Root, opts.Variant)
	if err != nil {
		return nil, err
	}
	cityJSON, err := cityConfigJSON(variantJSON)
	if err != nil {
		return nil, err
	}

	var backups []overlayBackup
	dests := append(cityConfigDestinations(opts.Root, opts.Platform), variantJSONDestinations(opts.Root, opts.Platform)...)
	seen := map[string]bool{}
	for _, dest := range dests {
		if seen[dest] {
			continue
		}
		seen[dest] = true
		if _, err := os.Stat(dest); err != nil {
			continue
		}
		backups = append(backups, snapshotFile(dest))
		if err := os.WriteFile(dest, cityJSON, 0o644); err != nil {
			_ = restoreOverlays(backups)
			return nil, fmt.Errorf("write %s: %w", dest, err)
		}
		output.Info("Varianten-Config → %s", dest)
	}
	backups, err = applyVariantBranding(opts, variantJSON, backups)
	if err != nil {
		_ = restoreOverlays(backups)
		return nil, err
	}
	return backups, nil
}

func applyVariantBranding(opts Options, variantJSON string, backups []overlayBackup) ([]overlayBackup, error) {
	variant, err := whitelabel.LoadVariant(variantJSON)
	if err != nil {
		return backups, err
	}
	cfg := whitelabel.BuildCityConfig(variant)
	displayName, _ := cfg["displayName"].(string)
	variantDir := filepath.Dir(variantJSON)
	iconSrc := filepath.Join(variantDir, "app-icon.png")
	if _, err := os.Stat(iconSrc); err == nil {
		for _, dest := range appIconPNGDestinations(opts.Root) {
			backups = append(backups, snapshotFile(dest))
			if err := copyFile(iconSrc, dest); err != nil {
				return backups, fmt.Errorf("app icon %s: %w", dest, err)
			}
			output.Info("App-Icon → %s", dest)
		}
		if opts.Platform == PlatformAndroid {
			for _, dest := range whitelabel.AndroidLauncherPNGPaths(opts.Root) {
				backups = append(backups, snapshotFile(dest))
			}
			n, err := whitelabel.WriteExistingAndroidMipmaps(opts.Root, iconSrc)
			if err != nil {
				return backups, fmt.Errorf("launcher icons: %w", err)
			}
			if n > 0 {
				output.Info("Launcher-Icons → %d mipmap-Dateien", n)
			}
		}
	}
	if strings.TrimSpace(displayName) == "" {
		return backups, nil
	}
	if opts.Platform == PlatformIOS {
		for _, dest := range pbxprojDestinations(opts.Root) {
			backups = append(backups, snapshotFile(dest))
		}
		if err := whitelabel.PatchIOSDisplayName(opts.Root, displayName); err != nil {
			return backups, err
		}
		output.Info("Homescreen-Name → %s", displayName)
	}
	if opts.Platform == PlatformAndroid {
		for _, dest := range androidAppNameDestinations(opts.Root) {
			if _, err := os.Stat(dest); err != nil {
				continue
			}
			backups = append(backups, snapshotFile(dest))
		}
		if err := whitelabel.PatchAndroidIdentifiers(opts.Root, "", displayName); err != nil {
			return backups, err
		}
		output.Info("Launcher-Name → %s", displayName)
	}
	return backups, nil
}

func appIconPNGDestinations(root string) []string {
	var dests []string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && skipWalkDir(d.Name()) {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			return nil
		}
		switch d.Name() {
		case "AppIcon.appiconset":
			found := 0
			for _, name := range []string{"icon.png", "AppIcon.png"} {
				p := filepath.Join(path, name)
				if _, err := os.Stat(p); err == nil {
					dests = append(dests, p)
					found++
				}
			}
			if found == 0 {
				dests = append(dests, filepath.Join(path, "icon.png"))
			}
		case "icon.imageset":
			dests = append(dests, filepath.Join(path, "icon.png"))
		}
		return nil
	})
	return dests
}

func pbxprojDestinations(root string) []string {
	var dests []string
	_ = filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && skipWalkDir(d.Name()) {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".pbxproj") {
			return nil
		}
		dests = append(dests, path)
		return nil
	})
	return dests
}

func androidAppNameDestinations(root string) []string {
	return []string{
		filepath.Join(root, "android", "app", "src", "main", "res", "values", "strings.xml"),
		filepath.Join(root, "app", "src", "main", "res", "values", "strings.xml"),
	}
}

func resolveCityVariantJSON(root, variant string) (string, error) {
	local, err := whitelabel.ResolveVariantDir(root, variant)
	candidates := []string{}
	if err == nil {
		candidates = append(candidates, filepath.Join(local, "variant.json"))
	}
	for _, platform := range []string{"ios", "android"} {
		paths := config.ProjectFileCandidates(filepath.Join(root, "..", platform), "variants", variant, "variant.json")
		candidates = append(candidates, paths[:]...)
	}
	var fallback string
	for _, path := range candidates {
		if _, statErr := os.Stat(path); statErr != nil {
			continue
		}
		if fallback == "" {
			fallback = path
		}
		if variantHasMapCenter(path) {
			return path, nil
		}
	}
	if fallback != "" {
		return fallback, nil
	}
	if err != nil {
		return "", err
	}
	return "", fmt.Errorf("variant.json für %s nicht gefunden", variant)
}

func variantHasMapCenter(path string) bool {
	variant, err := whitelabel.LoadVariant(path)
	if err != nil {
		return false
	}
	_, ok := whitelabel.FloatField(variant.Merged(), "map_center_lat", "mapCenterLat")
	return ok
}

func cityMapCenter(opts Options) (lat, lng float64) {
	lat, lng = 52.52, 13.405
	if strings.TrimSpace(opts.Variant) == "" {
		return
	}
	path, err := resolveCityVariantJSON(opts.Root, opts.Variant)
	if err != nil {
		return
	}
	variant, err := whitelabel.LoadVariant(path)
	if err != nil {
		return
	}
	cfg := whitelabel.BuildCityConfig(variant)
	if v, ok := asFloat64(cfg["mapCenterLat"]); ok && v != 0 {
		lat = v
	}
	if v, ok := asFloat64(cfg["mapCenterLng"]); ok && v != 0 {
		lng = v
	}
	return
}

func asFloat64(v any) (float64, bool) {
	switch n := v.(type) {
	case float64:
		return n, true
	case float32:
		return float64(n), true
	case int:
		return float64(n), true
	case json.Number:
		f, err := n.Float64()
		return f, err == nil
	default:
		return 0, false
	}
}

func cityConfigJSON(variantJSON string) ([]byte, error) {
	variant, err := whitelabel.LoadVariant(variantJSON)
	if err != nil {
		return nil, err
	}
	cfg := whitelabel.BuildCityConfig(variant)
	if apiBase := whitelabel.StringField(variant.Merged(), "api_base_url", "apiBaseUrl"); apiBase != "" {
		cfg["apiBaseUrl"] = apiBase
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(raw, '\n'), nil
}

func snapshotFile(path string) overlayBackup {
	data, err := os.ReadFile(path)
	if err != nil {
		return overlayBackup{path: path, had: false}
	}
	return overlayBackup{path: path, data: data, had: true}
}

func restoreOverlays(backups []overlayBackup) error {
	for i := len(backups) - 1; i >= 0; i-- {
		b := backups[i]
		if !b.had {
			_ = os.Remove(b.path)
			continue
		}
		if err := os.WriteFile(b.path, b.data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func variantJSONDestinations(root string, plat Platform) []string {
	if plat == PlatformIOS {
		return []string{
			filepath.Join(root, "ios", "PublicToilets", "assets", "variant.json"),
			filepath.Join(root, "PublicToilets", "assets", "variant.json"),
		}
	}
	return []string{
		filepath.Join(root, "android", "app", "src", "main", "assets", "variant.json"),
		filepath.Join(root, "app", "src", "main", "assets", "variant.json"),
	}
}

func cityConfigDestinations(root string, plat Platform) []string {
	if plat == PlatformIOS {
		return []string{
			filepath.Join(root, "ios", "PublicToilets", "CityConfig.json"),
			filepath.Join(root, "PublicToilets", "CityConfig.json"),
		}
	}
	return []string{
		filepath.Join(root, "android", "app", "src", "main", "assets", "CityConfig.json"),
		filepath.Join(root, "app", "src", "main", "assets", "CityConfig.json"),
	}
}

func skipWalkDir(name string) bool {
	switch name {
	case ".git", "DerivedData", "node_modules", "Pods", "build", ".build":
		return true
	default:
		return false
	}
}
