package runlocal

import (
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

func TestManualRunMessage(t *testing.T) {
	message, ok := ManualRunMessage(&config.RunLocal{
		LocalRun: &config.LocalRunConfig{
			Mode:    "manual",
			Message: "Start this package yourself.",
		},
	})
	if !ok || message != "Start this package yourself." {
		t.Fatalf("message = %q ok=%v", message, ok)
	}

	message, ok = ManualRunMessage(&config.RunLocal{
		LocalRun: &config.LocalRunConfig{Mode: "manual"},
	})
	if !ok || message == "" {
		t.Fatalf("empty message should fall back, got %q ok=%v", message, ok)
	}

	if _, ok := ManualRunMessage(&config.RunLocal{}); ok {
		t.Fatal("apps without localRun are not manual")
	}
}
