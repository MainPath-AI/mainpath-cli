package platform

import (
	"os"
	"runtime"
	"strings"
)

type OS int

const (
	OSUnix OS = iota
	OSWindows
)

func Current() OS {
	if IsWindows() {
		return OSWindows
	}
	return OSUnix
}

func IsWindows() bool {
	if runtime.GOOS == "windows" {
		return true
	}
	switch strings.ToUpper(os.Getenv("OS")) {
	case "WINDOWS_NT":
		return true
	}
	if os.Getenv("MSYSTEM") != "" {
		return true
	}
	return false
}

func IsMacOS() bool {
	return runtime.GOOS == "darwin"
}

func IsLinux() bool {
	return runtime.GOOS == "linux"
}

func Name() string {
	switch runtime.GOOS {
	case "darwin":
		return "darwin"
	case "windows":
		return "win32"
	case "linux":
		return "linux"
	default:
		return runtime.GOOS
	}
}
