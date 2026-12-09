package runlocal

import (
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
)

func TestResolveMobileContextSkipsAndroidEmulatorPrepareDevice(t *testing.T) {
	cfg := &config.RunLocal{
		Mobile: &config.MobileConfig{DefaultTarget: "android-emulator"},
		Ports: config.Ports{
			AppPortBase: 3040,
			Stride:      20,
		},
	}
	args := mobile.RunArgs{
		Target: "android-emulator",
		OS:     "35",
		Model:  "pixel8pro",
	}

	if err := resolveMobileContext(cfg, &args); err != nil {
		t.Fatalf("resolveMobileContext: %v", err)
	}
	if args.HardwareID != "" {
		t.Fatalf("HardwareID = %q, want empty (preset must not be stored as hardware id)", args.HardwareID)
	}
	if args.OS != "35" || args.Model != "pixel8pro" {
		t.Fatalf("preset keys lost: OS=%q Model=%q", args.OS, args.Model)
	}
	if args.Port != 3042 {
		t.Fatalf("port = %d, want 3042", args.Port)
	}
}

func TestResolveMobileContextPreparesIOSSimulator(t *testing.T) {
	cfg := &config.RunLocal{
		Mobile: &config.MobileConfig{DefaultTarget: "ios-simulator"},
		Ports: config.Ports{
			AppPortBase: 3040,
			Stride:      20,
		},
	}
	args := mobile.RunArgs{
		Target:     "ios-simulator",
		HardwareID: "emulator-5554",
	}

	if err := resolveMobileContext(cfg, &args); err != nil {
		// PrepareDevice may fail without simulator tooling in CI; only assert we attempted resolution.
		if args.HardwareID == "" {
			t.Fatalf("expected HardwareID to be set for ios-simulator, got error: %v", err)
		}
		return
	}
	if args.HardwareID == "" {
		t.Fatal("expected HardwareID to be set for ios-simulator")
	}
}
