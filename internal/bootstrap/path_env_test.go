package bootstrap

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestConvertUnixPathEntry(t *testing.T) {
	got := convertUnixPathEntry("/c/Users/mail/AppData/Local/nvm")
	want := filepath.Clean(`C:\Users\mail\AppData\Local\nvm`)
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	if convertUnixPathEntry(`C:\Windows`) != "" {
		t.Fatal("windows path should not convert")
	}
}

func TestSplitWindowsPathEnvUnixList(t *testing.T) {
	got := splitWindowsPathEnv("/c/nvm4w/nodejs:/c/Users/mail/bin:/usr/bin")
	if len(got) != 2 {
		t.Fatalf("expected 2 convertible entries, got %#v", got)
	}
	if got[0] != filepath.Clean(`C:\nvm4w\nodejs`) {
		t.Fatalf("first entry: %q", got[0])
	}
}

func TestSplitWindowsPathEnvWindowsList(t *testing.T) {
	got := splitWindowsPathEnv(`C:\nvm4w\nodejs;C:\Windows\system32;C:\nvm4w\nodejs`)
	unique := uniquePathEntries(got)
	if len(unique) != 2 {
		t.Fatalf("expected deduped 2 entries, got %#v", unique)
	}
}

func TestUniquePathEntriesCaseInsensitive(t *testing.T) {
	got := uniquePathEntries([]string{`C:\NVM4W\nodejs`, `c:\nvm4w\nodejs`, `C:\Windows`})
	if len(got) != 2 {
		t.Fatalf("got %#v", got)
	}
	if !strings.EqualFold(got[0], `C:\NVM4W\nodejs`) {
		t.Fatalf("first=%q", got[0])
	}
}
