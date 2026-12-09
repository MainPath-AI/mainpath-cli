package devices

import (
	"testing"
)

func TestParseXctracePhysicalDevicesFiltersMacHost(t *testing.T) {
	out := `== Devices ==
workspace-bitter-worm (C916A4BF-152E-5601-A177-2C551DF4E5E8)
Example’s iPhone (00008030-001A195E21AB002E)

== Simulators ==
iPhone 17 Pro Simulator (26.5) (4E4C071D-8896-4B71-8756-157321D51E2F)
`
	host := macIdentity{
		hardwareUUID: "C916A4BF-152E-5601-A177-2C551DF4E5E8",
		names: map[string]struct{}{
			"workspace-bitter-worm": {},
		},
	}
	devices := parseXctracePhysicalDevices(out, host)
	if len(devices) != 1 {
		t.Fatalf("devices = %#v, want 1 physical iPhone", devices)
	}
	if devices[0].Name != "Example’s iPhone" {
		t.Fatalf("name = %q, want Example’s iPhone", devices[0].Name)
	}
	if devices[0].ID != "00008030-001A195E21AB002E" {
		t.Fatalf("id = %q", devices[0].ID)
	}
}

func TestMacIdentityMatchesHostUUIDAndName(t *testing.T) {
	host := macIdentity{
		hardwareUUID: "C916A4BF-152E-5601-A177-2C551DF4E5E8",
		names:        map[string]struct{}{"workspace-bitter-worm": {}},
	}
	if !host.matches("workspace-bitter-worm", "C916A4BF-152E-5601-A177-2C551DF4E5E8") {
		t.Fatal("expected host UUID match")
	}
	if !host.matches("workspace-bitter-worm", "other-id") {
		t.Fatal("expected host name match")
	}
	if host.matches("iPhone 17 Pro", "4E4C071D-8896-4B71-8756-157321D51E2F") {
		t.Fatal("did not expect simulator/device match")
	}
}

func TestBuildDeviceSectionsAllPlatforms(t *testing.T) {
	devices := []Device{
		{Kind: "device", Platform: "ios", ID: "ios-1", Name: "iPhone"},
		{Kind: "simulator", Platform: "ios", ID: "sim-1", Name: "iPhone 17 Pro"},
		{Kind: "device", Platform: "android", ID: "and-1", Name: "Pixel 8"},
		{Kind: "emulator", Platform: "android", ID: "emulator-5554", Name: "Pixel_8"},
		{Kind: "avd", Platform: "android", ID: "Pixel_8_API_35", Name: "Pixel_8_API_35"},
	}

	sections := buildDeviceSections(devices, "all")
	if len(sections) != 4 {
		t.Fatalf("sections = %d, want 4", len(sections))
	}
	if sections[0].title != "Real iOS Devices:" || len(sections[0].devices) != 1 {
		t.Fatalf("ios physical section: %+v", sections[0])
	}
	if sections[1].title != "Real Android Devices:" || len(sections[1].devices) != 1 {
		t.Fatalf("android physical section: %+v", sections[1])
	}
	if sections[2].title != "iOS Simulators:" || len(sections[2].devices) != 1 {
		t.Fatalf("ios simulator section: %+v", sections[2])
	}
	if sections[3].title != "Android Emulators:" || len(sections[3].devices) != 2 {
		t.Fatalf("android emulator section: %+v", sections[3])
	}
}

func TestBuildDeviceSectionsIOSFilter(t *testing.T) {
	devices := []Device{
		{Kind: "device", Platform: "ios", ID: "ios-1", Name: "iPhone"},
		{Kind: "device", Platform: "android", ID: "and-1", Name: "Pixel 8"},
	}

	sections := buildDeviceSections(devices, "ios")
	if len(sections) != 2 {
		t.Fatalf("sections = %d, want 2", len(sections))
	}
	if sections[0].title != "Real iOS Devices:" || len(sections[0].devices) != 1 {
		t.Fatalf("unexpected ios physical section: %+v", sections[0])
	}
	if sections[1].title != "iOS Simulators:" || len(sections[1].devices) != 0 {
		t.Fatalf("unexpected ios simulator section: %+v", sections[1])
	}
}
