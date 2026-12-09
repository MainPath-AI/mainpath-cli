package androidsdk

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureSkipsAReadySDK(t *testing.T) {
	sdk := t.TempDir()
	writeReadySDK(t, sdk)
	var ran []string
	err := ensureAt(sdk, hooks{
		javaReady: func() bool { return true },
		installJava: func() error {
			t.Fatal("java install")
			return nil
		},
		installCmdlineTools: func(string) error {
			t.Fatal("cmdline tools")
			return nil
		},
		runInput: func(_, name string, args ...string) error {
			ran = append(ran, name+" "+strings.Join(args, " "))
			return nil
		},
		persist: func(string) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ran) != 0 {
		t.Fatalf("sdkmanager ran: %v", ran)
	}
}

func TestEnsureInstallsMissingPackages(t *testing.T) {
	sdk := t.TempDir()
	manager := filepath.Join(sdk, "cmdline-tools", "latest", "bin", "sdkmanager")
	if err := os.MkdirAll(filepath.Dir(manager), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manager, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	var ran []string
	err := ensureAt(sdk, hooks{
		javaReady:           func() bool { return true },
		installCmdlineTools: func(string) error { t.Fatal("tools already present"); return nil },
		runInput: func(_, name string, args ...string) error {
			ran = append(ran, strings.Join(args, " "))
			if len(args) > 0 && args[0] == "--install" {
				writeReadySDK(t, sdk)
			}
			if name != manager {
				t.Fatalf("command %s", name)
			}
			return nil
		},
		persist: func(got string) error {
			if got != sdk {
				t.Fatalf("persist %s", got)
			}
			return nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(ran) != 2 || ran[0] != "--licenses" || !strings.HasPrefix(ran[1], "--install platform-tools") {
		t.Fatalf("commands = %v", ran)
	}
	if !strings.Contains(ran[1], "platforms;android-35") || !strings.Contains(ran[1], "build-tools;35.0.0") {
		t.Fatalf("packages = %s", ran[1])
	}
}

func TestInstallCmdlineToolsZipLandsSdkmanager(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "tools.zip")
	writeCmdlineZip(t, zipPath)
	sdk := filepath.Join(dir, "sdk")
	if err := installCmdlineToolsZip(zipPath, sdk); err != nil {
		t.Fatal(err)
	}
	if sdkManagerPath(sdk) == "" {
		t.Fatal("sdkmanager missing")
	}
}

func writeReadySDK(t *testing.T, sdk string) {
	t.Helper()
	for _, dir := range []string{
		filepath.Join(sdk, "platforms", "android-35"),
		filepath.Join(sdk, "build-tools", "35.0.0"),
		filepath.Join(sdk, "platform-tools"),
	} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	manager := "sdkmanager"
	if strings.HasSuffix(adbPath(sdk), ".exe") {
		manager += ".bat"
	}
	for _, path := range []string{filepath.Join(sdk, "cmdline-tools", "latest", "bin", manager), filepath.Join(sdk, "licenses", "android-sdk-license")} {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("fixture"), 0755); err != nil {
			t.Fatal(err)
		}
	}
	name := "adb"
	if strings.HasSuffix(adbPath(sdk), "adb.exe") {
		name = "adb.exe"
	}
	if err := os.WriteFile(filepath.Join(sdk, "platform-tools", name), []byte("adb"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func writeCmdlineZip(t *testing.T, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	zw := zip.NewWriter(file)
	entry, err := zw.Create("cmdline-tools/bin/sdkmanager")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("#!/bin/sh\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
}
