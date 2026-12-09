package cliupdate

import (
	"errors"
	"os"
	"testing"
)

func TestApplyAndReexecRestartsOnceAfterAnUpdate(t *testing.T) {
	t.Setenv("AP_CLI_DISABLE_AUTO_UPDATE", "")
	t.Setenv(updatedEnv, "")
	restarts := 0
	applyAndReexec(func() (bool, error) { return true, nil }, func() error {
		restarts++
		return nil
	})
	if restarts != 1 {
		t.Fatalf("restarts = %d", restarts)
	}
}

func TestApplyAndReexecSkipsWhenCurrent(t *testing.T) {
	t.Setenv("AP_CLI_DISABLE_AUTO_UPDATE", "")
	t.Setenv(updatedEnv, "")
	applyAndReexec(func() (bool, error) { return false, nil }, func() error {
		t.Fatal("restart")
		return nil
	})
}

func TestApplyAndReexecSkipsAfterRestart(t *testing.T) {
	t.Setenv(updatedEnv, "1")
	applyAndReexec(func() (bool, error) {
		t.Fatal("replace")
		return false, nil
	}, func() error {
		t.Fatal("restart")
		return nil
	})
}

func TestApplyAndReexecContinuesWhenTheManifestFails(t *testing.T) {
	t.Setenv("AP_CLI_DISABLE_AUTO_UPDATE", "")
	t.Setenv(updatedEnv, "")
	applyAndReexec(func() (bool, error) {
		return false, errors.New("offline")
	}, func() error {
		t.Fatal("restart")
		return nil
	})
}

func TestApplyAndReexecHonorsTheDisableSwitch(t *testing.T) {
	t.Setenv("AP_CLI_DISABLE_AUTO_UPDATE", "1")
	t.Setenv(updatedEnv, "")
	applyAndReexec(func() (bool, error) {
		t.Fatal("replace")
		return false, nil
	}, nil)
}

func TestRestartEnvIsSetByTheChildOnly(t *testing.T) {
	if os.Getenv(updatedEnv) == "1" && os.Getenv("AP_CLI_DISABLE_AUTO_UPDATE") == "1" {
		t.Fatal("flags leaked")
	}
}
