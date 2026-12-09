//go:build windows

package cliupdate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func restartCurrentProcess() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil && resolved != "" {
		exe = resolved
	}
	cmd := exec.Command(exe, os.Args[1:]...)
	cmd.Env = restartEnv()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			os.Exit(exitErr.ExitCode())
		}
		return err
	}
	os.Exit(0)
	return nil
}

func restartEnv() []string {
	env := os.Environ()
	out := make([]string, 0, len(env)+1)
	for _, entry := range env {
		if strings.HasPrefix(entry, updatedEnv+"=") {
			continue
		}
		out = append(out, entry)
	}
	return append(out, updatedEnv+"=1")
}
