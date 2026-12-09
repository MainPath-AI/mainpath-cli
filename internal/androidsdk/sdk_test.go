package androidsdk

import (
	"os"
	"path/filepath"
	"testing"
)

func TestHomePrefersAndroidHomeEnv(t *testing.T) {
	t.Setenv("ANDROID_HOME", t.TempDir())
	t.Setenv("ANDROID_SDK_ROOT", "")
	t.Setenv("LOCALAPPDATA", "")

	if got := Home(); got != os.Getenv("ANDROID_HOME") {
		t.Fatalf("Home() = %q, want ANDROID_HOME", got)
	}
}

func TestHomeWindowsLocalAppDataFallback(t *testing.T) {
	sdkDir := filepath.Join(t.TempDir(), "Android", "Sdk")
	if err := os.MkdirAll(sdkDir, 0o755); err != nil {
		t.Fatal(err)
	}

	t.Setenv("OS", "Windows_NT")
	t.Setenv("ANDROID_HOME", "")
	t.Setenv("ANDROID_SDK_ROOT", "")
	t.Setenv("LOCALAPPDATA", filepath.Dir(filepath.Dir(sdkDir)))
	t.Setenv("HOME", t.TempDir())

	if got := Home(); got != sdkDir {
		t.Fatalf("Home() = %q, want %q", got, sdkDir)
	}
}

func TestPathPrefixesIncludePlatformTools(t *testing.T) {
	sdkDir := t.TempDir()
	t.Setenv("ANDROID_HOME", sdkDir)
	t.Setenv("ANDROID_SDK_ROOT", "")

	prefixes := PathPrefixes()
	if len(prefixes) == 0 {
		t.Fatal("expected path prefixes")
	}
	if prefixes[1] != filepath.Join(sdkDir, "platform-tools") {
		t.Fatalf("platform-tools prefix = %q", prefixes[1])
	}
}

func TestConfigureEnvSetsAndroidHome(t *testing.T) {
	sdkDir := t.TempDir()
	t.Setenv("ANDROID_HOME", sdkDir)
	t.Setenv("ANDROID_SDK_ROOT", "")

	if got := ConfigureEnv(); got != sdkDir {
		t.Fatalf("ConfigureEnv() = %q, want %q", got, sdkDir)
	}
	if os.Getenv("ANDROID_HOME") != sdkDir {
		t.Fatalf("ANDROID_HOME = %q", os.Getenv("ANDROID_HOME"))
	}
	if os.Getenv("ANDROID_SDK_ROOT") != sdkDir {
		t.Fatalf("ANDROID_SDK_ROOT = %q", os.Getenv("ANDROID_SDK_ROOT"))
	}
}
