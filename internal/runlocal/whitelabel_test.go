package runlocal

import (
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

func TestValidateVariationArg(t *testing.T) {
	standard := &config.RunLocal{}
	standard.Whitelabel.Enabled = false

	if err := validateVariationArg(standard, "brand-a"); err == nil {
		t.Fatal("expected error for variation in non-whitelabel project")
	}

	shared := &config.RunLocal{}
	shared.Whitelabel.Enabled = true
	shared.Whitelabel.PerVariant = false

	if err := validateVariationArg(shared, "brand-a"); err == nil {
		t.Fatal("expected error for variation in shared whitelabel repo")
	}

	perVariant := &config.RunLocal{}
	perVariant.Whitelabel.Enabled = true
	perVariant.Whitelabel.PerVariant = true

	if err := validateVariationArg(perVariant, "brand-a"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := validateVariationArg(perVariant, ""); err != nil {
		t.Fatalf("empty variation should be allowed: %v", err)
	}
}
