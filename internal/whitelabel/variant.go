package whitelabel

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Variant struct {
	SystemProperties     map[string]any `json:"system_properties"`
	Properties           map[string]any `json:"properties"`
	AdditionalProperties map[string]any `json:"additional_properties"`
}

func LoadVariant(path string) (Variant, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Variant{}, err
	}
	var variant Variant
	if err := json.Unmarshal(raw, &variant); err != nil {
		return Variant{}, fmt.Errorf("variant.json: %w", err)
	}
	if variant.SystemProperties == nil {
		variant.SystemProperties = map[string]any{}
	}
	if variant.Properties == nil {
		variant.Properties = map[string]any{}
	}
	if variant.AdditionalProperties == nil {
		variant.AdditionalProperties = map[string]any{}
	}
	return variant, nil
}

func (v Variant) Merged() map[string]any {
	out := map[string]any{}
	for key, value := range v.AdditionalProperties {
		out[key] = value
	}
	for key, value := range v.Properties {
		out[key] = value
	}
	return out
}

func (v Variant) Translations() map[string]map[string]string {
	merged := v.Merged()
	raw, _ := merged["translations"].(map[string]any)
	if raw == nil {
		return map[string]map[string]string{}
	}
	return NormalizeTranslations(raw)
}

func NormalizeTranslations(raw map[string]any) map[string]map[string]string {
	out := map[string]map[string]string{}
	for locale, value := range raw {
		fields, ok := value.(map[string]any)
		if !ok {
			continue
		}
		localeMap := map[string]string{}
		for key, field := range fields {
			if field == nil {
				continue
			}
			text := strings.TrimSpace(fmt.Sprint(field))
			if text == "" || text == "<nil>" {
				continue
			}
			localeMap[key] = text
		}
		if len(localeMap) > 0 {
			out[locale] = localeMap
		}
	}
	return out
}

func StringField(values map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := values[key]; ok {
			if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
				return strings.TrimSpace(text)
			}
		}
	}
	return ""
}

func FloatField(values map[string]any, keys ...string) (float64, bool) {
	for _, key := range keys {
		value, ok := values[key]
		if !ok || value == nil {
			continue
		}
		switch typed := value.(type) {
		case float64:
			return typed, true
		case json.Number:
			n, err := typed.Float64()
			if err == nil {
				return n, true
			}
		case string:
			var n float64
			if _, err := fmt.Sscanf(strings.TrimSpace(typed), "%f", &n); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}
