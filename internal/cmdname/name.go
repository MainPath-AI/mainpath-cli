package cmdname

import (
	"os"
	"path/filepath"
	"strings"
)

// Default is the canonical command on every platform.
func Default() string {
	return "mainpath"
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

// Run formats a command line with the canonical executable name.
func Run(args string) string {
	args = strings.TrimSpace(args)
	if args == "" {
		return Default()
	}
	return Default() + " " + args
}
