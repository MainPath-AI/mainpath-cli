package runlocal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDiscoverIOSProjectWetterAppLayout(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..", "..", "..", "janik-sokoll", "wetter-app", "ios")
	if _, err := os.Stat(root); err != nil {
		t.Skip("wetter-app ios repo not available")
	}
	project, err := discoverIOSProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if project.Scheme != "WetterGuard" {
		t.Fatalf("scheme = %q, want WetterGuard", project.Scheme)
	}
	if project.Project == "" && project.Workspace == "" {
		t.Fatal("expected xcode project or workspace")
	}
}

func TestDiscoverAndroidProjectWetterAppLayout(t *testing.T) {
	root := filepath.Join("..", "..", "..", "..", "..", "..", "..", "janik-sokoll", "wetter-app", "android")
	if _, err := os.Stat(root); err != nil {
		t.Skip("wetter-app android repo not available")
	}
	project, err := discoverAndroidProject(root)
	if err != nil {
		t.Fatal(err)
	}
	if project.ApplicationID != "de.janiksokoll.wetter_app" {
		t.Fatalf("applicationID = %q", project.ApplicationID)
	}
	if project.LaunchActivity != ".MainActivity" {
		t.Fatalf("launch activity = %q", project.LaunchActivity)
	}
}

func TestFormatAndroidLaunchComponent(t *testing.T) {
	got := formatAndroidLaunchComponent("de.example.app", "de.example.app", ".MainActivity")
	want := "de.example.app/de.example.app.MainActivity"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	got = formatAndroidLaunchComponent("de.example.whitelabel_app", "de.example.app", ".MainActivity")
	want = "de.example.whitelabel_app/de.example.app.MainActivity"
	if got != want {
		t.Fatalf("whitelabel launch = %q, want %q", got, want)
	}
}

func TestNativeDefaultTarget(t *testing.T) {
	if got := nativeDefaultTarget("native-ios"); got != "ios-simulator" {
		t.Fatalf("got %q", got)
	}
	if got := nativeDefaultTarget("native-android"); got != "android-emulator" {
		t.Fatalf("got %q", got)
	}
	if got := nativeDefaultTarget("native-macos"); got != "macos" {
		t.Fatalf("got %q", got)
	}
	if got := nativeDefaultTarget("native-windows"); got != "windows" {
		t.Fatalf("got %q", got)
	}
}

func TestAndroidDebugAPKPath(t *testing.T) {
	got := androidDebugAPKPath("/tmp/app", ":app")
	want := filepath.Join("/tmp/app", "app", "build", "outputs", "apk", "debug", "app-debug.apk")
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestGradleCommandArgsSetsSerial(t *testing.T) {
	args, env := gradleCommandArgs("emulator-5556", []string{":app:assembleDebug"})
	if len(args) < 2 || args[0] != "-Pandroid.injected.device.serial=emulator-5556" {
		t.Fatalf("args = %#v", args)
	}
	if len(env) != 1 || env[0] != "ANDROID_SERIAL=emulator-5556" {
		t.Fatalf("env = %#v", env)
	}
}

func TestAndroidLogcatArgs(t *testing.T) {
	got := androidLogcatArgs("emulator-5556", "de.example.app", "1234")
	want := []string{"-s", "emulator-5556", "logcat", "-v", "color", "--pid", "1234"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("pid filter: got %#v want %#v", got, want)
	}

	got = androidLogcatArgs("emulator-5556", "de.example.app", "")
	if got[len(got)-2] != "--regex" || got[len(got)-1] != "de.example.app" {
		t.Fatalf("regex fallback: %#v", got)
	}
}

func TestFirstPID(t *testing.T) {
	if got := firstPID("  89035\n"); got != "89035" {
		t.Fatalf("got %q", got)
	}
	if got := firstPID("123 456"); got != "123" {
		t.Fatalf("got %q", got)
	}
	if got := firstPID("not-a-pid"); got != "" {
		t.Fatalf("got %q", got)
	}
}

func TestIOSSimulatorLogPredicate(t *testing.T) {
	got := iosSimulatorLogPredicate("OpnvLive", "de.mcdev.kvbfahrplan")
	if !strings.Contains(got, `process == "OpnvLive"`) {
		t.Fatalf("missing process match: %s", got)
	}
	if !strings.Contains(got, `subsystem CONTAINS "de.mcdev.kvbfahrplan"`) {
		t.Fatalf("missing bundle id: %s", got)
	}
}
