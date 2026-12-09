package provisioning

import (
	"context"
	"fmt"
	"time"
)

const (
	DefaultInterval = 5 * time.Second
	DefaultTimeout  = 30 * time.Minute
)

type ResolveFunc func(ctx context.Context) (Status, error)

type WatchOptions struct {
	Interval time.Duration
	Timeout  time.Duration
	OnUpdate func(Status)
}

// Watch polls resolve until a terminal status, timeout, or context cancel.
func Watch(ctx context.Context, resolve ResolveFunc, opts WatchOptions) (Status, error) {
	if opts.Interval <= 0 {
		opts.Interval = DefaultInterval
	}
	if opts.Timeout <= 0 {
		opts.Timeout = DefaultTimeout
	}
	if resolve == nil {
		return Status{}, fmt.Errorf("resolve function is required")
	}

	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	status, err := resolve(ctx)
	if err != nil {
		return Status{}, err
	}
	if opts.OnUpdate != nil {
		opts.OnUpdate(status)
	}
	if IsTerminal(status.State) {
		return status, terminalError(status)
	}

	ticker := time.NewTicker(opts.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			if ctx.Err() == context.DeadlineExceeded {
				return status, fmt.Errorf("timed out waiting for setup to finish")
			}
			return status, ctx.Err()
		case <-ticker.C:
			next, err := resolve(ctx)
			if err != nil {
				return status, err
			}
			status = next
			if opts.OnUpdate != nil {
				opts.OnUpdate(status)
			}
			if IsTerminal(status.State) {
				return status, terminalError(status)
			}
		}
	}
}

func terminalError(status Status) error {
	if status.State == StateFailed {
		return fmt.Errorf("%s", status.Message)
	}
	return nil
}
