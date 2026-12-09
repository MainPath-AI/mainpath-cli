package cliupdate

import "testing"

func TestVersionedDownloadURLFromLatest(t *testing.T) {
	raw := "https://ap-cli-releases.example.com/releases/ap/latest/ap-darwin-arm64"
	got := versionedDownloadURL(raw, "0.3.0-15")
	want := "https://ap-cli-releases.example.com/releases/ap/0.3.0-15/ap-darwin-arm64"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
}

func TestVersionedDownloadURLAlreadyVersioned(t *testing.T) {
	raw := "https://ap-cli-releases.example.com/releases/ap/0.3.0-15/ap-darwin-arm64"
	got := versionedDownloadURL(raw, "0.3.0-15")
	if got != raw {
		t.Fatalf("got %q want %q", got, raw)
	}
}

func TestVersionedDownloadURLWithoutLatest(t *testing.T) {
	raw := "https://ap-cli-releases.example.com/releases/ap/custom/ap-darwin-arm64"
	got := versionedDownloadURL(raw, "0.3.0-15")
	if got != raw {
		t.Fatalf("got %q want %q", got, raw)
	}
}
