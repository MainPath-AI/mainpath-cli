package remotedev

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// The public workspace URL stays "Remote-Entwicklung offline" (HTTP 503)
// until an agent answers the tunnel. This test is that agent: ping, then an
// HTTP request that must reach the local upstream.
func TestAgentKeepsRemoteDevelopmentOnline(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/health" {
			t.Errorf("upstream path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "text/plain")
		_, _ = io.WriteString(w, "remote-dev-ready")
	}))
	t.Cleanup(upstream.Close)

	answered := make(chan map[string]any, 2)
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("X-Workspace-Agent-Token"); got != "token-1" {
			t.Errorf("agent token %q", got)
		}
		if r.URL.Query().Get("workspaceId") != "ws-1" {
			t.Errorf("workspace id %q", r.URL.Query().Get("workspaceId"))
		}
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "done")
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"ping"}`))
		_ = conn.Write(ctx, websocket.MessageText, []byte(`{"type":"http","id":"req-1","method":"GET","path":"/health"}`))
		for range 2 {
			_, raw, err := conn.Read(ctx)
			if err != nil {
				t.Errorf("read: %v", err)
				return
			}
			var message map[string]any
			if err := json.Unmarshal(raw, &message); err != nil {
				t.Errorf("json: %v", err)
				return
			}
			answered <- message
		}
	}))
	t.Cleanup(gateway.Close)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Config{
			BackendURL:  gateway.URL,
			WorkspaceID: "ws-1",
			AgentToken:  "token-1",
			Upstream:    upstream.URL,
		})
	}()

	var sawPong bool
	var sawReady bool
	timeout := time.After(4 * time.Second)
	for !(sawPong && sawReady) {
		select {
		case message := <-answered:
			switch message["type"] {
			case "pong":
				sawPong = true
			case "http_response":
				if message["status"] != float64(200) {
					t.Fatalf("status %#v", message["status"])
				}
				body, _ := message["body"].(string)
				raw, err := base64.StdEncoding.DecodeString(body)
				if err != nil {
					t.Fatal(err)
				}
				if string(raw) != "remote-dev-ready" {
					t.Fatalf("body %q", raw)
				}
				sawReady = true
			default:
				t.Fatalf("unexpected message %#v", message)
			}
		case err := <-done:
			t.Fatalf("agent stopped early: %v", err)
		case <-timeout:
			t.Fatal("timed out waiting for pong and proxied /health")
		}
	}
	cancel()
}

func TestRunRequiresCredentials(t *testing.T) {
	err := Run(context.Background(), Config{})
	if err == nil {
		t.Fatal("expected missing credentials to fail before dialing")
	}
}
