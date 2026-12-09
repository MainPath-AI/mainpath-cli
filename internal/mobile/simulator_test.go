package mobile

import "testing"

func TestIsAndroidDevicePreset(t *testing.T) {
	cases := map[string]bool{
		"35|pixel8pro":              true,
		"35|pixel8":                 true,
		"emulator-5554":             false,
		"android":                   false,
		"":                          false,
		"platform_api_35_pixel8pro": false,
	}
	for input, want := range cases {
		if got := isAndroidDevicePreset(input); got != want {
			t.Fatalf("isAndroidDevicePreset(%q) = %v, want %v", input, got, want)
		}
	}
}

func TestParseAndroidPreset(t *testing.T) {
	osKey, modelKey, ok := parseAndroidPreset("35|pixel8pro")
	if !ok {
		t.Fatal("expected preset to parse")
	}
	if osKey != "35" || modelKey != "pixel8pro" {
		t.Fatalf("parseAndroidPreset = (%q, %q), want (35, pixel8pro)", osKey, modelKey)
	}

	_, _, ok = parseAndroidPreset("emulator-5554")
	if ok {
		t.Fatal("emulator serial should not parse as preset")
	}
}

func TestAndroidAVDMatchesPreset(t *testing.T) {
	cases := []struct {
		avd     string
		osKey   string
		model   string
		matches bool
	}{
		{"platform_api_35_pixel8pro", "35", "pixel8pro", true},
		{"platform_api_35_pixel8pro", "35", "pixel8", false},
		{"platform_api_35_pixel", "35", "pixel8", false},
		{"platform_api_35_pixel8", "35", "pixel8", true},
		{"platform_api_35_pixel8", "35", "pixel8pro", false},
		{"platform_app_api_35", "35", "pixel8pro", false},
		{"platform_api_35_pixel", "35", "", true},
	}
	for _, tc := range cases {
		got := androidAVDMatchesPreset(tc.avd, tc.osKey, tc.model)
		if got != tc.matches {
			t.Fatalf("androidAVDMatchesPreset(%q, %q, %q) = %v, want %v", tc.avd, tc.osKey, tc.model, got, tc.matches)
		}
	}
}

func TestAndroidAVDModelFromName(t *testing.T) {
	if got := androidAVDModelFromName("platform_api_35_pixel8pro"); got != "pixel8pro" {
		t.Fatalf("got %q", got)
	}
	if got := androidAVDModelFromName("platform_api_35_pixel8"); got != "pixel8" {
		t.Fatalf("got %q", got)
	}
	if got := androidAVDModelFromName("Pixel_7"); got != "" {
		t.Fatalf("non-platform AVD should yield empty model, got %q", got)
	}
}

func TestFirstAndroidAVDNameLine(t *testing.T) {
	cases := map[string]string{
		"platform_api_34_pixel7\r\nOK\r\n": "platform_api_34_pixel7",
		"platform_api_34_pixel7\nOK\n":     "platform_api_34_pixel7",
		"platform_api_34_pixel7\n":         "platform_api_34_pixel7",
		"OK\n":                             "",
		"":                                 "",
	}
	for input, want := range cases {
		if got := firstAndroidAVDNameLine(input); got != want {
			t.Fatalf("firstAndroidAVDNameLine(%q) = %q, want %q", input, got, want)
		}
	}
}

func TestDefaultAndroidAVDName(t *testing.T) {
	if got := androidAVDName("35", ""); got != "platform_api_35_device" {
		t.Fatalf("default AVD without model = %q, want platform_api_35_device", got)
	}
	if got := androidAVDName("35", "pixel"); got != "platform_api_35_pixel" {
		t.Fatalf("default AVD with pixel model = %q, want platform_api_35_pixel", got)
	}
}

func TestPrepareAndroidEmulatorReturnsAVDName(t *testing.T) {
	osKey, modelKey, ok := parseAndroidPreset("35|pixel8pro")
	if !ok {
		t.Fatal("expected preset")
	}
	avd := androidAVDName(osKey, modelKey)
	if avd != "platform_api_35_pixel8pro" {
		t.Fatalf("avd = %q, want platform_api_35_pixel8pro", avd)
	}
}

func TestResolveExpoAndroidDeviceNameNonEmulator(t *testing.T) {
	name, err := resolveExpoAndroidDeviceName("platform_api_35_pixel8pro")
	if err != nil {
		t.Fatal(err)
	}
	if name != "platform_api_35_pixel8pro" {
		t.Fatalf("name = %q", name)
	}
}

func TestPickADBSerialMapsAVDName(t *testing.T) {
	connected := []adbTarget{
		{Serial: "emulator-5554", AVD: "platform_api_35_pixel8"},
	}
	got, err := pickADBSerial("platform_api_35_pixel8", connected)
	if err != nil {
		t.Fatal(err)
	}
	if got != "emulator-5554" {
		t.Fatalf("got %q, want emulator-5554", got)
	}
	if _, err := pickADBSerial("platform_api_35_pixel8pro", connected); err == nil {
		t.Fatal("expected error for unknown AVD")
	}
}

func TestResolveExpoAndroidDeviceNamePresetNotPassedThrough(t *testing.T) {
	name, err := resolveExpoAndroidDeviceName("35|pixel8pro")
	if err != nil {
		t.Fatal(err)
	}
	if name != "35|pixel8pro" {
		t.Fatalf("non-emulator preset should pass through unchanged, got %q", name)
	}
}
