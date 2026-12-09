package bootstrap

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"golang.org/x/term"
)

func PortListening(port int) (bool, error) {
	pids, err := portListeningPIDs(port)
	if err != nil {
		return false, err
	}
	return len(pids) > 0, nil
}

func EnsurePortAvailable(port int) error {
	pids, err := portListeningPIDs(port)
	if err != nil {
		return err
	}
	if len(pids) == 0 {
		return nil
	}
	output.Warn("Port %d is already in use locally.", port)
	output.Info("Process(es) using port %d:", port)
	for _, pid := range pids {
		describePID(pid)
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		output.Die(1, "Port %d is in use and stdin is not interactive. Aborting.", port)
	}
	fmt.Fprintf(os.Stderr, "Kill process(es) and continue? [y/N] ")
	reader := bufio.NewReader(os.Stdin)
	answer, _ := reader.ReadString('\n')
	answer = strings.TrimSpace(strings.ToLower(answer))
	if answer != "y" && answer != "yes" {
		output.Die(1, "Aborted because port %d is still in use.", port)
	}
	for _, pid := range pids {
		output.Info("Killing PID %s...", pid)
		killPID(pid)
	}
	time.Sleep(500 * time.Millisecond)
	remaining, _ := portListeningPIDs(port)
	if len(remaining) > 0 {
		output.Die(1, "Port %d is still in use after kill attempt.", port)
	}
	output.Info("Port %d is now available.", port)
	return nil
}

func splitPIDs(out string) []string {
	var pids []string
	for _, line := range strings.Split(out, "\n") {
		for _, field := range strings.Fields(line) {
			field = strings.TrimSpace(field)
			if field != "" {
				pids = append(pids, field)
			}
		}
	}
	return pids
}

func NPMInstallNeeded(repoRoot string) bool {
	nm := fmt.Sprintf("%s/node_modules", repoRoot)
	if _, err := os.Stat(nm); os.IsNotExist(err) {
		return true
	}
	pkg, _ := os.Stat(filepathJoin(repoRoot, "package.json"))
	lock, _ := os.Stat(filepathJoin(repoRoot, "package-lock.json"))
	mod, _ := os.Stat(nm)
	if pkg != nil && mod != nil && pkg.ModTime().After(mod.ModTime()) {
		return true
	}
	if lock != nil && mod != nil && lock.ModTime().After(mod.ModTime()) {
		return true
	}
	return false
}

func NPMInstall(repoRoot string, force bool) error {
	if !force && !NPMInstallNeeded(repoRoot) {
		output.Info("Dependencies already up to date, skipping npm install")
		return nil
	}
	output.Info("Installing dependencies...")
	return ExecNPM(repoRoot, "install", "--no-fund", "--no-audit")
}

func filepathJoin(a, b string) string {
	return fmt.Sprintf("%s/%s", strings.TrimRight(a, "/"), b)
}
