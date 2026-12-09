package cmdname

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Default is the command users should type. PowerShell already binds mp to
// Move-ItemProperty, so Windows uses mainpath. macOS and Linux keep mp.
func Default() string {
	if runtime.GOOS == "windows" {
		return "mainpath"
	}
	return "mp"
}

// NameFromExecutable maps an executable path to the command name in help text.
func NameFromExecutable(path string) string {
	normalized := strings.ReplaceAll(path, "\\", "/")
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(normalized), ".exe"))
	switch base {
	case "ap", "mp", "mainpath":
		return base
	default:
		return Default()
	}
}

// Current is the command name the user typed. ap stays valid when the binary
// or a symlink is invoked under that name.
func Current() string {
	if len(os.Args) == 0 {
		return Default()
	}
	return NameFromExecutable(os.Args[0])
}

// Run formats a command line with the platform command, for example
// "mainpath login" on Windows and "mp login" elsewhere.
func Run(args string) string {
	args = strings.TrimSpace(args)
	if args == "" {
		return Default()
	}
	return Default() + " " + args
}
