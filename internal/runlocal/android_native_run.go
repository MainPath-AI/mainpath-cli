package runlocal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"github.com/MainPath-AI/mainpath-cli/internal/androidsdk"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func runNativeAndroid(ctx context.Context, rctx *repo.Context, opts Options) error {
	args := opts.Args
	target := mobile.NormalizeTarget(args.Target)
	if target == "" {
		target = nativeDefaultTarget(rctx.Config.TechStack)
	}
	args.Target = target

	project, err := discoverAndroidProject(rctx.Root)
	if err != nil {
		return err
	}

	if androidsdk.ConfigureEnv() == "" {
		return fmt.Errorf("android SDK not found (set ANDROID_HOME or install the SDK under ~/Library/Android/sdk)")
	}

	serial, err := prepareNativeAndroidDevice(rctx.Root, args)
	if err != nil {
		return err
	}

	gradlew := gradleWrapperPath(project.Dir)
	if _, err := os.Stat(gradlew); err != nil {
		return fmt.Errorf("gradlew not found in %s", project.Dir)
	}

	output.Info("Building debug APK...")
	if err := runGradle(ctx, gradlew, project.Dir, serial, []string{project.GradleModule + ":assembleDebug"}); err != nil {
		return err
	}

	apkPath, err := findAndroidDebugAPK(project.Dir, project.GradleModule)
	if err != nil {
		return err
	}

	output.Info("Installing %s on %s...", project.ApplicationID, serial)
	if err := executil.RunInteractive(ctx, "adb", []string{"-s", serial, "install", "-r", "-t", "-d", apkPath}, executil.Options{}); err != nil {
		return err
	}

	component := formatAndroidLaunchComponent(project.ApplicationID, project.Namespace, project.LaunchActivity)
	output.Info("Launching %s...", component)
	if err := executil.RunInteractive(ctx, "adb", []string{"-s", serial, "shell", "am", "start", "-n", component}, executil.Options{}); err != nil {
		return err
	}

	return streamAndroidLogcat(ctx, serial, project.ApplicationID)
}

func formatAndroidLaunchComponent(applicationID, namespace, activity string) string {
	if strings.Contains(activity, "/") {
		return activity
	}
	className := strings.TrimSpace(activity)
	ns := strings.TrimSpace(namespace)
	if ns == "" {
		ns = applicationID
	}
	switch {
	case strings.HasPrefix(className, "."):
		className = ns + className
	case !strings.Contains(className, "."):
		className = ns + "." + className
	}
	return applicationID + "/" + className
}

func prepareNativeAndroidDevice(repoRoot string, args mobile.RunArgs) (string, error) {
	target := mobile.NormalizeTarget(args.Target)
	deviceID := mobileDeviceID(args)

	switch target {
	case "android-emulator":
		name, err := mobile.PrepareAndroidEmulator(repoRoot, args.OS, args.Model, deviceID)
		if err != nil {
			return "", err
		}
		return mobile.ResolveADBSerial(repoRoot, name)
	case "android-device":
		if deviceID == "" {
			return "", fmt.Errorf("device id is required for android-device (e.g. mp run-local android-device <serial>)")
		}
		serial, err := mobile.PrepareDevice(repoRoot, target, deviceID)
		if err != nil {
			return "", err
		}
		return mobile.ResolveADBSerial(repoRoot, serial)
	default:
		return "", fmt.Errorf("unsupported android run target %q", target)
	}
}

func runGradle(ctx context.Context, gradlew, dir, serial string, args []string) error {
	if err := os.Chmod(gradlew, 0o755); err != nil && !os.IsNotExist(err) {
		return err
	}
	gradleArgs, env := gradleCommandArgs(serial, args)
	return executil.RunInteractive(ctx, gradlew, gradleArgs, executil.Options{Dir: dir, Env: env})
}

func gradleCommandArgs(serial string, tasks []string) (args []string, env []string) {
	args = append([]string{"--no-daemon"}, tasks...)
	if serial == "" {
		return args, nil
	}
	args = append([]string{"-Pandroid.injected.device.serial=" + serial}, args...)
	return args, []string{"ANDROID_SERIAL=" + serial}
}

func findAndroidDebugAPK(androidDir, gradleModule string) (string, error) {
	primary := androidDebugAPKPath(androidDir, gradleModule)
	if _, err := os.Stat(primary); err == nil {
		return primary, nil
	}
	matches, _ := filepath.Glob(filepath.Join(filepath.Dir(primary), "*.apk"))
	for _, match := range matches {
		name := strings.ToLower(filepath.Base(match))
		if strings.Contains(name, "unsigned") {
			continue
		}
		return match, nil
	}
	if len(matches) > 0 {
		return matches[0], nil
	}
	return "", fmt.Errorf("debug APK not found at %s", primary)
}

func androidDebugAPKPath(androidDir, gradleModule string) string {
	module := strings.TrimPrefix(gradleModule, ":")
	module = strings.ReplaceAll(module, ":", string(filepath.Separator))
	return filepath.Join(androidDir, module, "build", "outputs", "apk", "debug", "app-debug.apk")
}

func streamAndroidLogcat(ctx context.Context, serial, applicationID string) error {
	_, _ = executil.RunCapture("", "adb", "-s", serial, "logcat", "-c")
	pid, err := waitAndroidPID(serial, applicationID, 8*time.Second)
	if err != nil {
		output.Warn("Could not resolve pid for %s — filtering logcat by package id.", applicationID)
		output.Info("Streaming logcat for %s (Ctrl+C to stop)...", applicationID)
	} else {
		output.Info("Streaming logcat for %s (pid %s, Ctrl+C to stop)...", applicationID, pid)
	}
	return executil.RunInteractive(ctx, "adb", androidLogcatArgs(serial, applicationID, pid), executil.Options{})
}

func androidLogcatArgs(serial, applicationID, pid string) []string {
	args := []string{"-s", serial, "logcat", "-v", "color"}
	if pid != "" {
		return append(args, "--pid", pid)
	}
	if applicationID != "" {
		return append(args, "--regex", applicationID)
	}
	return args
}

func waitAndroidPID(serial, applicationID string, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	for {
		for _, extra := range [][]string{
			{"pidof", "-s", applicationID},
			{"pidof", applicationID},
		} {
			args := append([]string{"-s", serial, "shell"}, extra...)
			out, err := executil.RunCapture("", "adb", args...)
			if pid := firstPID(out); err == nil && pid != "" {
				return pid, nil
			}
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("process %s not running on %s", applicationID, serial)
		}
		time.Sleep(200 * time.Millisecond)
	}
}

func firstPID(out string) string {
	for _, field := range strings.Fields(out) {
		if field == "" {
			continue
		}
		ok := true
		for _, r := range field {
			if !unicode.IsDigit(r) {
				ok = false
				break
			}
		}
		if ok {
			return field
		}
	}
	return ""
}
