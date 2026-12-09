package bootstrap

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWithAsdfInstallLockSerializesConcurrentCalls(t *testing.T) {
	if testing.Short() {
		t.Skip("short mode")
	}

	var active int32
	var maxActive int32
	var wg sync.WaitGroup

	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			err := withAsdfInstallLock(func() error {
				current := atomic.AddInt32(&active, 1)
				for {
					prev := atomic.LoadInt32(&maxActive)
					if current <= prev || atomic.CompareAndSwapInt32(&maxActive, prev, current) {
						break
					}
				}
				time.Sleep(50 * time.Millisecond)
				atomic.AddInt32(&active, -1)
				return nil
			})
			if err != nil {
				t.Errorf("withAsdfInstallLock() error = %v", err)
			}
		}()
	}

	wg.Wait()
	if maxActive > 1 {
		t.Fatalf("maxActive = %d, want 1", maxActive)
	}
}
