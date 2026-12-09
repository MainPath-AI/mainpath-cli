package remotedev

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func tunnelHTTPResponse(t *testing.T, upstream string, client *http.Client, message map[string]any) map[string]any {
	t.Helper()
	answered := make(chan map[string]any, 1)
	release := make(chan struct{})
	defer close(release)
	gateway := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{InsecureSkipVerify: true})
		if err != nil {
			t.Errorf("accept: %v", err)
			return
		}
		defer conn.Close(websocket.StatusNormalClosure, "done")
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		raw, _ := json.Marshal(message)
		if err := conn.Write(ctx, websocket.MessageText, raw); err != nil {
			t.Errorf("send HTTP request: %v", err)
			return
		}
		_, raw, err = conn.Read(ctx)
		if err != nil {
			t.Errorf("read HTTP response: %v", err)
			return
		}
		var response map[string]any
		if err := json.Unmarshal(raw, &response); err != nil {
			t.Errorf("decode HTTP response: %v", err)
			return
		}
		answered <- response
		<-release
	}))
	t.Cleanup(gateway.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	done := make(chan error, 1)
	go func() {
		done <- Run(ctx, Config{BackendURL: gateway.URL, WorkspaceID: "ws-1", AgentToken: "fixture-agent-token", Upstream: upstream, HTTP: client})
	}()
	t.Cleanup(func() {
		cancel()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Error("agent did not stop after cancellation")
		}
	})
	select {
	case response := <-answered:
		return response
	case err := <-done:
		t.Fatalf("agent stopped before replying: %v", err)
	case <-ctx.Done():
		t.Fatal("agent did not reply to HTTP request")
	}
	return nil
}

func TestAgentForwardsCodeServerFolderRedirectToBrowser(t *testing.T) {
	const location = "./?folder=/workspace/managed-hosting-demo"
	var requests atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Query().Get("folder") != "" {
			_, _ = io.WriteString(w, "editor HTML after the redirect")
			return
		}
		if r.URL.RawQuery != "open=1" || r.Method != http.MethodGet {
			t.Errorf("upstream request = %s %s", r.Method, r.URL)
		}
		w.Header().Set("Location", location)
		w.Header().Set("X-Upstream", "code-server")
		w.WriteHeader(http.StatusFound)
		_, _ = io.WriteString(w, "select the project folder")
	}))
	t.Cleanup(upstream.Close)
	response := tunnelHTTPResponse(t, upstream.URL, nil, map[string]any{
		"type": "http", "id": "folder", "method": "GET", "path": "/project/managed-hosting-demo/?open=1",
	})
	if response["status"] != float64(http.StatusFound) {
		t.Fatalf("status = %v, want original 302", response["status"])
	}
	headers := stringMap(response["headers"])
	if headers["Location"] != location || headers["X-Upstream"] != "code-server" {
		t.Fatalf("redirect headers = %v", headers)
	}
	body, err := base64.StdEncoding.DecodeString(stringField(response, "body"))
	if err != nil || string(body) != "select the project folder" {
		t.Fatalf("redirect body = %q, %v", body, err)
	}
	if requests.Load() != 1 {
		t.Fatalf("agent followed the browser redirect: %d upstream requests", requests.Load())
	}
}

func TestAgentDoesNotFollowCrossOrigin307WithBrowserHeaders(t *testing.T) {
	var destinationRequests atomic.Int32
	destination := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		destinationRequests.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(destination.Close)
	location := destination.URL + "/must-not-follow?folder=private"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.Method != http.MethodPost || string(body) != "editor request" || r.Header.Get("X-Browser-Token") != "fixture-browser-token" {
			t.Errorf("original request was changed: method=%s body=%q browser header=%q", r.Method, body, r.Header.Get("X-Browser-Token"))
		}
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusTemporaryRedirect)
	}))
	t.Cleanup(upstream.Close)
	response := tunnelHTTPResponse(t, upstream.URL, nil, map[string]any{
		"type": "http", "id": "temporary", "method": "POST", "path": "/save?revision=1",
		"headers": map[string]string{"X-Browser-Token": "fixture-browser-token"},
		"body":    base64.StdEncoding.EncodeToString([]byte("editor request")),
	})
	if response["status"] != float64(http.StatusTemporaryRedirect) || stringMap(response["headers"])["Location"] != location {
		t.Fatalf("original 307 was not forwarded: %v", response)
	}
	if destinationRequests.Load() != 0 {
		t.Fatal("agent sent the browser request to the redirect destination")
	}
}

func TestAgentPreservesInjectedTLSClientWithoutChangingItsRedirectPolicy(t *testing.T) {
	upstream := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/target" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.Header().Set("Location", "/target")
		w.WriteHeader(http.StatusFound)
	}))
	t.Cleanup(upstream.Close)
	client := upstream.Client()
	client.Timeout = 2 * time.Second
	var callerRedirects atomic.Int32
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		callerRedirects.Add(1)
		return nil
	}
	response := tunnelHTTPResponse(t, upstream.URL, client, map[string]any{
		"type": "http", "id": "tls", "method": "GET", "path": "/",
	})
	if response["status"] != float64(http.StatusFound) || callerRedirects.Load() != 0 {
		t.Fatalf("proxy changed TLS transport or followed redirect: status=%v redirects=%d", response["status"], callerRedirects.Load())
	}
	if client.Timeout != 2*time.Second {
		t.Fatal("injected client timeout was changed")
	}
	callerResponse, err := client.Get(upstream.URL + "/caller")
	if err != nil {
		t.Fatal(err)
	}
	defer callerResponse.Body.Close()
	if callerResponse.StatusCode != http.StatusNoContent || callerRedirects.Load() != 1 {
		t.Fatalf("caller's redirect policy was changed: status=%d redirects=%d", callerResponse.StatusCode, callerRedirects.Load())
	}
}
