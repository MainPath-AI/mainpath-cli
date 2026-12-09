package bootstrap

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSanitizeNvmPath(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{".", ""},
		{"..", ""},
		{" ./ ", ""},
		{"nodejs", ""},
		{`C:\Program Files\nodejs`, `C:\Program Files\nodejs`},
		{`C:/Users/test/AppData/Roaming/nvm`, `C:\Users\test\AppData\Roaming\nvm`},
	}
	for _, tc := range tests {
		got := sanitizeNvmPath(tc.in)
		if got != tc.want && filepath.Clean(tc.want) != got && strings.ReplaceAll(got, "/", `\`) != tc.want {
			t.Fatalf("sanitizeNvmPath(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNvmVersionDirectoryNames(t *testing.T) {
	names := nvmVersionDirectoryNames("22.14.0")
	if len(names) != 2 || names[0] != "v22.14.0" || names[1] != "22.14.0" {
		t.Fatalf("unexpected names: %v", names)
	}
}
