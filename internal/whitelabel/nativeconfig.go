package whitelabel

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var flutterColorHex = map[string]string{
	"Colors.red":    "#D50000",
	"Colors.blue":   "#2962FF",
	"Colors.green":  "#008000",
	"Colors.orange": "#EF6C00",
	"Colors.purple": "#7C4DFF",
	"Colors.yellow": "#F9A825",
}

func InferNativeConfigKind(outputPath string) string {
	// Existing native apps may already ship a config JSON; the filename selects
	// the schema. Commands and flags stay generic (provider / city / generic).
	switch strings.ToLower(filepath.Base(outputPath)) {
	case "opnvconfig.json":
		return "provider"
	case "cityconfig.json":
		return "city"
	default:
		return "generic"
	}
}

func WriteNativeConfig(kind, variantJSONPath, outputPath string) error {
	variant, err := LoadVariant(variantJSONPath)
	if err != nil {
		return err
	}
	if strings.TrimSpace(kind) == "" {
		kind = InferNativeConfigKind(outputPath)
	}
	var payload any
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "provider", "opnv":
		payload = BuildProviderConfig(variant)
	case "city", "toilets":
		payload = BuildCityConfig(variant)
	case "generic", "flutter", "expo", "unknown", "":
		payload = variant.Merged()
	default:
		return fmt.Errorf("unknown native config kind %q", kind)
	}
	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(outputPath, append(raw, '\n'), 0o644)
}

func BuildProviderConfig(variant Variant) map[string]any {
	merged := variant.Merged()
	system := variant.SystemProperties
	providerID := resolveProviderID(merged, system)
	variantID := StringField(system, "id")
	if variantID == "" {
		variantID = providerID
	}
	displayName := StringField(merged, "displayName", "display_name")
	if displayName == "" {
		displayName = StringField(system, "name")
	}
	if displayName == "" {
		displayName = variantID
	}
	homepage := StringField(merged, "homepage_prod_url", "homepageProdUrl")
	apiBase := StringField(merged, "api_base_url", "apiBaseUrl")
	if apiBase == "" && homepage != "" {
		apiBase = "https://api." + homepage
	}
	if apiBase == "" {
		apiBase = "http://localhost:3000"
	}
	features, _ := merged["features"].(map[string]any)
	if features == nil {
		features = map[string]any{}
	}
	translations := variant.Translations()
	dataSourceName := firstTranslation(translations, "custom_app_data_source_name")
	if dataSourceName == "" {
		dataSourceName = "Open Data"
	}
	dataSourceURL := firstTranslation(translations, "custom_app_data_source_url")
	cfg := map[string]any{
		"variantId":       variantID,
		"displayName":     displayName,
		"providerId":      providerID,
		"primaryColorHex": resolvePrimaryColor(merged),
		"apiBaseUrl":      strings.TrimRight(apiBase, "/"),
		"backendBasePath": firstNonEmpty(StringField(merged, "backend_base_path"), "/v1"),
		"apiToken":        StringField(merged, "api_token"),
		"features": map[string]any{
			"map":      features["map"] != false,
			"failures": features["failures"] != false,
		},
		"demoSearchString": StringField(merged, "demo_search_string"),
		"dataSourceName":   dataSourceName,
		"dataSourceUrl":    dataSourceURL,
		"iosBundleId":      StringField(merged, "ios_bundle_id"),
	}
	if lat, ok := FloatField(merged, "map_center_lat", "mapCenterLat"); ok {
		cfg["mapCenterLat"] = lat
	}
	if lng, ok := FloatField(merged, "map_center_lng", "mapCenterLng"); ok {
		cfg["mapCenterLng"] = lng
	}
	return cfg
}

func BuildCityConfig(variant Variant) map[string]any {
	merged := variant.Merged()
	system := variant.SystemProperties
	displayName := StringField(merged, "displayName", "display_name")
	if displayName == "" {
		displayName = StringField(system, "name")
	}
	cfg := map[string]any{
		"cityId":         firstNonEmpty(StringField(merged, "cityId", "city_id"), StringField(system, "id")),
		"cityName":       firstNonEmpty(StringField(merged, "cityName", "city_name"), displayName),
		"displayName":    displayName,
		"accentColor":    firstNonEmpty(StringField(merged, "accentColor", "accent_color", "primary_color"), "#E2001A"),
		"dataSource":     firstNonEmpty(StringField(merged, "dataSource", "data_source"), "osm"),
		"dataUrl":        StringField(merged, "dataUrl", "data_url"),
		"feedbackEmail":  StringField(merged, "feedbackEmail", "feedback_email"),
		"dataSourceName": firstNonEmpty(StringField(merged, "dataSourceName", "data_source_name"), "OpenStreetMap"),
		"dataSourceUrl":  firstNonEmpty(StringField(merged, "dataSourceUrl", "data_source_url"), "https://www.openstreetmap.org/copyright"),
	}
	if lat, ok := FloatField(merged, "mapCenterLat", "map_center_lat"); ok {
		cfg["mapCenterLat"] = lat
	}
	if lng, ok := FloatField(merged, "mapCenterLng", "map_center_lng"); ok {
		cfg["mapCenterLng"] = lng
	}
	if span, ok := FloatField(merged, "mapSpan", "map_span"); ok {
		cfg["mapSpan"] = span
	} else {
		cfg["mapSpan"] = 0.1
	}
	return cfg
}

func resolveProviderID(props, system map[string]any) string {
	if id := StringField(props, "provider_id"); id != "" {
		return id
	}
	vid := StringField(system, "id")
	switch {
	case strings.HasSuffix(vid, "-live"):
		return strings.TrimSuffix(vid, "-live")
	case strings.HasSuffix(vid, "-fahrplan"):
		return strings.TrimSuffix(vid, "-fahrplan")
	case strings.Contains(vid, "-"):
		return strings.Split(vid, "-")[0]
	case vid != "":
		return vid
	default:
		return "provider"
	}
}

func resolvePrimaryColor(merged map[string]any) string {
	primary := StringField(merged, "primary_color")
	if strings.HasPrefix(primary, "#") {
		return primary
	}
	if hex, ok := flutterColorHex[primary]; ok {
		return hex
	}
	icon := StringField(merged, "icon_color")
	if strings.HasPrefix(icon, "#") {
		return icon
	}
	return "#3366CC"
}

func firstTranslation(translations map[string]map[string]string, key string) string {
	for _, locale := range []string{"de_DE", "en_US"} {
		if translations[locale] != nil && translations[locale][key] != "" {
			return translations[locale][key]
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
