package runlocal

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/feedback"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func startFeedbackForWebsite(ctx context.Context, rctx *repo.Context, opts Options, port int) context.CancelFunc {
	if !opts.Feedback {
		return func() {}
	}
	active, cancel := context.WithCancel(ctx)
	go func() {
		ready, stop := context.WithTimeout(active, 3*time.Minute)
		defer stop()
		ticker := time.NewTicker(400 * time.Millisecond)
		defer ticker.Stop()
		address := fmt.Sprintf("127.0.0.1:%d", port)
		dial := net.Dialer{Timeout: 300 * time.Millisecond}
		for {
			conn, err := dial.DialContext(ready, "tcp", address)
			if err == nil {
				conn.Close()
				break
			}
			select {
			case <-ready.Done():
				return
			case <-ticker.C:
			}
		}
		identity := sha256.Sum256([]byte(rctx.Config.RepoID + "\x00" + rctx.Root))
		id := fmt.Sprintf("site-%x", identity[:6])
		running, err := feedback.Start(active, id, "http://"+address, "")
		if err != nil {
			if active.Err() == nil {
				output.Warn("Feedback could not start: %v", err)
			}
			return
		}
		output.Info("Feedback (%s): %s", id, running.URL+running.ReviewPath)
	}()
	return cancel
}
