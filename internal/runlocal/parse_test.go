package runlocal

import (
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

func TestParseRunLocalArgsNativeIOSDefault(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "native-ios"}
	args, err := ParseRunLocalArgs(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "ios-simulator" {
		t.Fatalf("target = %q, want ios-simulator", args.Target)
	}
}

func TestParseRunLocalArgsNativeMacosDefault(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "native-macos"}
	args, err := ParseRunLocalArgs(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "macos" {
		t.Fatalf("target = %q, want macos", args.Target)
	}
}

func TestParseRunLocalArgsNativeWindowsDefault(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "native-windows"}
	args, err := ParseRunLocalArgs(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "windows" {
		t.Fatalf("target = %q, want windows", args.Target)
	}
}

func TestParseRunLocalArgsNativeMacosRejectsChrome(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "native-macos"}
	_, err := ParseRunLocalArgs(cfg, []string{"chrome"})
	if err == nil {
		t.Fatal("expected error for chrome on native-macos")
	}
}

func TestParseRunLocalArgsNativeRejectsChrome(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "native-ios"}
	_, err := ParseRunLocalArgs(cfg, []string{"chrome"})
	if err == nil {
		t.Fatal("expected error for chrome on native-ios")
	}
}

func TestRunLocalUsageNativeIOS(t *testing.T) {
	usage := RunLocalUsage("apps", false, "native-ios")
	if !strings.Contains(usage, "mp run-local ios-simulator") {
		t.Fatalf("usage = %s", usage)
	}
	if strings.Contains(usage, "mp run-local chrome") {
		t.Fatalf("native ios usage should not mention chrome: %s", usage)
	}
}

func TestParseRunLocalArgsAppsDefaultToChrome(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "flutter"}
	args, err := ParseRunLocalArgs(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "chrome" {
		t.Fatalf("target = %q, want chrome", args.Target)
	}
}

func TestParseRunLocalArgsBackendDefault(t *testing.T) {
	cfg := &config.RunLocal{Category: "backend"}
	args, err := ParseRunLocalArgs(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "" {
		t.Fatalf("target = %q, want empty", args.Target)
	}
}

func TestParseRunLocalArgsBackendRejectsTarget(t *testing.T) {
	cfg := &config.RunLocal{Category: "backend"}
	_, err := ParseRunLocalArgs(cfg, []string{"ios-simulator", "ios26|iphone17pro"})
	if err == nil {
		t.Fatal("expected error for mobile target on backend")
	}
}

func TestParseRunLocalArgsIOSSimulatorPreset(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps"}
	args, err := ParseRunLocalArgs(cfg, []string{"ios-simulator", "ios26|iphone17pro"})
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "ios-simulator" {
		t.Fatalf("target = %q", args.Target)
	}
	if args.OS != "ios26" || args.Model != "iphone17pro" {
		t.Fatalf("os/model = %q/%q", args.OS, args.Model)
	}
}

func TestParseRunLocalArgsAndroidEmulatorPreset(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps"}
	args, err := ParseRunLocalArgs(cfg, []string{"android-emulator", "35|pixel8"})
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "android-emulator" {
		t.Fatalf("target = %q", args.Target)
	}
	if args.OS != "35" || args.Model != "pixel8" {
		t.Fatalf("os/model = %q/%q", args.OS, args.Model)
	}
}

func TestParseRunLocalArgsPhysicalDevice(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps"}
	args, err := ParseRunLocalArgs(cfg, []string{"ios-device", "00008110-001234567890001E"})
	if err != nil {
		t.Fatal(err)
	}
	if args.HardwareID != "00008110-001234567890001E" {
		t.Fatalf("hardwareID = %q", args.HardwareID)
	}
}

func TestParseRunLocalArgsChrome(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps"}
	args, err := ParseRunLocalArgs(cfg, []string{"chrome"})
	if err != nil {
		t.Fatal(err)
	}
	if args.Target != "chrome" {
		t.Fatalf("target = %q, want chrome", args.Target)
	}
}

func TestParseRunLocalArgsDesktopTargets(t *testing.T) {
	cfg := &config.RunLocal{
		Category: "apps",
		Mobile: &config.MobileConfig{
			Targets: []string{"chrome", "macos", "windows", "linux"},
		},
	}
	for _, target := range []string{"macos", "windows", "linux"} {
		args, err := ParseRunLocalArgs(cfg, []string{target})
		if err != nil {
			t.Fatalf("%s: %v", target, err)
		}
		if args.Target != target {
			t.Fatalf("target = %q, want %s", args.Target, target)
		}
	}
}

func TestParseRunLocalArgsRejectsIOSAlias(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps"}
	_, err := ParseRunLocalArgs(cfg, []string{"ios"})
	if err == nil {
		t.Fatal("expected error for bare ios target")
	}
	if !strings.Contains(err.Error(), "not a valid run target") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestParseRunLocalArgsRequiresDeviceForIOSSimulator(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps"}
	_, err := ParseRunLocalArgs(cfg, []string{"ios-simulator"})
	if err == nil {
		t.Fatal("expected error for ios-simulator without device")
	}
	if !strings.Contains(err.Error(), "requires a device argument") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunLocalUsageOmitsDesktopTargetsNote(t *testing.T) {
	usage := RunLocalUsage("apps", false, "flutter")
	if strings.Contains(usage, "Desktop targets") {
		t.Fatalf("usage should not mention desktop targets note: %s", usage)
	}
	if !strings.Contains(usage, "mp devices list") {
		t.Fatalf("usage should mention mp devices list: %s", usage)
	}
}

func TestParseRunLocalArgsRejectsUnavailableTarget(t *testing.T) {
	cfg := &config.RunLocal{
		Category: "apps",
		Mobile: &config.MobileConfig{
			Targets: []string{"chrome", "ios-simulator"},
		},
	}
	_, err := ParseRunLocalArgs(cfg, []string{"macos"})
	if err == nil {
		t.Fatal("expected error for unavailable desktop target")
	}
}
