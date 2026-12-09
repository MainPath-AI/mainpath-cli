//go:build !windows

package bootstrap

import (
	"fmt"
	"os/exec"
)

func ResolveExecutable(tool string) (string, error) {
	if p, err := exec.LookPath(tool); err == nil {
		return p, nil
	}
	return "", fmt.Errorf("not found: %s", tool)
}

func ResolveTool(_ string, tool string) (string, error) {
	return ResolveExecutable(tool)
}

func CommandExists(tool string) bool {
	_, err := ResolveExecutable(tool)
	return err == nil
}
