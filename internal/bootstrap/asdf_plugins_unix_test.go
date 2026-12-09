//go:build !windows

package bootstrap

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
)

func asdfPluginFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(root, "calls")
	script := `#!/bin/sh
set -eu
printf '%s\n' "$*" >> "$ASDF_TEST_LOG"
case "$1" in
  plugin)
    [ "$2" = add ] || exit 9
    [ "${ASDF_TEST_PLUGIN_ERROR:-}" != 1 ] || exit 7
    mkdir -p "$ASDF_DATA_DIR/plugins/$3"
    ;;
  install)
    [ -d "$ASDF_DATA_DIR/plugins/$2" ] || exit 8
    mkdir -p "$ASDF_DATA_DIR/installs/$2/$3"
    ;;
  *) exit 9 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "asdf"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(root, "data")
	t.Setenv("ASDF_DATA_DIR", data)
	t.Setenv("ASDF_TEST_LOG", log)
	t.Setenv("XDG_CACHE_HOME", filepath.Join(root, "cache"))
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	return data, log
}

func asdfFixtureCalls(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(data)), "\n")
}

func TestEnsureToolVersionsAddsMissingAsdfPluginBeforeInstalling(t *testing.T) {
	_, log := asdfPluginFixture(t)
	repo := t.TempDir()
	if err := os.WriteFile(filepath.Join(repo, ".tool-versions"), []byte("hugo 0.145.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		if err := EnsureToolVersions(repo); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := asdfFixtureCalls(t, log), []string{"plugin add hugo", "install hugo 0.145.0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("asdf calls = %v, want %v", got, want)
	}
}

func TestEnsureToolVersionsKeepsExistingAsdfPlugin(t *testing.T) {
	data, log := asdfPluginFixture(t)
	plugin := filepath.Join(data, "plugins", "nodejs")
	if err := os.MkdirAll(plugin, 0o755); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(plugin, "custom-plugin")
	if err := os.WriteFile(marker, []byte("keep this plugin"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ensureToolVersionsUnix([]ToolVersion{{Plugin: "nodejs", Version: "22.14.0"}}); err != nil {
		t.Fatal(err)
	}
	if got, want := asdfFixtureCalls(t, log), []string{"install nodejs 22.14.0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("asdf calls = %v, want %v", got, want)
	}
	if contents, err := os.ReadFile(marker); err != nil || string(contents) != "keep this plugin" {
		t.Fatalf("existing plugin changed: %q, %v", contents, err)
	}
}

func TestEnsureToolVersionsStopsAfterAsdfPluginAddFails(t *testing.T) {
	_, log := asdfPluginFixture(t)
	t.Setenv("ASDF_TEST_PLUGIN_ERROR", "1")
	if err := ensureToolVersionsUnix([]ToolVersion{{Plugin: "unknown-tool", Version: "1.0.0"}}); err == nil {
		t.Fatal("missing plugin failure was ignored")
	}
	if got, want := asdfFixtureCalls(t, log), []string{"plugin add unknown-tool"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("asdf calls = %v, want %v", got, want)
	}
}

func TestEnsureToolVersionsRejectsUnsafeAsdfPluginNames(t *testing.T) {
	_, log := asdfPluginFixture(t)
	for _, plugin := range []string{"../escape", "--help", "https://example.com/plugin", ""} {
		if err := ensureToolVersionsUnix([]ToolVersion{{Plugin: plugin, Version: "1.0.0"}}); err == nil {
			t.Errorf("accepted invalid plugin %q", plugin)
		}
	}
	if got := asdfFixtureCalls(t, log); len(got) != 0 {
		t.Fatalf("unexpected asdf calls: %v", got)
	}
}

func TestEnsureToolVersionsPreservesPHPPluginSource(t *testing.T) {
	_, log := asdfPluginFixture(t)
	if err := ensureToolVersionsUnix([]ToolVersion{{Plugin: "php", Version: "8.3.0"}}); err != nil {
		t.Fatal(err)
	}
	want := []string{"plugin add php https://github.com/asdf-community/asdf-php.git", "install php 8.3.0"}
	if got := asdfFixtureCalls(t, log); !reflect.DeepEqual(got, want) {
		t.Fatalf("asdf calls = %v, want %v", got, want)
	}
}

func TestEnsureToolVersionsSerializesAsdfPluginAndRuntimeInstallation(t *testing.T) {
	_, log := asdfPluginFixture(t)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := ensureToolVersionsUnix([]ToolVersion{{Plugin: "hugo", Version: "0.145.0"}}); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if got, want := asdfFixtureCalls(t, log), []string{"plugin add hugo", "install hugo 0.145.0"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("concurrent asdf calls = %v, want %v", got, want)
	}
}
