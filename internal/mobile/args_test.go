package mobile

import "testing"

func TestNormalizeTarget(t *testing.T) {
	cases := map[string]string{
		"web":              "chrome",
		"ios":              "ios",
		"iphone":           "iphone",
		"android":          "android-emulator",
		"ios-simulator":    "ios-simulator",
		"android-emulator": "android-emulator",
	}
	for in, want := range cases {
		if got := NormalizeTarget(in); got != want {
			t.Fatalf("NormalizeTarget(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPortForTarget(t *testing.T) {
	port, err := PortForTarget(3040, 20, "ios-simulator", 0)
	if err != nil {
		t.Fatal(err)
	}
	if port != 3041 {
		t.Fatalf("got %d, want 3041", port)
	}
}

func TestAndroidAVDNameFromPreset(t *testing.T) {
	if got := androidAVDName("35", "pixel8"); got != "platform_api_35_pixel8" {
		t.Fatalf("androidAVDName = %q", got)
	}
	if got := androidAVDName("android-35", "Pixel 8 Pro"); got != "platform_api_35_pixel8pro" {
		t.Fatalf("androidAVDName = %q", got)
	}
}

func TestAndroidDeviceIDFromModel(t *testing.T) {
	cases := map[string]string{
		"pixel8":    "pixel_8",
		"pixel8pro": "pixel_8_pro",
		"Pixel 7":   "pixel_7",
		"unknown":   "pixel",
		"":          "pixel",
	}
	for model, want := range cases {
		if got := androidDeviceID(model); got != want {
			t.Fatalf("androidDeviceID(%q) = %q, want %q", model, got, want)
		}
	}
}
