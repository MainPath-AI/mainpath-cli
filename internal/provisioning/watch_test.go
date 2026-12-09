package provisioning

import (
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestWatchSucceeds(t *testing.T) {
	var calls atomic.Int32
	status, err := Watch(context.Background(), func(context.Context) (Status, error) {
		n := calls.Add(1)
		if n < 3 {
			return MapRawStatus(SubjectProject, "p1", "", PhaseCreating, "running", ""), nil
		}
		return MapRawStatus(SubjectProject, "p1", "", PhaseCreating, "success", ""), nil
	}, WatchOptions{Interval: 5 * time.Millisecond, Timeout: time.Second})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	if status.State != StateSucceeded {
		t.Fatalf("state=%s", status.State)
	}
	if calls.Load() < 3 {
		t.Fatalf("expected at least 3 polls, got %d", calls.Load())
	}
}

func TestWatchDefaultIntervalConstant(t *testing.T) {
	if DefaultInterval != 5*time.Second {
		t.Fatalf("DefaultInterval=%v want 5s", DefaultInterval)
	}
	if DefaultTimeout != 30*time.Minute {
		t.Fatalf("DefaultTimeout=%v want 30m", DefaultTimeout)
	}
}

func TestWatchFailedReturnsError(t *testing.T) {
	_, err := Watch(context.Background(), func(context.Context) (Status, error) {
		return MapRawStatus(SubjectProject, "p1", "", PhaseUpdating, "failed", ""), nil
	}, WatchOptions{Interval: time.Millisecond, Timeout: time.Second})
	if err == nil {
		t.Fatal("expected error on failed setup")
	}
}

func TestWatchIdleIsTerminalOK(t *testing.T) {
	status, err := Watch(context.Background(), func(context.Context) (Status, error) {
		return IdleStatus(SubjectWorkspace, "w1"), nil
	}, WatchOptions{Interval: time.Millisecond, Timeout: time.Second})
	if err != nil {
		t.Fatalf("idle should not error: %v", err)
	}
	if status.State != StateIdle {
		t.Fatalf("state=%s", status.State)
	}
}
