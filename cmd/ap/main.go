package main

import (
	"os"

	"github.com/MainPath-AI/mainpath-cli/internal/cmd"
)

var (
	version = "0.1.0"
	build   = "0"
)

func main() {
	root := cmd.NewRootCmd(version, build)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}
