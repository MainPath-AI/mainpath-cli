package mobile

import (
	"fmt"
	"strings"
)

type RunArgs struct {
	Target      string
	OS          string
	Model       string
	HardwareID  string
	Instance    int
	VariationID string
	Port        int
}

func NormalizeTarget(raw string) string {
	switch strings.ToLower(raw) {
	case "chrome", "web":
		return "chrome"
	case "ios-simulator", "ios_simulator":
		return "ios-simulator"
	case "android", "android-emulator", "android_emulator":
		return "android-emulator"
	case "ios-device", "ios_device":
		return "ios-device"
	case "android-device", "android_device":
		return "android-device"
	case "macos":
		return "macos"
	case "windows":
		return "windows"
	case "linux":
		return "linux"
	default:
		return strings.ToLower(raw)
	}
}

func PortOffset(target string, instance int) (int, error) {
	switch NormalizeTarget(target) {
	case "chrome":
		return 0, nil
	case "ios-simulator":
		return 1, nil
	case "android-emulator":
		return 2, nil
	case "ios-device":
		if instance < 0 || instance > 2 {
			return 0, fmt.Errorf("ios-device port slot must be 0, 1, or 2")
		}
		return 3 + instance, nil
	case "android-device":
		if instance < 0 || instance > 2 {
			return 0, fmt.Errorf("android-device port slot must be 0, 1, or 2")
		}
		return 6 + instance, nil
	case "macos":
		return 9, nil
	case "windows":
		return 10, nil
	case "linux":
		return 11, nil
	default:
		return 0, fmt.Errorf("unknown run target: %s", target)
	}
}

func PortForTarget(base, stride int, target string, instance int) (int, error) {
	offset, err := PortOffset(target, instance)
	if err != nil {
		return 0, err
	}
	return base + offset, nil
}

func IsMobileIOSOrAndroid(target string) bool {
	switch NormalizeTarget(target) {
	case "ios-simulator", "android-emulator", "ios-device", "android-device":
		return true
	default:
		return false
	}
}

func DeviceIDForTarget(target, osKey, model, hardwareID string) string {
	target = NormalizeTarget(target)
	if hardwareID != "" {
		return hardwareID
	}
	if osKey != "" && model != "" {
		return fmt.Sprintf("%s|%s", osKey, model)
	}
	switch target {
	case "chrome":
		return "chrome"
	case "ios-simulator":
		if osKey != "" || model != "" {
			return strings.Trim(fmt.Sprintf("%s|%s", osKey, model), "|")
		}
		return "ios"
	case "android-emulator":
		return "android"
	case "macos":
		return "macos"
	case "windows":
		return "windows"
	case "linux":
		return "linux"
	default:
		return target
	}
}
