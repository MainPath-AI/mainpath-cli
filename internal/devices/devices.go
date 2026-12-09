package devices

import (
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/androidsdk"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

type Device struct {
	Kind     string `json:"kind"`
	Platform string `json:"platform"`
	ID       string `json:"id"`
	Name     string `json:"name"`
	// OSVersion is the marketing/release version for UI (e.g. "15", not API 35).
	OSVersion string `json:"osVersion"`
	// APILevel is the Android SDK/API level when known (e.g. "35"). Empty on iOS.
	APILevel string `json:"apiLevel,omitempty"`
	ModelKey string `json:"modelKey"`
}

func List(platformFilter string, asJSON bool) error {
	var devices []Device
	var err error

	switch platformFilter {
	case "ios":
		if !platform.IsMacOS() {
			output.Warn("iOS devices are only available on macOS.")
		} else {
			devices, err = listIOS()
		}
	case "android":
		devices, err = listAndroid()
	case "all":
		if platform.IsMacOS() {
			ios, errIOS := listIOS()
			if errIOS != nil {
				err = errIOS
			} else {
				devices = append(devices, ios...)
			}
		}
		android, errAndroid := listAndroid()
		if errAndroid != nil && err == nil {
			err = errAndroid
		} else if errAndroid == nil {
			devices = append(devices, android...)
		}
	default:
		return fmt.Errorf("unknown platform %q (use ios, android, or all)", platformFilter)
	}
	if err != nil {
		return err
	}

	sortDevices(devices)

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(devices)
	}
	printGroupedDeviceList(devices, platformFilter)
	return nil
}

type deviceSection struct {
	title   string
	devices []Device
}

func printGroupedDeviceList(devices []Device, platformFilter string) {
	sections := buildDeviceSections(devices, platformFilter)
	for i, section := range sections {
		if i > 0 {
			fmt.Println()
		}
		fmt.Println(section.title)
		if len(section.devices) == 0 {
			fmt.Println("(none)")
			continue
		}
		for _, d := range section.devices {
			fmt.Printf(
				"  %-38s %-28s %-12s %s\n",
				truncate(d.ID, 38),
				truncate(d.Name, 28),
				formatOSDisplay(d),
				d.ModelKey,
			)
		}
	}
}

func buildDeviceSections(devices []Device, platformFilter string) []deviceSection {
	var sections []deviceSection
	if platformFilter == "all" || platformFilter == "ios" {
		sections = append(sections,
			deviceSection{title: "Real iOS Devices:", devices: filterDevicesByKind(devices, "ios", "device")},
		)
	}
	if platformFilter == "all" || platformFilter == "android" {
		sections = append(sections,
			deviceSection{title: "Real Android Devices:", devices: filterDevicesByKind(devices, "android", "device")},
		)
	}
	if platformFilter == "all" || platformFilter == "ios" {
		sections = append(sections,
			deviceSection{title: "iOS Simulators:", devices: filterDevicesByKind(devices, "ios", "simulator")},
		)
	}
	if platformFilter == "all" || platformFilter == "android" {
		sections = append(sections,
			deviceSection{title: "Android Emulators:", devices: filterAndroidEmulators(devices)},
		)
	}
	return sections
}

func filterDevicesByKind(devices []Device, platform, kind string) []Device {
	filtered := filterDevices(devices, func(d Device) bool {
		return d.Platform == platform && d.Kind == kind
	})
	sortDevices(filtered)
	return filtered
}

func filterAndroidEmulators(devices []Device) []Device {
	filtered := filterDevices(devices, func(d Device) bool {
		return d.Platform == "android" && (d.Kind == "emulator" || d.Kind == "avd")
	})
	sortDevices(filtered)
	return filtered
}

func sortDevices(devices []Device) {
	sort.SliceStable(devices, func(i, j int) bool {
		orderI, orderJ := deviceOrder(devices[i]), deviceOrder(devices[j])
		if orderI != orderJ {
			return orderI < orderJ
		}
		return strings.ToLower(devices[i].Name) < strings.ToLower(devices[j].Name)
	})
}

func deviceOrder(d Device) int {
	switch {
	case d.Platform == "ios" && d.Kind == "device":
		return 0
	case d.Platform == "android" && d.Kind == "device":
		return 1
	case d.Platform == "ios" && d.Kind == "simulator":
		return 2
	case d.Platform == "android" && (d.Kind == "emulator" || d.Kind == "avd"):
		return 3
	default:
		return 4
	}
}

