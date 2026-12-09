package cmd

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetryUntilSuccessRetriesThenSucceeds(t *testing.T) {
	attempts := 0
	err := retryUntilSuccess(context.Background(), time.Millisecond, func(context.Context) error {
		attempts++
		if attempts < 3 {
			return errors.New("not yet")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if attempts != 3 {
		t.Fatalf("attempts = %d, want 3", attempts)
	}
}

func TestRetryUntilSuccessStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := retryUntilSuccess(ctx, time.Second, func(context.Context) error {
		called = true
		return errors.New("nope")
	})
	if err == nil {
		t.Fatal("expected cancellation")
	}
	if called {
		t.Fatal("fn ran after cancel")
	}
}
