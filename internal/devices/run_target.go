package devices

import (
	"fmt"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

// ListForRunTarget returns devices relevant to a run-local mobile target.
func ListForRunTarget(target string) ([]Device, error) {
	switch mobile.NormalizeTarget(target) {
	case "ios-simulator":
		if !platform.IsMacOS() {
			return nil, fmt.Errorf("iOS simulators are only available on macOS")
		}
		return listIOSSimulators()
	case "ios-device":
		if !platform.IsMacOS() {
			return nil, fmt.Errorf("iOS devices are only available on macOS")
		}
		return listIOSPhysical()
	case "android-emulator":
		all, err := listAndroid()
		if err != nil {
			return nil, err
		}
		return filterDevices(all, func(d Device) bool {
			return d.Kind == "emulator" || d.Kind == "avd"
		}), nil
	case "android-device":
		all, err := listAndroid()
		if err != nil {
			return nil, err
		}
		return filterDevices(all, func(d Device) bool {
			return d.Kind == "device" && !strings.HasPrefix(d.ID, "emulator-")
		}), nil
	default:
		return nil, fmt.Errorf("unknown device target %q", target)
	}
}

func filterDevices(devices []Device, keep func(Device) bool) []Device {
	var out []Device
	for _, d := range devices {
		if keep(d) {
			out = append(out, d)
		}
	}
	sortDevices(out)
	return out
}

// FormatDeviceTable renders devices for CLI error hints.
func FormatDeviceTable(devices []Device) string {
	if len(devices) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString(fmt.Sprintf("%-40s %-30s %-14s %s\n", "ID", "NAME", "OS", "MODEL"))
	for _, d := range devices {
		b.WriteString(fmt.Sprintf(
			"%-40s %-30s %-14s %s\n",
			truncate(d.ID, 40),
			truncate(d.Name, 30),
			formatOSDisplay(d),
			d.ModelKey,
		))
	}
	return strings.TrimRight(b.String(), "\n")
}
