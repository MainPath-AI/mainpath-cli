//go:build windows

package remotedev

import (
	"context"
	"os/exec"
	"strconv"
)

func configureCodeServerProcess(command *exec.Cmd) {}
func stopCodeServerProcess(ctx context.Context, command *exec.Cmd, done <-chan struct{}) error {
	if command.Process == nil {
		return nil
	}
	select {
	case <-done:
		return nil
	default:
	}
	if err := exec.CommandContext(ctx, "taskkill", "/PID", strconv.Itoa(command.Process.Pid), "/T", "/F").Run(); err != nil {
		return err
	}
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
