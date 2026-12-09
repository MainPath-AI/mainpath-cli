package bootstrap

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseHugoToolVersion(t *testing.T) {
	cases := []struct {
		raw     string
		tag     string
		edition string
	}{
		{raw: "0.151.0", tag: "v0.151.0", edition: "extended"},
		{raw: "v0.151.0", tag: "v0.151.0", edition: "extended"},
		{raw: "extended_0.151.0", tag: "v0.151.0", edition: "extended"},
		{raw: "extended_0.140.2", tag: "v0.140.2", edition: "extended"},
		{raw: "0.151.0/standard", tag: "v0.151.0", edition: "standard"},
		{raw: "v0.159.2/extended_withdeploy", tag: "v0.159.2", edition: "extended_withdeploy"},
		{raw: "extended_withdeploy_0.159.2", tag: "v0.159.2", edition: "extended_withdeploy"},
		{raw: "withdeploy_0.159.2", tag: "v0.159.2", edition: "withdeploy"},
	}
	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			tag, edition, err := parseHugoToolVersion(tc.raw)
			if err != nil {
				t.Fatal(err)
			}
			if tag != tc.tag || edition != tc.edition {
				t.Fatalf("got %s/%s, want %s/%s", tag, edition, tc.tag, tc.edition)
			}
		})
	}

	if _, _, err := parseHugoToolVersion("extended_0.151.0"); err != nil {
		t.Fatal(err)
	}
	tag, _, err := parseHugoToolVersion("extended_0.151.0")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(tag, "extended") {
		t.Fatalf("asdf extended prefix leaked into the tag: %s", tag)
	}
}

func TestParseHugoToolVersionRejectsGarbage(t *testing.T) {
	for _, raw := range []string{"", "latest", "extended_", "0.151.0/", "0.151.0/sass", "vextended_0.151.0"} {
		if _, _, err := parseHugoToolVersion(raw); err == nil {
			t.Fatalf("expected error for %q", raw)
		}
	}
}

func TestHugoReleaseAssetName(t *testing.T) {
	name, err := hugoReleaseAssetName("v0.151.0", "extended", "windows", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if name != "hugo_extended_0.151.0_windows-amd64.zip" {
		t.Fatalf("unexpected asset %s", name)
	}

	old, err := hugoReleaseAssetName("v0.102.0", "extended", "windows", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if old != "hugo_extended_0.102.0_Windows-64bit.zip" {
		t.Fatalf("unexpected old asset %s", old)
	}

	standard, err := hugoReleaseAssetName("v0.151.0", "standard", "windows", "arm64")
	if err != nil {
		t.Fatal(err)
	}
	if standard != "hugo_0.151.0_windows-arm64.zip" {
		t.Fatalf("unexpected standard asset %s", standard)
	}
}

func TestInstallHugoRelease(t *testing.T) {
	const exe = "hugo-bytes"
	zipBody := mustZip(t, map[string]string{
		"LICENSE":  "license",
		"hugo.exe": exe,
	})
	asset := "hugo_extended_0.151.0_windows-amd64.zip"
	checksums := checksumFile(t, asset, zipBody)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0.151.0/" + asset:
			_, _ = w.Write(zipBody)
		case "/v0.151.0/hugo_0.151.0_checksums.txt":
			_, _ = w.Write([]byte(checksums))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	previous := hugoReleaseBaseURL
	hugoReleaseBaseURL = server.URL
	t.Cleanup(func() { hugoReleaseBaseURL = previous })

	dest := filepath.Join(t.TempDir(), "v0.151.0", "extended", "hugo.exe")
	if err := installHugoRelease(dest, "v0.151.0", "extended", "windows", "amd64"); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != exe {
		t.Fatalf("installed %q", got)
	}
}

func TestInstallHugoReleaseChecksumMismatch(t *testing.T) {
	zipBody := mustZip(t, map[string]string{"hugo.exe": "hugo"})
	asset := "hugo_extended_0.151.0_windows-amd64.zip"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0.151.0/" + asset:
			_, _ = w.Write(zipBody)
		case "/v0.151.0/hugo_0.151.0_checksums.txt":
			_, _ = w.Write([]byte("0000000000000000000000000000000000000000000000000000000000000000  " + asset + "\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	previous := hugoReleaseBaseURL
	hugoReleaseBaseURL = server.URL
	t.Cleanup(func() { hugoReleaseBaseURL = previous })

	dest := filepath.Join(t.TempDir(), "hugo.exe")
	err := installHugoRelease(dest, "v0.151.0", "extended", "windows", "amd64")
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("got %v", err)
	}
	if _, statErr := os.Stat(dest); !os.IsNotExist(statErr) {
		t.Fatal("checksum failure wrote hugo.exe")
	}
}

func TestInstallHugoReleasePrefersRootExecutable(t *testing.T) {
	zipBody := mustZip(t, map[string]string{
		"nested/hugo.exe": "nested",
		"hugo.exe":        "root",
	})
	exe, err := extractHugoBinary(zipBody, "hugo.exe")
	if err != nil {
		t.Fatal(err)
	}
	if string(exe) != "root" {
		t.Fatalf("got %q", exe)
	}
}

func TestExtractHugoBinaryRejectsTraversal(t *testing.T) {
	zipBody := mustZip(t, map[string]string{"../hugo.exe": "nope"})
	if _, err := extractHugoBinary(zipBody, "hugo.exe"); err == nil {
		t.Fatal("expected traversal entry to be ignored")
	}
}

func TestWriteHvmCacheSchemaLeavesSiblingFile(t *testing.T) {
	dir := t.TempDir()
	sibling := filepath.Join(dir, "hvm.exe")
	if err := os.WriteFile(sibling, []byte("hvm"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := writeHvmCacheSchema(dir); err != nil {
		t.Fatal(err)
	}
	if err := writeHvmCacheSchema(dir); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(sibling)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "hvm" {
		t.Fatalf("schema write changed hvm.exe: %q", got)
	}
	schema, err := os.ReadFile(filepath.Join(dir, "schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(schema), `"schemaVersion":1`) {
		t.Fatalf("schema %s", schema)
	}
}

func mustZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, contents := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(contents)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func checksumFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]) + "  " + name + "\n"
}