func formatOSDisplay(d Device) string {
	version := strings.TrimSpace(d.OSVersion)
	if d.Platform == "android" {
		if version == "" {
			return "Android"
		}
		if strings.HasPrefix(strings.ToLower(version), "android") {
			return version
		}
		apiDigits := nonDigits.ReplaceAllString(version, "")
		if apiDigits != "" && version == apiDigits {
			return "Android " + apiDigits
		}
		return "Android " + version
	}

	nameLower := strings.ToLower(d.Name)
	if strings.Contains(nameLower, "watch") {
		if version == "" {
			return "watchOS"
		}
		if watchOSPrefix.MatchString(version) {
			return strings.ReplaceAll(version, " ", "")
		}
		return "watchOS " + version
	}
	if strings.Contains(nameLower, "ipad") {
		if version == "" {
			return "iPadOS"
		}
		if strings.HasPrefix(strings.ToLower(version), "ipados") {
			return version
		}
		return "iPadOS " + version
	}
	if version == "" {
		return "iOS"
	}
	if strings.HasPrefix(strings.ToLower(version), "ios") {
		return version
	}
	return "iOS " + version
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}

func listIOS() ([]Device, error) {
	if !executil.CommandExists("xcrun") {
		return nil, fmt.Errorf("xcrun not found (macOS + Xcode required)")
	}

	var devices []Device

	physical, err := listIOSPhysical()
	if err == nil {
		devices = append(devices, physical...)
	}

	simulators, err := listIOSSimulators()
	if err != nil {
		return nil, err
	}
	devices = append(devices, simulators...)

	return devices, nil
}

func listIOSSimulators() ([]Device, error) {
	out, err := executil.RunCapture("", "xcrun", "simctl", "list", "devices", "available", "-j")
	if err != nil {
		return nil, err
	}
	var devices []Device
	type simData struct {
		Devices map[string][]struct {
			Name        string `json:"name"`
			UDID        string `json:"udid"`
			IsAvailable bool   `json:"isAvailable"`
		} `json:"devices"`
	}
	var data simData
	if err := json.Unmarshal([]byte(out), &data); err != nil {
		return nil, err
	}
	for runtime, devs := range data.Devices {
		if !strings.Contains(runtime, "iOS") && !strings.Contains(strings.ToLower(runtime), "ios") {
			continue
		}
		osVer := ""
		if m := iosRuntimeVersion.FindStringSubmatch(runtime); len(m) > 1 {
			osVer = m[1]
		}
		for _, d := range devs {
			if !d.IsAvailable || d.UDID == "" {
				continue
			}
			devices = append(devices, Device{
				Kind:      "simulator",
				Platform:  "ios",
				ID:        d.UDID,
				Name:      d.Name,
				OSVersion: osVer,
				ModelKey:  normKey(d.Name),
			})
		}
	}
	return devices, nil
}

func listIOSPhysical() ([]Device, error) {
	host := localMacIdentity()
	if out, err := executil.RunCapture("", "xcrun", "devicectl", "list", "devices", "--json-output", "-"); err == nil {
		type devicectlPayload struct {
			Result struct {
				Devices []struct {
					DeviceProperties struct {
						Name            string `json:"name"`
						UDID            string `json:"udid"`
						OSVersionNumber string `json:"osVersionNumber"`
					} `json:"deviceProperties"`
					HardwareProperties struct {
						UDID string `json:"udid"`
					} `json:"hardwareProperties"`
				} `json:"devices"`
			} `json:"result"`
		}
		var payload devicectlPayload
		if err := json.Unmarshal([]byte(out), &payload); err == nil {
			var devices []Device
			for _, item := range payload.Result.Devices {
				udid := strings.TrimSpace(item.DeviceProperties.UDID)
				if udid == "" {
					udid = strings.TrimSpace(item.HardwareProperties.UDID)
				}
				name := strings.TrimSpace(item.DeviceProperties.Name)
				osVer := strings.TrimSpace(item.DeviceProperties.OSVersionNumber)
				if udid == "" || name == "" {
					continue
				}
				if host.matches(name, udid) {
					continue
				}
				devices = append(devices, Device{
					Kind:      "device",
					Platform:  "ios",
					ID:        udid,
					Name:      name,
					OSVersion: osVer,
					ModelKey:  normKey(name),
				})
			}
			if len(devices) > 0 {
				return devices, nil
			}
		}
	}

	out, err := executil.RunCapture("", "xcrun", "xctrace", "list", "devices")
	if err != nil {
		return nil, err
	}
	return parseXctracePhysicalDevices(out, host), nil
}

type macIdentity struct {
	hardwareUUID string
	names        map[string]struct{}
}

func localMacIdentity() macIdentity {
	id := macIdentity{names: map[string]struct{}{}}
	if out, err := executil.RunCapture("", "ioreg", "-rd1", "-c", "IOPlatformExpertDevice"); err == nil {
		if m := ioPlatformUUID.FindStringSubmatch(out); len(m) > 1 {
			id.hardwareUUID = strings.ToUpper(strings.TrimSpace(m[1]))
		}
	}
	for _, args := range [][]string{
		{"scutil", "--get", "ComputerName"},
		{"scutil", "--get", "LocalHostName"},
		{"hostname"},
		{"hostname", "-s"},
	} {
		out, err := executil.RunCapture("", args[0], args[1:]...)
		if err != nil {
			continue
		}
		name := strings.ToLower(strings.TrimSpace(out))
		if name == "" {
			continue
		}
		id.names[name] = struct{}{}
	}
	return id
}

