package mobile

import (
	"fmt"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
)

// AppPortRangeEnd is the highest offset reserved per app block (see local-ports.tf).
const AppPortRangeEnd = 11

type AppPortLine struct {
	Label string
	Ports string
	Note  string
}

func formatOffsetRange(base, start, end int) string {
	if start == end {
		return fmt.Sprintf("%d", base+start)
	}
	return fmt.Sprintf("%d–%d", base+start, base+end)
}

func AppPortLines(base, stride, mobileSlots int) []AppPortLine {
	if mobileSlots <= 0 {
		mobileSlots = 4
	}
	mobileEnd := mobileSlots
	if mobileEnd > AppPortRangeEnd {
		mobileEnd = AppPortRangeEnd
	}

	return []AppPortLine{
		{Label: "chrome", Ports: formatOffsetRange(base, 0, 0), Note: "+0"},
		{Label: "ios-simulator", Ports: formatOffsetRange(base, 1, 1), Note: "+1"},
		{Label: "android-emulator", Ports: formatOffsetRange(base, 2, 2), Note: "+2"},
		{
			Label: "ios-device",
			Ports: formatOffsetRange(base, 3, 5),
			Note:  "+3..+5, slots 0–2",
		},
		{
			Label: "android-device",
			Ports: formatOffsetRange(base, 6, 8),
			Note:  "+6..+8, slots 0–2",
		},
		{
			Label: "mobile Metro pool",
			Ports: formatOffsetRange(base, 1, mobileEnd),
			Note:  fmt.Sprintf("+1..+%d", mobileEnd),
		},
		{Label: "macos", Ports: formatOffsetRange(base, 9, 9), Note: "+9"},
		{Label: "windows", Ports: formatOffsetRange(base, 10, 10), Note: "+10"},
		{Label: "linux", Ports: formatOffsetRange(base, 11, 11), Note: "+11"},
		{
			Label: "next app block",
			Ports: fmt.Sprintf("%d", base+stride),
			Note:  fmt.Sprintf("+%d, stride", stride),
		},
	}
}

func FormatAppPortHeader(base, stride, mobileSlots int) string {
	endPort := base + AppPortRangeEnd
	return fmt.Sprintf(
		"appPortBase: %d (stride %d, reserved %d–%d)",
		base,
		stride,
		base,
		endPort,
	)
}

func FormatAppPortLine(line AppPortLine) string {
	if line.Note == "" {
		return fmt.Sprintf("  %s: %s", line.Label, line.Ports)
	}
	return fmt.Sprintf("  %s: %s (%s)", line.Label, line.Ports, line.Note)
}

func FormatAppPortBlock(base, stride, mobileSlots int) string {
	var b strings.Builder
	b.WriteString(FormatAppPortHeader(base, stride, mobileSlots))
	b.WriteByte('\n')
	for _, line := range AppPortLines(base, stride, mobileSlots) {
		b.WriteString(FormatAppPortLine(line))
		b.WriteByte('\n')
	}
	return strings.TrimRight(b.String(), "\n")
}

func PickFreeInstance(base, stride int, target string) (int, error) {
	target = NormalizeTarget(target)
	switch target {
	case "ios-device", "android-device":
		for instance := 0; instance <= 2; instance++ {
			port, err := PortForTarget(base, stride, target, instance)
			if err != nil {
				return 0, err
			}
			listening, err := bootstrap.PortListening(port)
			if err != nil {
				return 0, err
			}
			if !listening {
				return instance, nil
			}
		}
		return 0, fmt.Errorf("all three ports for %s are in use; stop another session first", target)
	default:
		return 0, nil
	}
}

func ResolvePortForRun(base, stride int, target string, instance int) (int, error) {
	target = NormalizeTarget(target)
	preferred, err := PortForTarget(base, stride, target, instance)
	if err != nil {
		return 0, err
	}
	if !IsMobileIOSOrAndroid(target) {
		return preferred, nil
	}
	for n := 0; n < 3; n++ {
		port := preferred + n*stride
		if port < 1 || port > 65535 {
			return 0, fmt.Errorf("computed port %d is out of range", port)
		}
		listening, err := bootstrap.PortListening(port)
		if err != nil {
			return 0, err
		}
		if !listening {
			return port, nil
		}
	}
	return 0, fmt.Errorf("no free port for %s near %d (also tried +%d and +%d)", target, preferred, stride, 2*stride)
}
