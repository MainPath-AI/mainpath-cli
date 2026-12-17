package cliupdate

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/cliinstall"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

const checkInterval = time.Hour

var scheduleOnce sync.Once

func MaybeScheduleBackgroundCheck(current CurrentVersion) {
	if os.Getenv("AP_CLI_DISABLE_AUTO_UPDATE") == "1" || cliinstall.UsesHomebrew() {
		return
	}
	scheduleOnce.Do(func() {
		go backgroundCheckLoop(current)
	})
}

func backgroundCheckLoop(current CurrentVersion) {
	runBackgroundCheck(current)
	ticker := time.NewTicker(checkInterval)
	defer ticker.Stop()
	for range ticker.C {
		runBackgroundCheck(current)
	}
}

func runBackgroundCheck(current CurrentVersion) {
	state, err := loadCheckState()
	if err == nil && time.Since(state.LastCheckedAt) < checkInterval {
		return
	}
	_ = saveCheckState(checkState{LastCheckedAt: time.Now()})

	manifestURL := os.Getenv("AP_CLI_VERSION_URL")
	manifest, available, err := Check(current, manifestURL)
	if err != nil {
		return
	}
	if available {
		output.Info("A new MainPath CLI release is available (%s, current %s). Run: %s", manifest.Label(), current.Label(), cmdname.Run("cli-update update-now"))
	}
}

type checkState struct {
	LastCheckedAt time.Time
}

func statePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "ap", "update-check.state"), nil
}

func loadCheckState() (checkState, error) {
	path, err := statePath()
	if err != nil {
		return checkState{}, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return checkState{}, err
	}
	parsed, err := time.Parse(time.RFC3339, string(data))
	if err != nil {
		return checkState{}, err
	}
	return checkState{LastCheckedAt: parsed}, nil
}

func saveCheckState(state checkState) error {
	path, err := statePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(state.LastCheckedAt.Format(time.RFC3339)), 0o644)
}
