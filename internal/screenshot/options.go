package screenshot

import (
	"fmt"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/appmetadata"
)

type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
)

type Options struct {
	Root           string
	Platform       Platform
	Variant        string
	FigmaFile      string
	FigmaProjectID string
	Devices        []string
	Languages      []string
}

func ParsePlatform(raw string) (Platform, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "ios":
		return PlatformIOS, nil
	case "android":
		return PlatformAndroid, nil
	case "":
		return "", fmt.Errorf("--platform ist Pflicht (ios oder android)")
	default:
		return "", fmt.Errorf("ungültiges --platform %q (erwartet ios oder android)", raw)
	}
}

func (o Options) Validate() error {
	if o.Root == "" {
		return fmt.Errorf("repository root is empty")
	}
	if o.Platform != PlatformIOS && o.Platform != PlatformAndroid {
		return fmt.Errorf("--platform ist Pflicht (ios oder android)")
	}
	if !appmetadata.IsAppRepo(o.Root) {
		return fmt.Errorf("kein App-Repository erkannt in %s", o.Root)
	}
	if appmetadata.IsWhitelabel(o.Root) && strings.TrimSpace(o.Variant) == "" {
		return fmt.Errorf("Whitelabel-App erkannt — --variant ist Pflicht")
	}
	if !appmetadata.IsWhitelabel(o.Root) && strings.TrimSpace(o.Variant) != "" {
		return fmt.Errorf("--variant ist nur bei Whitelabel-Apps gültig")
	}
	return nil
}

func (o Options) Whitelabel() bool {
	return appmetadata.IsWhitelabel(o.Root)
}
