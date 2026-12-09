package mobile

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

var iosVariantSuffixes = []string{"promax", "pro", "plus", "max", "mini"}

type iosSimulatorDevice struct {
	Name                 string `json:"name"`
	UDID                 string `json:"udid"`
	IsAvailable          bool   `json:"isAvailable"`
	DeviceTypeIdentifier string `json:"deviceTypeIdentifier"`
}

type iosSimulatorMatch struct {
	runtime string
	name    string
	udid    string
	device  iosSimulatorDevice
}

type iosRuntime struct {
	Name        string `json:"name"`
	Identifier  string `json:"identifier"`
	Version     string `json:"version"`
	IsAvailable bool   `json:"isAvailable"`
}

func iosNormKey(value string) string {
	re := regexp.MustCompile(`[^a-z0-9]+`)
	return re.ReplaceAllString(strings.ToLower(value), "")
}

func iosModelMatchesKey(modelKey, deviceKey string) bool {
	if modelKey == "" {
		return true
	}
	if modelKey == deviceKey {
		return true
	}
	idx := strings.Index(deviceKey, modelKey)
	if idx < 0 {
		return false
	}
	rest := deviceKey[idx+len(modelKey):]
	if rest == "" {
		return true
	}
	for _, suffix := range iosVariantSuffixes {
		if strings.HasPrefix(rest, suffix) && !strings.HasSuffix(modelKey, suffix) {
			return false
		}
	}
	return true
}

func iosRuntimeDigits(runtime string) string {
	m := regexp.MustCompile(`(\d+(?:\.\d+)?)`).FindStringSubmatch(runtime)
	if len(m) < 2 {
		return ""
	}
	return strings.ReplaceAll(m[1], ".", "")
}

func iosOSKeyDigits(osKey string) string {
	return regexp.MustCompile(`[^0-9]`).ReplaceAllString(osKey, "")
}

func iosSimulatorMatchScore(osKey, modelKey, runtime, name string, device iosSimulatorDevice) int {
	runtimeKey := iosNormKey(runtime)
	nameKey := iosNormKey(name)
	dtKey := iosNormKey(device.DeviceTypeIdentifier)
	score := 0

	nameMatch := modelKey != "" && iosModelMatchesKey(modelKey, nameKey)
	dtMatch := modelKey != "" && iosModelMatchesKey(modelKey, dtKey)
	switch {
	case modelKey != "" && modelKey == nameKey:
		score += 200
	case nameMatch:
		score += 150
		if len(nameKey) > len(modelKey) {
			score -= 40
		}
	case dtMatch:
		score += 60
	}

	if strings.HasPrefix(nameKey, "ap") {
		score += 30
	}

	osDigits := iosOSKeyDigits(osKey)
	if osDigits != "" && strings.Contains(runtimeKey, osDigits) {
		score += 80
	}
	if m := regexp.MustCompile(`(\d+(?:\.\d+)?)`).FindStringSubmatch(runtime); len(m) > 1 {
		if v, err := strconv.ParseFloat(m[1], 64); err == nil {
			score += int(v * 10)
		}
	}
	return score
}

func listAvailableIOSSimulators() (map[string][]iosSimulatorDevice, error) {
	out, err := executil.RunCapture("", "xcrun", "simctl", "list", "devices", "available", "-j")
	if err != nil {
		return nil, err
	}
	var data struct {
		Devices map[string][]iosSimulatorDevice `json:"devices"`
	}
	if err := json.Unmarshal([]byte(out), &data); err != nil {
		return nil, err
	}
	return data.Devices, nil
}

func matchIOSSimulatorUDID(osKey, modelKey string) (string, error) {
	osKey = iosNormKey(osKey)
	modelKey = iosNormKey(modelKey)

	devicesByRuntime, err := listAvailableIOSSimulators()
	if err != nil {
		return "", fmt.Errorf("could not list iOS simulators: %w", err)
	}

	var matches []iosSimulatorMatch
	for runtime, devices := range devicesByRuntime {
		if !strings.Contains(strings.ToLower(runtime), "ios") {
			continue
		}
		runtimeKey := iosNormKey(runtime)
		runtimeVer := iosRuntimeDigits(runtime)
		if osKey != "" {
			osDigits := iosOSKeyDigits(osKey)
			if osDigits != "" && !strings.Contains(runtimeKey, osDigits) && !strings.Contains(runtimeVer, osDigits) {
				continue
			}
		}
		for _, device := range devices {
			if !device.IsAvailable || strings.TrimSpace(device.UDID) == "" {
				continue
			}
			nameKey := iosNormKey(device.Name)
			dtKey := iosNormKey(device.DeviceTypeIdentifier)
			if modelKey != "" && !iosModelMatchesKey(modelKey, nameKey) && !iosModelMatchesKey(modelKey, dtKey) {
				continue
			}
			matches = append(matches, iosSimulatorMatch{
				runtime: runtime,
				name:    device.Name,
				udid:    device.UDID,
				device:  device,
			})
		}
	}

	if len(matches) == 0 {
		msg := "no matching iOS simulator found"
		if osKey != "" {
			msg += fmt.Sprintf(" (--os %s)", osKey)
		}
		if modelKey != "" {
			msg += fmt.Sprintf(" (--model %s)", modelKey)
		}
		msg += "; run `mp devices list --platform ios` to see available devices"
		return "", fmt.Errorf("%s", msg)
	}

	sort.SliceStable(matches, func(i, j int) bool {
		scoreI := iosSimulatorMatchScore(osKey, modelKey, matches[i].runtime, matches[i].name, matches[i].device)
		scoreJ := iosSimulatorMatchScore(osKey, modelKey, matches[j].runtime, matches[j].name, matches[j].device)
		if scoreI != scoreJ {
			return scoreI > scoreJ
		}
		if matches[i].runtime != matches[j].runtime {
			return matches[i].runtime < matches[j].runtime
		}
		return matches[i].name < matches[j].name
	})

	return matches[0].udid, nil
}

