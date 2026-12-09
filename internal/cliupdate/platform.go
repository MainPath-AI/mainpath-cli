package cliupdate

import (
	"fmt"
	"runtime"
)

func PlatformKey() (string, error) {
	switch runtime.GOOS {
	case "darwin":
		switch runtime.GOARCH {
		case "arm64":
			return "darwin_arm64", nil
		case "amd64":
			return "darwin_amd64", nil
		}
	case "linux":
		switch runtime.GOARCH {
		case "amd64":
			return "linux_amd64", nil
		case "arm64":
			return "linux_arm64", nil
		}
	case "windows":
		if runtime.GOARCH == "amd64" {
			return "windows_amd64", nil
		}
	}
	return "", fmt.Errorf("unsupported platform %s/%s", runtime.GOOS, runtime.GOARCH)
}
