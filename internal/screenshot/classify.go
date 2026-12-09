package screenshot

import (
	"path/filepath"
	"strings"
)

type ShotKind string

const (
	ShotMap      ShotKind = "01_map"
	ShotList     ShotKind = "02_list"
	ShotSettings ShotKind = "03_settings"
)

type DeviceSlot string

const (
	SlotIPhone69        DeviceSlot = "iphone-69"
	SlotIPhone63        DeviceSlot = "iphone-63"
	SlotIPad13          DeviceSlot = "ipad-13"
	SlotAndroidPhone    DeviceSlot = "phone"
	SlotAndroidTablet7  DeviceSlot = "android-7"
	SlotAndroidTablet10 DeviceSlot = "android-10"
)

func isTabletSlot(slot DeviceSlot) bool {
	switch slot {
	case SlotIPad13, SlotAndroidTablet7, SlotAndroidTablet10:
		return true
	default:
		return false
	}
}

func classifyScreenshot(name string) (DeviceSlot, ShotKind, bool) {
	base := strings.ToLower(filepath.Base(name))
	base = strings.TrimSuffix(base, filepath.Ext(base))
	base = strings.TrimSuffix(base, "_framed")
	base = strings.TrimSuffix(base, "_figma")

	var kind ShotKind
	switch {
	case strings.Contains(base, "01_map") || strings.HasSuffix(base, "map"):
		kind = ShotMap
	case strings.Contains(base, "02_list") || strings.Contains(base, "_list"):
		kind = ShotList
	case strings.Contains(base, "03_settings") || strings.Contains(base, "settings"):
		kind = ShotSettings
	default:
		return "", "", false
	}

	switch {
	case strings.Contains(base, "ipad"):
		return SlotIPad13, kind, true
	case strings.Contains(base, "pro max") || strings.Contains(base, "pro_max") || strings.Contains(base, "6.9"):
		return SlotIPhone69, kind, true
	case strings.Contains(base, "iphone"):
		return SlotIPhone63, kind, true
	case androidTablet7Name(base):
		return SlotAndroidTablet7, kind, true
	case androidTablet10Name(base):
		return SlotAndroidTablet10, kind, true
	default:
		return SlotAndroidPhone, kind, true
	}
}

func androidTablet7Name(base string) bool {
	return strings.Contains(base, "nexus_7") ||
		strings.Contains(base, "nexus 7") ||
		strings.Contains(base, "seveninch") ||
		strings.Contains(base, "seven_inch") ||
		strings.Contains(base, "7inch")
}

func androidTablet10Name(base string) bool {
	return strings.Contains(base, "pixel_slate") ||
		strings.Contains(base, "pixel slate") ||
		strings.Contains(base, "teninch") ||
		strings.Contains(base, "ten_inch") ||
		strings.Contains(base, "10inch") ||
		strings.Contains(base, "pixel_c") ||
		strings.Contains(base, "nexus_10")
}

func shotKindFromName(name string) ShotKind {
	_, kind, ok := classifyScreenshot(name)
	if !ok {
		return ""
	}
	return kind
}
