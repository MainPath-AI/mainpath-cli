//go:build !windows

package bootstrap

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

func portListeningPIDs(port int) ([]string, error) {
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid port: %d", port)
	}
	if platform.IsMacOS() || platform.IsLinux() {
		if executil.CommandExists("lsof") {
			out, err := executil.RunCapture("", "lsof", "-nP", fmt.Sprintf("-iTCP:%d", port), "-sTCP:LISTEN", "-t")
			if err != nil {
				return nil, nil
			}
			pids := splitPIDs(out)
			if len(pids) > 0 {
				return pids, nil
			}
			out, err = executil.RunCapture("", "lsof", "-nP", "-i", fmt.Sprintf(":%d", port), "-t")
			if err != nil {
				return nil, nil
			}
			return splitPIDs(out), nil
		}
	}
	return nil, nil
}

func describePID(pid string) {
	if platform.IsMacOS() || platform.IsLinux() {
		out, _ := executil.RunCapture("", "ps", "-p", pid, "-o", "pid=,comm=,args=")
		if strings.TrimSpace(out) != "" {
			fmt.Fprintln(os.Stderr, strings.TrimSpace(out))
			return
		}
	}
	fmt.Fprintf(os.Stderr, "PID %s\n", pid)
}

func killPID(pid string) {
	if platform.IsMacOS() || platform.IsLinux() {
		_, _ = executil.RunCapture("", "kill", pid)
		if n, err := strconv.Atoi(pid); err == nil {
			proc, _ := os.FindProcess(n)
			if proc != nil {
				_ = proc.Kill()
			}
		}
	}
}
