package stackdetect

import (
	"fmt"
	"strings"
)

const (
	TypeApp      = "app"
	TypeHomepage = "homepage"
	TypeBackend  = "backend"
	TypePackage  = "package"
)

var AllowedByType = map[string][]string{
	TypeApp:      {"flutter", "react-native-expo", "nextjs", "native-ios", "native-android", "native-macos", "native-windows"},
	TypeHomepage: {"hugo", "astro"},
	TypeBackend:  {"nestjs", "fastapi", "laravel"},
	TypePackage: {
		"dart-package", "docker-image", "npm", "go", "kotlin",
		"pypi", "terraform-module", "terraform-provider", "vscode-plugin", "qcow2-image",
		"generic-repo",
	},
}

func IsAllowed(repoType, techStack string) bool {
	for _, stack := range AllowedByType[repoType] {
		if stack == techStack {
			return true
		}
	}
	return false
}

func FormatAllowed() string {
	var b strings.Builder
	b.WriteString("Supported stacks:\n")
	for _, typ := range []string{TypeApp, TypeHomepage, TypeBackend, TypePackage} {
		b.WriteString("  ")
		b.WriteString(typ)
		b.WriteString(": ")
		b.WriteString(strings.Join(AllowedByType[typ], ", "))
		b.WriteString("\n")
	}
	return strings.TrimRight(b.String(), "\n")
}

func UnsupportedError(paths []string) error {
	joined := strings.Join(paths, ", ")
	if joined == "" {
		joined = "."
	}
	return fmt.Errorf("unsupported stack in %s.\n%s", joined, FormatAllowed())
}
