package mobile

import (
	"strings"
	"testing"
)

func TestFormatAppPortBlock(t *testing.T) {
	out := FormatAppPortBlock(3040, 20, 4)
	checks := []string{
		"appPortBase: 3040 (stride 20, reserved 3040–3051)",
		"chrome: 3040 (+0)",
		"ios-simulator: 3041 (+1)",
		"android-emulator: 3042 (+2)",
		"ios-device: 3043–3045 (+3..+5, slots 0–2)",
		"android-device: 3046–3048 (+6..+8, slots 0–2)",
		"mobile Metro pool: 3041–3044 (+1..+4)",
		"macos: 3049 (+9)",
		"windows: 3050 (+10)",
		"linux: 3051 (+11)",
		"next app block: 3060 (+20, stride)",
	}
	for _, want := range checks {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q:\n%s", want, out)
		}
	}
}
