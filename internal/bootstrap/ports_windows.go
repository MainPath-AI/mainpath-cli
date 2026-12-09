//go:build windows

package bootstrap

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
)

var netstatListenPIDRe = regexp.MustCompile(`^\s*TCP\s+\S+:(\d+)\s+\S+\s+LISTENING\s+(\d+)\s*$`)

func portListeningPIDs(port int) ([]string, error) {
	if port < 1 || port > 65535 {
		return nil, fmt.Errorf("invalid port: %d", port)
	}
	if executil.CommandExists("powershell.exe") {
		script := fmt.Sprintf(
			`$p = Get-NetTCPConnection -LocalPort %d -State Listen -ErrorAction SilentlyContinue | Select-Object -ExpandProperty OwningProcess -Unique; if ($p) { $p -join ' ' }`,
			port,
		)
		out, err := executil.RunCapture("", "powershell.exe", "-NoProfile", "-Command", script)
		if err == nil {
			if pids := uniquePIDs(splitPIDs(out)); len(pids) > 0 {
				return pids, nil
			}
		}
	}
	if executil.CommandExists("netstat") {
		out, err := executil.RunCapture("", "netstat", "-ano")
		if err != nil {
			return nil, nil
		}
		return uniquePIDs(parseNetstatListeningPIDs(out, port)), nil
	}
	return nil, nil
}

func parseNetstatListeningPIDs(out string, port int) []string {
	portSuffix := fmt.Sprintf(":%d", port)
	var pids []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimRight(line, "\r")
		m := netstatListenPIDRe.FindStringSubmatch(line)
		if len(m) != 3 {
			continue
		}
		if m[1] != fmt.Sprintf("%d", port) {
			continue
		}
		if !strings.Contains(m[0], portSuffix) {
			continue
		}
		pids = append(pids, m[2])
	}
	return pids
}

func uniquePIDs(pids []string) []string {
	seen := make(map[string]struct{}, len(pids))
	var unique []string
	for _, pid := range pids {
		pid = strings.TrimSpace(pid)
		if pid == "" {
			continue
		}
		if _, ok := seen[pid]; ok {
			continue
		}
		seen[pid] = struct{}{}
		unique = append(unique, pid)
	}
	return unique
}

func describePID(pid string) {
	out, _ := executil.RunCapture("", "tasklist", "/FI", fmt.Sprintf("PID eq %s", pid))
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(strings.TrimRight(line, "\r"))
		if line == "" || strings.HasPrefix(line, "Image Name") || strings.HasPrefix(line, "===") {
			continue
		}
		fmt.Fprintln(os.Stderr, line)
		return
	}
	fmt.Fprintf(os.Stderr, "PID %s\n", pid)
}

func killPID(pid string) {
	_, _ = executil.RunCapture("", "taskkill", "/PID", pid, "/F")
}
