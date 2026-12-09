package runlocal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func runNativeIOS(ctx context.Context, rctx *repo.Context, opts Options) error {
	if !platform.IsMacOS() {
		return fmt.Errorf("native iOS development requires macOS with Xcode")
	}

	args := opts.Args
	target := mobile.NormalizeTarget(args.Target)
	if target == "" {
		target = nativeDefaultTarget(rctx.Config.TechStack)
	}
	args.Target = target

	device, err := mobile.PrepareDevice(rctx.Root, target, mobileDeviceID(args))
	if err != nil {
		return err
	}

	project, err := discoverIOSProject(rctx.Root)
	if err != nil {
		return err
	}

	if err := ensureIOSPods(project.Dir); err != nil {
		return err
	}

	derivedData := filepath.Join(os.TempDir(), "ap-native-ios", project.Scheme)
	productSubdir := iosBuildProductSubdir(target)
	appPath := filepath.Join(derivedData, "Build", "Products", productSubdir, project.Scheme+".app")

	output.Info("Building %s for %s (device %s)...", project.Scheme, target, device)
	if err := buildNativeIOS(ctx, project, target, device, derivedData); err != nil {
		return err
	}
	if _, err := os.Stat(appPath); err != nil {
		return fmt.Errorf("built app not found at %s", appPath)
	}

	bundleID, err := readIOSBundleIdentifier(appPath)
	if err != nil {
		return err
	}

	if target == "ios-simulator" {
		output.Info("Installing %s on simulator %s...", project.Scheme, device)
		if err := executil.RunInteractive(ctx, "xcrun", []string{"simctl", "install", device, appPath}, executil.Options{}); err != nil {
			return err
		}
		_, _ = executil.RunCapture("", "xcrun", "simctl", "terminate", device, bundleID)
		output.Info("Launching %s (%s)...", project.Scheme, bundleID)
		if err := executil.RunInteractive(ctx, "xcrun", []string{"simctl", "launch", device, bundleID}, executil.Options{}); err != nil {
			return err
		}
		return streamIOSSimulatorLogs(ctx, device, project.Scheme, bundleID)
	}

	output.Info("Installing %s on device %s...", project.Scheme, device)
	if err := executil.RunInteractive(ctx, "xcrun", []string{"devicectl", "device", "install", "app", "--device", device, appPath}, executil.Options{}); err != nil {
		return fmt.Errorf("install on device (requires Xcode 15+ devicectl): %w", err)
	}
	output.Info("Launching %s (%s) on device %s...", project.Scheme, bundleID, device)
	output.Info("Streaming logs (Ctrl+C to stop)...")
	return executil.RunInteractive(ctx, "xcrun", []string{"devicectl", "device", "process", "launch", "--console", "--device", device, bundleID}, executil.Options{})
}

func streamIOSSimulatorLogs(ctx context.Context, device, scheme, bundleID string) error {
	output.Info("Streaming logs (Ctrl+C to stop)...")
	return executil.RunInteractive(ctx, "xcrun", []string{
		"simctl", "spawn", device, "log", "stream",
		"--level", "debug",
		"--style", "compact",
		"--predicate", iosSimulatorLogPredicate(scheme, bundleID),
	}, executil.Options{})
}

func iosSimulatorLogPredicate(scheme, bundleID string) string {
	var parts []string
	if scheme != "" {
		parts = append(parts, fmt.Sprintf("process == %q", scheme))
		parts = append(parts, fmt.Sprintf("processImagePath CONTAINS %q", scheme))
	}
	if bundleID != "" && bundleID != scheme {
		parts = append(parts, fmt.Sprintf("subsystem CONTAINS %q", bundleID))
	}
	if len(parts) == 0 {
		return "eventType == logEvent"
	}
	return strings.Join(parts, " OR ")
}

func mobileDeviceID(args mobile.RunArgs) string {
	if args.HardwareID != "" {
		return args.HardwareID
	}
	if args.OS != "" || args.Model != "" {
		return strings.TrimSpace(args.OS + "|" + args.Model)
	}
	return ""
}

func ensureIOSPods(iosDir string) error {
	podfile := filepath.Join(iosDir, "Podfile")
	if _, err := os.Stat(podfile); err != nil {
		return nil
	}
	if !executil.CommandExists("pod") {
		output.Warn("Podfile found but CocoaPods (pod) is not installed — skipping pod install")
		return nil
	}
	output.Info("Running pod install...")
	return executil.RunInteractive(context.Background(), "pod", []string{"install"}, executil.Options{Dir: iosDir})
}

func buildNativeIOS(ctx context.Context, project iosProject, target, device, derivedData string) error {
	buildArgs := []string{
		"-scheme", project.Scheme,
		"-configuration", "Debug",
		"-destination", "id=" + device,
		"-derivedDataPath", derivedData,
		"build",
	}
	if target == "ios-device" {
		buildArgs = append(buildArgs, "-allowProvisioningUpdates")
	}
	if project.Workspace != "" {
		buildArgs = append([]string{"-workspace", project.Workspace}, buildArgs...)
	} else {
		buildArgs = append([]string{"-project", project.Project}, buildArgs...)
	}
	return executil.RunInteractive(ctx, "xcodebuild", buildArgs, executil.Options{Dir: project.Dir})
}

func readIOSBundleIdentifier(appPath string) (string, error) {
	out, err := executil.RunCapture("", "/usr/libexec/PlistBuddy", "-c", "Print CFBundleIdentifier", filepath.Join(appPath, "Info.plist"))
	if err != nil {
		return "", fmt.Errorf("read bundle identifier: %w", err)
	}
	bundleID := strings.TrimSpace(out)
	if bundleID == "" {
		return "", fmt.Errorf("empty bundle identifier in %s", appPath)
	}
	return bundleID, nil
}