func listAvailableIOSRuntimes() ([]iosRuntime, error) {
	rtOut, err := executil.RunCapture("", "xcrun", "simctl", "list", "runtimes", "-j")
	if err != nil {
		return nil, err
	}
	var rtData struct {
		Runtimes []iosRuntime `json:"runtimes"`
	}
	if err := json.Unmarshal([]byte(rtOut), &rtData); err != nil {
		return nil, err
	}
	var runtimes []iosRuntime
	for _, item := range rtData.Runtimes {
		if !item.IsAvailable {
			continue
		}
		if !strings.Contains(strings.ToLower(item.Name), "ios") {
			continue
		}
		runtimes = append(runtimes, item)
	}
	return runtimes, nil
}

func ensureIOSSimulatorRuntimeAvailable() error {
	runtimes, err := listAvailableIOSRuntimes()
	if err != nil {
		return err
	}
	if len(runtimes) > 0 {
		return nil
	}

	output.Info("No iOS simulator runtime installed; downloading via xcodebuild -downloadPlatform iOS...")
	if _, err := executil.RunCapture("", "xcodebuild", "-downloadPlatform", "iOS"); err != nil {
		return fmt.Errorf("no iOS simulator runtime available (xcodebuild -downloadPlatform iOS failed: %w)", err)
	}

	runtimes, err = listAvailableIOSRuntimes()
	if err != nil {
		return err
	}
	if len(runtimes) == 0 {
		return fmt.Errorf("no iOS simulator runtime available after xcodebuild -downloadPlatform iOS")
	}
	output.Info("iOS simulator runtime ready")
	return nil
}

func createIOSSimulatorForOSModel(osKey, modelKey string) (string, error) {
	osKey = iosNormKey(osKey)
	modelKey = iosNormKey(modelKey)

	if err := ensureIOSSimulatorRuntimeAvailable(); err != nil {
		return "", err
	}

	type deviceType struct {
		Name       string `json:"name"`
		Identifier string `json:"identifier"`
	}

	dtOut, err := executil.RunCapture("", "xcrun", "simctl", "list", "devicetypes", "-j")
	if err != nil {
		return "", err
	}

	var dtData struct {
		DeviceTypes []deviceType `json:"devicetypes"`
	}
	if err := json.Unmarshal([]byte(dtOut), &dtData); err != nil {
		return "", err
	}

	osDigits := iosOSKeyDigits(osKey)
	runtimes, err := listAvailableIOSRuntimes()
	if err != nil {
		return "", err
	}
	if len(runtimes) == 0 {
		return "", fmt.Errorf("no iOS simulator runtime available")
	}

	sort.SliceStable(runtimes, func(i, j int) bool {
		return iosRuntimePickScore(osDigits, runtimes[i]) > iosRuntimePickScore(osDigits, runtimes[j])
	})
	runtimeID := strings.TrimSpace(runtimes[0].Identifier)
	if runtimeID == "" {
		return "", fmt.Errorf("no iOS simulator runtime available")
	}

	deviceTypeID := ""
	deviceLabel := ""
	bestScore := -1
	for _, item := range dtData.DeviceTypes {
		candidate := strings.TrimSpace(item.Identifier)
		if candidate == "" {
			continue
		}
		key := iosNormKey(item.Name) + iosNormKey(candidate)
		if modelKey != "" && !iosModelMatchesKey(modelKey, key) {
			continue
		}
		score := iosDeviceTypePickScore(modelKey, item.Name, candidate)
		if score > bestScore {
			bestScore = score
			deviceTypeID = candidate
			deviceLabel = strings.TrimSpace(item.Name)
		}
	}
	if deviceTypeID == "" {
		return "", fmt.Errorf("no matching iOS device type for --model %s", modelKey)
	}

	simName := strings.TrimSpace(fmt.Sprintf("AP: %s", deviceLabel))
	if simName == "AP:" {
		simName = "AP: Simulator"
	}
	output.Info("Creating iOS simulator %q...", simName)
	udid, err := executil.RunCapture("", "xcrun", "simctl", "create", simName, deviceTypeID, runtimeID)
	if err != nil {
		return "", err
	}
	udid = strings.TrimSpace(udid)
	if udid == "" {
		return "", fmt.Errorf("simctl create did not return a UDID")
	}
	output.Info("Created iOS simulator %q (%s)", simName, udid)
	return udid, nil
}

