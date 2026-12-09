package remotedev

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestPublicPreviewReconnectsSameTokenAndAcknowledgesOnce(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "preview-resumed")
	}))
	defer upstream.Close()
	var attempts, ready atomic.Int32
	answered := make(chan bool, 1)
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "fixture-token" {
			t.Error("reconnect changed the registration")
		}
		attempt := attempts.Add(1)
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"register_ack"}`))
		if attempt == 1 {
			return // Simulate a lost transport after the registration was claimed.
		}
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"http","id":"resume","method":"GET","path":"/health"}`))
		_, raw, err := conn.Read(ctx)
		if err != nil {
			return
		}
		var message map[string]any
		_ = json.Unmarshal(raw, &message)
		body, _ := base64.StdEncoding.DecodeString(stringField(message, "body"))
		answered <- message["status"] == float64(200) && string(body) == "preview-resumed"
		_, _, _ = conn.Read(ctx)
	}))
	defer gateway.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- RunPublicReady(ctx, gateway.URL, "fixture-token", upstream.URL, func() { ready.Add(1) })
	}()
	select {
	case ok := <-answered:
		if !ok || attempts.Load() != 2 || ready.Load() != 1 {
			t.Fatalf("reconnection failed: ok=%v attempts=%d ready=%d", ok, attempts.Load(), ready.Load())
		}
	case err := <-done:
		t.Fatalf("preview exited before reconnecting: %v", err)
	case <-ctx.Done():
		t.Fatal("preview did not reconnect")
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("preview did not stop promptly")
	}
}

func TestPublicPreviewStopsOnReplacementOrRejectedRegistration(t *testing.T) {
	for _, code := range []websocket.StatusCode{4000, 4001} {
		t.Run(strconv.Itoa(int(code)), func(t *testing.T) {
			var attempts atomic.Int32
			gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				attempts.Add(1)
				conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
				if err == nil {
					_ = conn.Close(code, "fixture-token-must-not-leak")
				}
			}))
			defer gateway.Close()
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			err := RunPublic(ctx, gateway.URL, "fixture-token", "http://localhost:4321")
			if err == nil || attempts.Load() != 1 || strings.Contains(err.Error(), "fixture-token") {
				t.Fatalf("terminal close was retried or leaked its credential: attempts=%d err=%v", attempts.Load(), err)
			}
		})
	}
}

func TestPublicPreviewReconnectsAfterKeepaliveTimeout(t *testing.T) {
	var attempts atomic.Int32
	resumed := make(chan struct{}, 1)
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("token") != "fixture-token" {
			t.Error("keepalive reconnect changed the registration")
		}
		attempt := attempts.Add(1)
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			return
		}
		defer conn.CloseNow()
		if attempt == 1 {
			_ = conn.Close(websocket.StatusTryAgainLater, "keepalive")
			return
		}
		resumed <- struct{}{}
		_, _, _ = conn.Read(r.Context())
	}))
	defer gateway.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- RunPublic(ctx, gateway.URL, "fixture-token", "http://localhost:4321") }()
	select {
	case <-resumed:
		cancel()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	case err := <-done:
		t.Fatalf("keepalive timeout stopped the preview: %v", err)
	case <-ctx.Done():
		t.Fatal("keepalive timeout did not reconnect")
	}
}

func TestPublicPreviewCancelsRetryWithoutLeakingDialURL(t *testing.T) {
	var attempts atomic.Int32
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		attempts.Add(1)
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer gateway.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	started := time.Now()
	if err := RunPublic(ctx, gateway.URL, "fixture-token", "http://localhost:4321"); err != nil {
		t.Fatal("cancellation should stop a transient retry cleanly")
	}
	if attempts.Load() != 1 || time.Since(started) > time.Second {
		t.Fatal("retry did not respect cancellation")
	}
}
