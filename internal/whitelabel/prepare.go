package whitelabel

import (
	"path/filepath"
	"strings"
)

type PrepareOptions struct {
	Workdir          string
	VariantDir       string
	Kind             string
	Platforms        []string
	TitleStyle       string
	IOSBundleID      string
	AndroidBundleID  string
	NativeConfigPath string
}

type PrepareResult struct {
	Materialize MaterializeResult
	IconNote    string
}

func Prepare(opts PrepareOptions) (PrepareResult, error) {
	variant, err := LoadVariant(filepath.Join(opts.VariantDir, "variant.json"))
	if err != nil {
		return PrepareResult{}, err
	}
	merged := variant.Merged()
	displayName := StringField(merged, "displayName", "display_name")
	if displayName == "" {
		displayName = StringField(variant.SystemProperties, "name")
	}
	cityID := StringField(merged, "cityId", "city_id")
	if cityID == "" {
		cityID = StringField(variant.SystemProperties, "id")
	}
	cityName := StringField(merged, "cityName", "city_name")
	if cityName == "" {
		cityName = displayName
	}
	iosBundle := StringField(merged, "ios_bundle_id")
	if opts.IOSBundleID != "" {
		iosBundle = opts.IOSBundleID
	}
	androidBundle := StringField(merged, "android_bundle_id")
	if opts.AndroidBundleID != "" {
		androidBundle = opts.AndroidBundleID
	}

	nativeConfigPath := strings.TrimSpace(opts.NativeConfigPath)
	if nativeConfigPath == "" {
		nativeConfigPath = DetectNativeConfigPath(opts.Workdir)
	}
	if nativeConfigPath != "" {
		if err := WriteNativeConfig(opts.Kind, filepath.Join(opts.VariantDir, "variant.json"), nativeConfigPath); err != nil {
			return PrepareResult{}, err
		}
	}

	platforms := opts.Platforms
	has := func(name string) bool {
		if len(platforms) == 0 {
			return true
		}
		for _, platform := range platforms {
			if strings.EqualFold(strings.TrimSpace(platform), name) {
				return true
			}
		}
		return false
	}
	if has("ios") {
		if err := PatchIOSBundleIDs(opts.Workdir, iosBundle); err != nil {
			return PrepareResult{}, err
		}
		if err := PatchIOSDisplayName(opts.Workdir, displayName); err != nil {
			return PrepareResult{}, err
		}
	}
	if has("android") {
		if err := PatchAndroidIdentifiers(opts.Workdir, androidBundle, displayName); err != nil {
			return PrepareResult{}, err
		}
	}
	if err := WriteBundleEnv(opts.Workdir, iosBundle, androidBundle, displayName); err != nil {
		return PrepareResult{}, err
	}

	materialize, err := MaterializeStoreMetadata(MaterializeOptions{
		Workdir:      opts.Workdir,
		VariantDir:   opts.VariantDir,
		Translations: variant.Translations(),
		Platforms:    platforms,
		TitleStyle:   opts.TitleStyle,
		DisplayName:  displayName,
		CityID:       cityID,
		CityName:     cityName,
	})
	if err != nil {
		return PrepareResult{}, err
	}

	result := PrepareResult{Materialize: materialize}
	note, err := SeedIcons(SeedIconsOptions{Workdir: opts.Workdir, VariantDir: opts.VariantDir})
	if err != nil {
		return result, err
	}
	result.IconNote = note
	return result, nil
}
