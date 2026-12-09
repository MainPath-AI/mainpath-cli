package runlocal

import (
	"fmt"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

func validateVariationArg(cfg *config.RunLocal, variationID string) error {
	if variationID == "" {
		return nil
	}
	if !cfg.Whitelabel.Enabled {
		return fmt.Errorf("--variation is not available in non-whitelabel projects")
	}
	if !cfg.Whitelabel.PerVariant {
		return fmt.Errorf("--variation is only allowed in per-variant repositories")
	}
	return nil
}
