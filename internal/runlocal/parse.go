package runlocal

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
)

var uuidPattern = regexp.MustCompile(`(?i)^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

var appRunTargets = map[string]struct{}{
	"chrome":           {},
	"ios-simulator":    {},
	"android-emulator": {},
	"ios-device":       {},
	"android-device":   {},
	"macos":            {},
	"windows":          {},
	"linux":            {},
}

var targetsRequiringDevice = map[string]struct{}{
	"ios-simulator":    {},
	"android-emulator": {},
	"ios-device":       {},
	"android-device":   {},
}

func ParseRunLocalArgs(cfg *config.RunLocal, args []string) (mobile.RunArgs, error) {
	if len(args) > 2 {
		return mobile.RunArgs{}, fmt.Errorf("too many arguments (expected at most 2 positional args)")
	}

	runArgs := mobile.RunArgs{}
	if len(args) == 0 {
		if cfg.Category == "apps" {
			if IsNativeAppStack(cfg.TechStack) {
				runArgs.Target = nativeDefaultTarget(cfg.TechStack)
				return runArgs, nil
			}
			runArgs.Target = "chrome"
			return runArgs, nil
		}
		return runArgs, nil
	}

	if cfg.Category != "apps" {
		return mobile.RunArgs{}, fmt.Errorf("run target %q is only available for app repositories; use mp run-local without arguments", args[0])
	}

	rawTarget := strings.TrimSpace(args[0])
	if err := rejectInvalidRunTarget(rawTarget); err != nil {
		return mobile.RunArgs{}, err
	}

	target := mobile.NormalizeTarget(rawTarget)
	if _, ok := appRunTargets[target]; !ok {
		return mobile.RunArgs{}, fmt.Errorf("unknown run target %q", rawTarget)
	}

	if len(args) == 1 {
		if err := validateAppTarget(cfg, target); err != nil {
			return mobile.RunArgs{}, err
		}
		if _, needsDevice := targetsRequiringDevice[target]; needsDevice {
			return mobile.RunArgs{}, fmt.Errorf("%s requires a device argument; run mp devices list to see available devices", target)
		}
		runArgs.Target = target
		return runArgs, nil
	}

	device := strings.TrimSpace(args[1])
	if device == "" {
		return mobile.RunArgs{}, fmt.Errorf("device id is required for %s", target)
	}

	switch target {
	case "ios-device", "android-device":
		runArgs.Target = target
		runArgs.HardwareID = device
	case "ios-simulator":
		runArgs.Target = target
		if err := parseIOSSimulatorName(device, &runArgs); err != nil {
			return mobile.RunArgs{}, err
		}
	case "android-emulator":
		runArgs.Target = target
		if err := parseAndroidEmulatorName(device, &runArgs); err != nil {
			return mobile.RunArgs{}, err
		}
	default:
		return mobile.RunArgs{}, fmt.Errorf("%s does not accept a device argument", target)
	}

	return runArgs, validateAppTarget(cfg, target)
}

func rejectInvalidRunTarget(raw string) error {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "ios", "iphone":
		return fmt.Errorf(
			"%q is not a valid run target; use ios-simulator <device> or ios-device <device-id>",
			raw,
		)
	default:
		return nil
	}
}

func validateAppTarget(cfg *config.RunLocal, target string) error {
	allowed := nativeAllowedTargets(cfg.TechStack)
	if len(allowed) > 0 {
		for _, candidate := range allowed {
			if mobile.NormalizeTarget(candidate) == target {
				return nil
			}
		}
		return fmt.Errorf(
			"run target %q is not available for this repository (available: %s)",
			target,
			strings.Join(allowed, ", "),
		)
	}
	if cfg.Mobile == nil || len(cfg.Mobile.Targets) == 0 {
		return nil
	}
	for _, allowed := range cfg.Mobile.Targets {
		if mobile.NormalizeTarget(allowed) == target {
			return nil
		}
	}
	return fmt.Errorf(
		"run target %q is not available for this repository (available: %s)",
		target,
		strings.Join(cfg.Mobile.Targets, ", "),
	)
}

func parseIOSSimulatorName(name string, args *mobile.RunArgs) error {
	if strings.Contains(name, "|") {
		parts := strings.SplitN(name, "|", 2)
		args.OS = strings.TrimSpace(parts[0])
		args.Model = strings.TrimSpace(parts[1])
		return nil
	}
	if uuidPattern.MatchString(name) {
		args.HardwareID = name
		return nil
	}
	args.Model = name
	return nil
}

func parseAndroidEmulatorName(name string, args *mobile.RunArgs) error {
	if strings.Contains(name, "|") {
		parts := strings.SplitN(name, "|", 2)
		args.OS = strings.TrimSpace(parts[0])
		args.Model = strings.TrimSpace(parts[1])
		return nil
	}
	if strings.HasPrefix(name, "emulator-") {
		args.HardwareID = name
		return nil
	}
	args.Model = name
	return nil
}

func RunLocalUsage(category string, whitelabel bool, techStack string) string {
	lines := []string{
		"Start the local development server for the current repository",
		"",
		"Usage:",
	}
	if category == "apps" {
		if IsNativeAppStack(techStack) {
			switch techStack {
			case "native-ios":
				lines = append(lines,
					"  mp run-local",
					"  mp run-local ios-simulator <simulator>",
					"  mp run-local ios-device <device-id>",
				)
			case "native-android":
				lines = append(lines,
					"  mp run-local",
					"  mp run-local android-emulator <emulator>",
					"  mp run-local android-device <device-id>",
				)
			case "native-macos":
				lines = append(lines,
					"  mp run-local",
					"  mp run-local macos",
				)
			case "native-windows":
				lines = append(lines,
					"  mp run-local",
					"  mp run-local windows",
				)
			}
		} else {
			lines = append(lines,
				"  mp run-local",
				"  mp run-local chrome",
				"  mp run-local macos",
				"  mp run-local windows",
				"  mp run-local linux",
				"  mp run-local ios-device <device-id>",
				"  mp run-local android-device <device-id>",
				"  mp run-local ios-simulator <simulator>",
				"  mp run-local android-emulator <emulator>",
			)
		}
		lines = append(lines,
			"",
			"List devices:",
			"  mp devices list",
			"  mp devices list --platform ios",
			"  mp devices list --platform android",
			"",
			"Simulator/emulator presets use os|model (e.g. ios26|iphone17pro, 35|pixel8).",
			"Physical devices use UDID or serial as device-id.",
		)
	} else {
		lines = append(lines, "  mp run-local")
	}
	lines = append(lines, "", "Flags:")
	lines = append(lines, "  -h, --help               help for run-local")
	lines = append(lines, "      --env string         Environment stage for env/*.env files (default \"local\")")
	if whitelabel {
		lines = append(lines, "  -v, --variation string   Whitelabel variation id")
	}
	return strings.Join(lines, "\n")
}
