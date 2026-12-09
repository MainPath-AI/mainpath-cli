package mobile

import "testing"

func TestIOSModelMatchesKey(t *testing.T) {
	cases := []struct {
		model    string
		device   string
		expected bool
	}{
		{"iphone17pro", "apiphone17pro", true},
		{"iphone17pro", "apiphone17promax", false},
		{"iphone17promax", "apiphone17promax", true},
		{"iphone16pro", "apiphone16pro", true},
		{"", "anything", true},
	}
	for _, tc := range cases {
		got := iosModelMatchesKey(iosNormKey(tc.model), iosNormKey(tc.device))
		if got != tc.expected {
			t.Fatalf("iosModelMatchesKey(%q, %q) = %v, want %v", tc.model, tc.device, got, tc.expected)
		}
	}
}

func TestIOSSimulatorMatchScorePrefersAPiPhone17ProOnIOS26(t *testing.T) {
	osKey := iosNormKey("ios26")
	modelKey := iosNormKey("iphone17pro")
	target := iosSimulatorDevice{Name: "AP: iPhone 17 Pro", DeviceTypeIdentifier: "com.apple.CoreSimulator.SimDeviceType.iPhone-17-Pro"}
	other := iosSimulatorDevice{Name: "AP: iPhone 16 Pro", DeviceTypeIdentifier: "com.apple.CoreSimulator.SimDeviceType.iPhone-16-Pro"}

	targetScore := iosSimulatorMatchScore(osKey, modelKey, "com.apple.CoreSimulator.SimRuntime.iOS-26-0", target.Name, target)
	otherScore := iosSimulatorMatchScore(osKey, modelKey, "com.apple.CoreSimulator.SimRuntime.iOS-18-0", other.Name, other)
	if targetScore <= otherScore {
		t.Fatalf("expected iPhone 17 Pro on iOS 26 to score higher (%d vs %d)", targetScore, otherScore)
	}
}
