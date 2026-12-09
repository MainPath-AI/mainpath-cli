package runlocal

import (
	"bytes"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/devices"
)

func TestDefaultExpoTargetOnDesktop(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "react-native-expo"}
	args, preview, err := selectDefaultAppTarget(cfg, nil, io.Discard, false, "darwin",
		func(string) ([]devices.Device, error) {
			t.Fatal("web preview should not list devices")
			return nil, nil
		},
	)
	if err != nil || !preview || !reflect.DeepEqual(args, []string{"chrome"}) {
		t.Fatalf("target = %v, preview = %v, err = %v", args, preview, err)
	}
}

func TestDefaultNativeTarget(t *testing.T) {
	cfg := &config.RunLocal{Category: "apps", TechStack: "native-ios"}
	simulator := devices.Device{ID: "AAAAAAAA-AAAA-AAAA-AAAA-AAAAAAAAAAAA", Name: "iPhone"}
	phone := devices.Device{ID: "iphone-id", Name: "Test iPhone"}
	for _, tc := range []struct {
		name        string
		simulator   []devices.Device
		interactive bool
		want        []string
	}{
		{name: "one device", want: []string{"ios-device", phone.ID}},
		{name: "multiple devices interactive", simulator: []devices.Device{simulator}, interactive: true, want: []string{"ios-device", phone.ID}},
		{name: "multiple devices noninteractive", simulator: []devices.Device{simulator}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			list := func(target string) ([]devices.Device, error) {
				if target == "ios-device" {
					return []devices.Device{phone}, nil
				}
				return tc.simulator, nil
			}
			var output bytes.Buffer
			args, preview, err := selectDefaultAppTarget(cfg, strings.NewReader("2\n"), &output, tc.interactive, "darwin", list)
			if tc.want == nil {
				if err == nil || !strings.Contains(output.String(), phone.ID) {
					t.Fatalf("expected device choices and error, got %q and %v", output.String(), err)
				}
				return
			}
			if err != nil || preview || !reflect.DeepEqual(args, tc.want) {
				t.Fatalf("target = %v, preview = %v, err = %v", args, preview, err)
			}
		})
	}
}
