package remotedev

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestAgentForwardsLargeEditorWebSocketMessagesWithoutClosing(t *testing.T) {
	for _, tc := range []struct {
		name string
		kind websocket.MessageType
		size int
	}{
		{"text-64KiB", websocket.MessageText, 64 << 10},
		{"binary-64KiB", websocket.MessageBinary, 64 << 10},
		{"text-256KiB", websocket.MessageText, 256 << 10},
		{"binary-256KiB", websocket.MessageBinary, 256 << 10},
	} {
		t.Run(tc.name, func(t *testing.T) {
			large := bytes.Repeat([]byte("x"), tc.size)
			upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
				if err != nil {
					t.Errorf("upstream accept: %v", err)
					return
				}
				defer conn.CloseNow()
				ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
				defer cancel()
				if err := conn.Write(ctx, tc.kind, large); err != nil {
					return // The gateway assertion reports any premature close.
				}
				kind, small, err := conn.Read(ctx)
				if err != nil {
					return
				}
				if kind != websocket.MessageText || string(small) != "still connected" {
					t.Errorf("small roundtrip request = %d %q", kind, small)
					return
				}
				_ = conn.Write(ctx, websocket.MessageText, []byte("ack:still connected"))
				_, _, _ = conn.Read(ctx) // Wait for the explicit tunnel ws_close.
			}))
			t.Cleanup(upstream.Close)

			completed := make(chan error, 1)
			release := make(chan struct{})
			defer close(release)
			gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
				if err != nil {
					completed <- err
					return
				}
				defer conn.CloseNow()
				conn.SetReadLimit(readLimit)
				ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
				defer cancel()
				write := func(message map[string]any) error {
					raw, err := json.Marshal(message)
					if err != nil {
						return err
					}
					return conn.Write(ctx, websocket.MessageText, raw)
				}
				read := func(want string) (map[string]any, error) {
					_, raw, err := conn.Read(ctx)
					if err != nil {
						return nil, err
					}
					var message map[string]any
					if err := json.Unmarshal(raw, &message); err != nil {
						return nil, err
					}
					if message["type"] != want {
						return nil, fmt.Errorf("want %s, received %v after upstream %d-byte message", want, message["type"], tc.size)
					}
					return message, nil
				}
				completed <- func() error {
					if err := write(map[string]any{"type": "ws_connect", "id": "editor", "path": "/project/demo/stable-build"}); err != nil {
						return err
					}
					if _, err := read("ws_open"); err != nil {
						return err
					}
					message, err := read("ws_frame")
					if err != nil {
						return err
					}
					payload, err := base64.StdEncoding.DecodeString(stringField(message, "payload"))
					wantOpcode := "binary"
					if tc.kind == websocket.MessageText {
						wantOpcode = "text"
					}
					if err != nil || message["opcode"] != wantOpcode || !bytes.Equal(payload, large) {
						return fmt.Errorf("large message changed: opcode=%v length=%d decode=%v", message["opcode"], len(payload), err)
					}
					if err := write(map[string]any{"type": "ws_frame", "id": "editor", "opcode": "text", "payload": base64.StdEncoding.EncodeToString([]byte("still connected"))}); err != nil {
						return err
					}
					message, err = read("ws_frame")
					if err != nil {
						return err
					}
					payload, err = base64.StdEncoding.DecodeString(stringField(message, "payload"))
					if err != nil || message["opcode"] != "text" || string(payload) != "ack:still connected" {
						return fmt.Errorf("small roundtrip changed: opcode=%v payload=%q decode=%v", message["opcode"], payload, err)
					}
					if err := write(map[string]any{"type": "ping"}); err != nil {
						return err
					}
					if _, err := read("pong"); err != nil {
						return err
					}
					return write(map[string]any{"type": "ws_close", "id": "editor"})
				}()
				<-release
			}))
			t.Cleanup(gateway.Close)
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			done := make(chan error, 1)
			go func() {
				done <- Run(ctx, Config{BackendURL: gateway.URL, WorkspaceID: "ws-1", AgentToken: "fixture-token", Upstream: upstream.URL})
			}()
			t.Cleanup(func() {
				cancel()
				select {
				case <-done:
				case <-time.After(5 * time.Second):
					t.Error("agent did not stop")
				}
			})
			select {
			case err := <-completed:
				if err != nil {
					t.Fatal(err)
				}
			case err := <-done:
				t.Fatalf("agent stopped before large-message roundtrip: %v", err)
			case <-ctx.Done():
				t.Fatal("large-message roundtrip timed out")
			}
		})
	}
}