func (id macIdentity) matches(name, udid string) bool {
	if id.hardwareUUID != "" && strings.EqualFold(strings.TrimSpace(udid), id.hardwareUUID) {
		return true
	}
	normalized := strings.ToLower(strings.TrimSpace(name))
	if normalized == "" {
		return false
	}
	if _, ok := id.names[normalized]; ok {
		return true
	}
	return false
}

// parseXctracePhysicalDevices extracts connected Apple devices from `xctrace list devices`.
// The Mac host itself is listed under "== Devices ==" and must be filtered out.
func parseXctracePhysicalDevices(out string, host macIdentity) []Device {
	var devices []Device
	section := ""
	for _, raw := range strings.Split(out, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "==") {
			lower := strings.ToLower(line)
			switch {
			case strings.Contains(lower, "simulator"):
				section = "simulators"
			case strings.Contains(lower, "device"):
				section = "devices"
			default:
				section = ""
			}
			continue
		}
		if section != "devices" || strings.Contains(line, "Simulator") {
			continue
		}
		if !strings.Contains(line, "(") || !strings.Contains(line, ")") {
			continue
		}
		name := strings.TrimSpace(strings.Split(line, "(")[0])
		udid := strings.TrimSpace(strings.TrimSuffix(strings.Split(line, "(")[1], ")"))
		if name == "" || udid == "" || strings.HasSuffix(name, ":") {
			continue
		}
		if host.matches(name, udid) {
			continue
		}
		devices = append(devices, Device{
			Kind:     "device",
			Platform: "ios",
			ID:       udid,
			Name:     name,
			ModelKey: normKey(name),
		})
	}
	return devices
}

func listAndroid() ([]Device, error) {
	sdk := androidSDKHome()
	adb := "adb"
	emulator := "emulator"
	if sdk != "" {
		if p := sdk + "/platform-tools/adb"; fileExists(p) {
			adb = p
		}
		if p := sdk + "/emulator/emulator"; fileExists(p) {
			emulator = p
		}
	}
	var devices []Device
	runningAVDs := make(map[string]bool)
	if out, err := executil.RunCapture("", adb, "devices"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 2 || fields[1] != "device" {
				continue
			}
			serial := fields[0]
			kind := "device"
			if strings.HasPrefix(serial, "emulator-") {
				kind = "emulator"
				if out, err := executil.RunCapture("", adb, "-s", serial, "emu", "avd", "name"); err == nil {
					name, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
					runningAVDs[strings.TrimSpace(name)] = true
				}
			}
			model, _ := executil.RunCapture("", adb, "-s", serial, "shell", "getprop", "ro.product.model")
			// Marketing release for UI ("15"); keep API separately for AVD presets.
			release, _ := executil.RunCapture("", adb, "-s", serial, "shell", "getprop", "ro.build.version.release")
			api, _ := executil.RunCapture("", adb, "-s", serial, "shell", "getprop", "ro.build.version.sdk")
			osVersion := strings.TrimSpace(release)
			apiLevel := strings.TrimSpace(api)
			if osVersion == "" {
				osVersion = apiLevel
			}
			name := strings.TrimSpace(model)
			if name == "" {
				name = serial
			}
			devices = append(devices, Device{
				Kind:      kind,
				Platform:  "android",
				ID:        serial,
				Name:      strings.TrimSpace(name),
				OSVersion: osVersion,
				APILevel:  apiLevel,
				ModelKey:  normKey(name),
			})
		}
	}
	if out, err := executil.RunCapture("", emulator, "-list-avds"); err == nil {
		for _, avd := range strings.Split(strings.TrimSpace(out), "\n") {
			avd = strings.TrimSpace(avd)
			if avd == "" || runningAVDs[avd] {
				continue
			}
			devices = append(devices, Device{
				Kind:     "avd",
				Platform: "android",
				ID:       avd,
				Name:     avd,
				ModelKey: normKey(avd),
			})
		}
	}
	return devices, nil
}

func androidSDKHome() string {
	return androidsdk.Home()
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func normKey(value string) string {
	return nonAlphaNum.ReplaceAllString(strings.ToLower(value), "")
}

var (
	iosRuntimeVersion = regexp.MustCompile(`iOS[- ](\d+(?:\.\d+)?)`)
	nonAlphaNum       = regexp.MustCompile(`[^a-z0-9]+`)
	nonDigits         = regexp.MustCompile(`[^0-9]`)
	watchOSPrefix     = regexp.MustCompile(`(?i)^watch\s*os`)
	ioPlatformUUID    = regexp.MustCompile(`"IOPlatformUUID"\s*=\s*"([^"]+)"`)
)
