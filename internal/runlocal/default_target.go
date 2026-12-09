package runlocal

import (
	"fmt"
	"io"
	"runtime"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/devices"
)

type appTarget struct {
	target string
	device devices.Device
}

func SelectDefaultAppTarget(cfg *config.RunLocal, input io.Reader, output io.Writer, interactive bool) ([]string, bool, error) {
	return selectDefaultAppTarget(cfg, input, output, interactive, runtime.GOOS, devices.ListForRunTarget)
}

func selectDefaultAppTarget(cfg *config.RunLocal, input io.Reader, output io.Writer, interactive bool, goos string, listDevices func(string) ([]devices.Device, error)) ([]string, bool, error) {
	if validateAppTarget(cfg, "chrome") == nil {
		return []string{"chrome"}, true, nil
	}

	var choices []appTarget
	desktopTarget := map[string]string{"darwin": "macos", "windows": "windows", "linux": "linux"}[goos]
	if desktopTarget != "" && validateAppTarget(cfg, desktopTarget) == nil {
		choices = append(choices, appTarget{target: desktopTarget})
	}
	for _, target := range []string{"ios-simulator", "ios-device", "android-emulator", "android-device"} {
		if validateAppTarget(cfg, target) != nil || (strings.HasPrefix(target, "ios-") && goos != "darwin") {
			continue
		}
		devices, err := listDevices(target)
		if err != nil {
			fmt.Fprintf(output, "Unable to list %s: %v\n", target, err)
			continue
		}
		for _, device := range devices {
			choices = append(choices, appTarget{target: target, device: device})
		}
	}

	switch len(choices) {
	case 0:
		return nil, false, fmt.Errorf("no compatible run target found; use mp devices list to see available devices")
	case 1:
		return choices[0].args(), false, nil
	}

	fmt.Fprintln(output, "Choose where to run the app:")
	for i, choice := range choices {
		fmt.Fprintf(output, "  %d. %s %s\n", i+1, choice.device.Name, strings.Join(choice.args(), " "))
	}
	if !interactive {
		return nil, false, fmt.Errorf("multiple run targets are available; pass a target and device explicitly")
	}
	fmt.Fprint(output, "Enter a number: ")
	var selected int
	if _, err := fmt.Fscanln(input, &selected); err != nil || selected < 1 || selected > len(choices) {
		return nil, false, fmt.Errorf("select a run target from 1 to %d", len(choices))
	}
	return choices[selected-1].args(), false, nil
}

func (choice appTarget) args() []string {
	if choice.device.ID == "" {
		return []string{choice.target}
	}
	return []string{choice.target, choice.device.ID}
}
