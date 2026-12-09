package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFlutterExecutableCandidatesPreferFVM3VersionDir(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".fvmrc"), `{"flutter":"3.44.0"}`+"\n")
	bat := filepath.Join(root, ".fvm", "versions", "3.44.0", "bin", "flutter.bat")
	writeFile(t, bat, "@echo off\r\n")

	found, ok := firstExistingPath(flutterExecutableCandidates(root, nil))
	if !ok {
		t.Fatal("expected flutter.bat under .fvm/versions")
	}
	if found != bat {
		t.Fatalf("found %s, want %s", found, bat)
	}
}

func TestFlutterExecutableCandidatesLegacySDKWins(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, ".fvm", "flutter_sdk", "bin", "flutter.bat")
	newer := filepath.Join(root, ".fvm", "versions", "3.44.0", "bin", "flutter.bat")
	writeFile(t, legacy, "@echo off\r\n")
	writeFile(t, newer, "@echo off\r\n")

	found, ok := firstExistingPath(flutterExecutableCandidates(root, nil))
	if !ok || found != legacy {
		t.Fatalf("found %s, want legacy %s", found, legacy)
	}
}

func TestFlutterExecutableCandidatesUsesToolVersionsAndCache(t *testing.T) {
	root := t.TempDir()
	cache := t.TempDir()
	writeFile(t, filepath.Join(root, ".tool-versions"), "flutter 3.44.0-stable\njava openjdk-21\n")
	bat := filepath.Join(cache, "versions", "3.44.0", "bin", "flutter.bat")
	writeFile(t, bat, "@echo off\r\n")

	found, ok := firstExistingPath(flutterExecutableCandidates(root, []string{cache}))
	if !ok || found != bat {
		t.Fatalf("found %s, want cache %s", found, bat)
	}
}

func TestFlutterExecutableCandidatesUsesVSCodeSDKPath(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, ".vscode", "settings.json"), `{
  "dart.flutterSdkPath": ".fvm/versions/3.32.0"
}
`)
	bat := filepath.Join(root, ".fvm", "versions", "3.32.0", "bin", "flutter.bat")
	writeFile(t, bat, "@echo off\r\n")

	found, ok := firstExistingPath(flutterExecutableCandidates(root, nil))
	if !ok || found != bat {
		t.Fatalf("found %s, want vscode sdk %s", found, bat)
	}
}

func writeFile(t *testing.T, path, contents string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}