func iosRuntimePickScore(osDigits string, item iosRuntime) int {
	key := iosNormKey(item.Name) + iosNormKey(item.Version)
	verDigits := regexp.MustCompile(`[^0-9]`).ReplaceAllString(item.Version, "")
	score := 0
	if osDigits != "" && strings.Contains(key, osDigits) {
		score += 100
	}
	if osDigits != "" && strings.Contains(verDigits, osDigits) {
		score += 80
	}
	if v, err := strconv.ParseFloat(item.Version, 64); err == nil {
		score += int(v * 10)
	}
	return score
}

func iosDeviceTypePickScore(modelKey, name, identifier string) int {
	key := iosNormKey(name) + iosNormKey(identifier)
	score := 0
	if modelKey != "" && iosModelMatchesKey(modelKey, key) {
		score += 100
	}
	if modelKey != "" && strings.Contains(modelKey, "iphone") && strings.Contains(key, "iphone") {
		score += 20
	}
	if modelKey != "" && strings.Contains(modelKey, "ipad") && strings.Contains(key, "ipad") {
		score += 20
	}
	if strings.Contains(key, "iphone") {
		score += 5
	}
	return score
}

func ensureIOSSimulatorUDID(osKey, modelKey string) (string, error) {
	if udid, err := matchIOSSimulatorUDID(osKey, modelKey); err == nil {
		return udid, nil
	} else if osKey == "" && modelKey == "" {
		return "", err
	}
	detail := osKey
	if modelKey != "" {
		if detail != "" {
			detail += ", "
		}
		detail += modelKey
	}
	output.Info("No matching iOS simulator found; creating one (%s)...", detail)
	return createIOSSimulatorForOSModel(osKey, modelKey)
}

func isSimulatorBooted(udid string) (bool, error) {
	out, err := executil.RunCapture("", "xcrun", "simctl", "list", "devices", "booted", "-j")
	if err != nil {
		return false, err
	}
	var data struct {
		Devices map[string][]iosSimulatorDevice `json:"devices"`
	}
	if err := json.Unmarshal([]byte(out), &data); err != nil {
		return false, err
	}
	for _, devices := range data.Devices {
		for _, device := range devices {
			if device.UDID == udid {
				return true, nil
			}
		}
	}
	return false, nil
}

func bootIOSSimulator(udid string) error {
	booted, err := isSimulatorBooted(udid)
	if err != nil {
		return err
	}
	if booted {
		output.Info("iOS simulator already running")
	} else {
		output.Info("Booting iOS simulator...")
		if _, err := executil.RunCapture("", "xcrun", "simctl", "boot", udid); err != nil {
			// Already booted is fine — another process may have raced us.
			if !strings.Contains(strings.ToLower(err.Error()), "current state: booted") {
				return err
			}
		}
		_, _ = executil.RunCapture("", "xcrun", "simctl", "bootstatus", udid, "-b")
		output.Info("iOS simulator is ready")
	}
	// Always ensure Simulator.app is open for preview/streaming. Do not use
	// RunInteractive here — it os.Exit()s on failure and kills mp run-local.
	if err := openIOSSimulatorApp(); err != nil {
		output.Warn("%s", err.Error())
	}
	_, _ = executil.RunCapture("", "defaults", "write", "com.apple.iphonesimulator", "CurrentDeviceUDID", udid)
	return nil
}

// openIOSSimulatorApp launches Simulator.app without using RunInteractive.
// RunInteractive calls os.Exit on non-zero status, and `open -a Simulator`
// fails on some Tart/Xcode images where LaunchServices has no app name mapping.
func openIOSSimulatorApp() error {
	var candidates []string
	if out, err := executil.RunCapture("", "xcode-select", "-p"); err == nil {
		if dev := strings.TrimSpace(out); dev != "" {
			candidates = append(candidates, filepath.Join(dev, "Applications", "Simulator.app"))
		}
	}
	candidates = append(candidates,
		"/Applications/Xcode.app/Contents/Developer/Applications/Simulator.app",
		"/Applications/Simulator.app",
	)
	for _, app := range candidates {
		info, err := os.Stat(app)
		if err != nil || !info.IsDir() {
			continue
		}
		if _, err := executil.RunCapture("", "open", app); err == nil {
			return nil
		}
	}
	if _, err := executil.RunCapture("", "open", "-a", "Simulator"); err != nil {
		return fmt.Errorf("could not open Simulator.app (tried Xcode developer path and -a Simulator): %w", err)
	}
	return nil
}
