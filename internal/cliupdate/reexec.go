package cliupdate

import (
	"os"

	"github.com/MainPath-AI/mainpath-cli/internal/cliinstall"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

const updatedEnv = "AP_CLI_UPDATED"

// ApplyAndReexec installs a newer CLI and restarts the current command with
// the same arguments. A failed version check keeps the command on this binary.
func ApplyAndReexec(current CurrentVersion) {
	if cliinstall.UsesHomebrew() {
		return
	}
	applyAndReexec(func() (bool, error) {
		return ReplaceIfNewer(current, os.Getenv("AP_CLI_VERSION_URL"))
	}, restartCurrentProcess)
}

func applyAndReexec(replace func() (bool, error), restart func() error) {
	if os.Getenv("AP_CLI_DISABLE_AUTO_UPDATE") == "1" || os.Getenv(updatedEnv) == "1" {
		return
	}
	replaced, err := replace()
	if err != nil {
		output.Warn("Could not update the CLI: %v", err)
		return
	}
	if !replaced {
		return
	}
	output.Info("Restarting with the updated CLI...")
	if err := restart(); err != nil {
		output.Warn("Updated the CLI but could not restart this command: %v", err)
	}
}
