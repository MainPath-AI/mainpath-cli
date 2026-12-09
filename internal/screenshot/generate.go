package screenshot

import (
	"fmt"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func Generate(opts Options) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	backups, err := applyVariant(opts)
	if err != nil {
		return err
	}
	defer func() {
		if rerr := restoreOverlays(backups); rerr != nil {
			output.Warn("Konnte App-Config nicht zurücksetzen: %v", rerr)
		}
	}()
	switch opts.Platform {
	case PlatformIOS:
		return generateIOS(opts)
	case PlatformAndroid:
		return generateAndroid(opts)
	default:
		return fmt.Errorf("unbekannte Plattform %q", opts.Platform)
	}
}
