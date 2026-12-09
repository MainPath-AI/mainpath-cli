// Package remotedev is the headless workspace agent used by `mp remote-dev`.
// It speaks the same tunnel as the MainPath Toolbox: a WebSocket to the
// backend that proxies HTTP and WebSocket traffic to a local upstream
// (code-server). Without this connection the public workspace URL returns
// HTTP 503 "Remote-Entwicklung offline".
package remotedev

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"
)

const (
	defaultUpstream = "http://127.0.0.1:8080"
	readLimit       = 32 << 20
)

// Config is everything the agent needs to keep remote development online.
type Config struct {
	BackendURL  string
	WorkspaceID string
	ComputerID  string
	AgentToken  string
	// Upstream is the local code-server, including scheme and host.
	Upstream          string
	HTTP              *http.Client
	ConnectionChanged func(bool)
}

// Run dials the backend tunnel and serves it until ctx is cancelled.
func Run(ctx context.Context, cfg Config) error {
	if strings.TrimSpace(cfg.Upstream) == "" {
		cfg.Upstream = defaultUpstream
	}
	if err := cfg.validate(); err != nil {
		return err
	}
	upstream, err := url.Parse(cfg.Upstream)
	if err != nil {
		return fmt.Errorf("upstream: %w", err)
	}
	client := http.Client{Timeout: 25 * time.Second}
	if cfg.HTTP != nil {
		client = *cfg.HTTP
	}
	// A tunnel forwards redirects to the browser. Following them here loses
	// the browser's URL (including code-server's folder selection) and can
	// send forwarded browser headers to another origin. Keep caller transport
	// settings without changing the injected client itself.
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	dialURL, err := tunnelURLFor(cfg.BackendURL, cfg.WorkspaceID, cfg.ComputerID)
	if err != nil {
		return err
	}
	header := http.Header{}
	if cfg.WorkspaceID != "" {
		header.Set("X-Workspace-Agent-Token", cfg.AgentToken)
	} else {
		header.Set("X-Computer-Agent-Token", cfg.AgentToken)
	}
	conn, _, err := websocket.Dial(ctx, dialURL, &websocket.DialOptions{
		HTTPHeader: header,
	})
	if err != nil {
		return fmt.Errorf("tunnel dial: %w", err)
	}
	defer conn.Close(websocket.StatusNormalClosure, "stop")
	if cfg.ConnectionChanged != nil {
		cfg.ConnectionChanged(true)
		defer cfg.ConnectionChanged(false)
	}
	conn.SetReadLimit(readLimit)

	session := &session{
		conn:     conn,
		upstream: upstream,
		http:     &client,
		sockets:  map[string]*websocket.Conn{},
	}
	defer session.closeAll()
	return session.loop(ctx)
}

// RunPublic dials an anonymous preview tunnel. The caller already created the
// session and prints its public URL. No workspace login is required.
func RunPublic(ctx context.Context, backendURL, token, upstream string) error {
	return RunPublicReady(ctx, backendURL, token, upstream, nil)
}

// RunPublicReady reconnects the same registered preview after transient network
// failures. ready runs once, after the backend acknowledges the registration.
func RunPublicReady(ctx context.Context, backendURL, token, upstream string, ready func()) error {
	if strings.TrimSpace(upstream) == "" {
		upstream = defaultUpstream
	}
	parsedUpstream, err := url.Parse(upstream)
	if err != nil {
		return fmt.Errorf("upstream: %w", err)
	}
	client := http.Client{Timeout: 25 * time.Second}
	client.CheckRedirect = func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}
	dialURL, err := publicTunnelURL(backendURL, token)
	if err != nil {
		return err
	}
	delay := time.Second
	var acknowledged sync.Once
	for ctx.Err() == nil {
		conn, resp, dialErr := websocket.Dial(ctx, dialURL, nil)
		if dialErr != nil {
			// Never include the dial error: its request URL contains the token.
			if resp != nil && publicHandshakeRejected(resp.StatusCode) {
				return fmt.Errorf("preview tunnel rejected (HTTP %d); use mp try --new to create a new address", resp.StatusCode)
			}
		} else {
			conn.SetReadLimit(readLimit)
			s := &session{
				conn: conn, upstream: parsedUpstream, http: &client,
				sockets: map[string]*websocket.Conn{},
				registered: func() {
					delay = time.Second
					acknowledged.Do(func() {
						if ready != nil {
							ready()
						}
					})
				},
			}
			err = s.loop(ctx)
			s.closeAll()
			_ = conn.CloseNow()
			if ctx.Err() != nil {
				return nil
			}
			switch websocket.CloseStatus(err) {
			case websocket.StatusCode(4000):
				return fmt.Errorf("preview is connected by another command; this command stopped")
			case websocket.StatusCode(4001), websocket.StatusPolicyViolation:
				return fmt.Errorf("saved preview registration is no longer available; use mp try --new to create a new address")
			}
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
		if delay < 30*time.Second {
			delay *= 2
			if delay > 30*time.Second {
				delay = 30 * time.Second
			}
		}
	}
	return nil
}

func publicHandshakeRejected(status int) bool {
	switch status {
	case http.StatusBadRequest, http.StatusUnauthorized, http.StatusForbidden, http.StatusNotFound, http.StatusGone:
		return true
	default:
		return false
	}
}

func publicTunnelURL(backendURL, token string) (string, error) {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(backendURL), "/"))
	if err != nil {
		return "", fmt.Errorf("backend URL: %w", err)
	}
	switch parsed.Scheme {
	case "https":
		parsed.Scheme = "wss"
	case "http":
		parsed.Scheme = "ws"
	default:
		return "", fmt.Errorf("backend URL must be http or https")
	}
	if strings.TrimSpace(token) == "" {
		return "", fmt.Errorf("preview token is required")
	}
	parsed.Path = "/try/tunnel"
	parsed.RawQuery = url.Values{"token": {strings.TrimSpace(token)}}.Encode()
	parsed.Fragment = ""
	return parsed.String(), nil
}

func (c Config) validate() error {
	if strings.TrimSpace(c.BackendURL) == "" {
		return fmt.Errorf("backend URL is required")
	}
	if strings.TrimSpace(c.WorkspaceID) == "" && strings.TrimSpace(c.ComputerID) == "" {
		return fmt.Errorf("workspace id or computer id is required")
	}
	if strings.TrimSpace(c.AgentToken) == "" {
		return fmt.Errorf("agent token is required")
	}
	if strings.TrimSpace(c.Upstream) == "" {
		return fmt.Errorf("upstream is required")
	}
	return nil
}

func tunnelURL(backendURL, workspaceID string) (string, error) {
	return tunnelURLFor(backendURL, workspaceID, "")
}

func tunnelURLFor(backendURL, workspaceID, computerID string) (string, error) {
	parsed, err := url.Parse(strings.TrimRight(strings.TrimSpace(backendURL), "/"))
	if err != nil {
		return "", fmt.Errorf("backend URL: %w", err)
	}
	switch parsed.Scheme {
	case "https":
		parsed.Scheme = "wss"
	case "http":
		parsed.Scheme = "ws"
	default:
		return "", fmt.Errorf("backend URL must be http or https")
	}
	parsed.Path = "/remote-development-tunnel"
	if workspaceID != "" {
		parsed.RawQuery = url.Values{"workspaceId": {strings.TrimSpace(workspaceID)}}.Encode()
	} else {
		parsed.RawQuery = url.Values{"computerId": {strings.TrimSpace(computerID)}}.Encode()
	}
	parsed.Fragment = ""
	return parsed.String(), nil
}

type session struct {
	conn       *websocket.Conn
	upstream   *url.URL
	http       *http.Client
	mu         sync.Mutex
	sockets    map[string]*websocket.Conn
	registered func()
}

func (s *session) loop(ctx context.Context) error {
	for {
		_, raw, err := s.conn.Read(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		var message map[string]any
		if err := json.Unmarshal(raw, &message); err != nil {
			continue
		}
		switch message["type"] {
		case "ping":
			_ = s.send(ctx, map[string]any{"type": "pong"})
		case "register_ack":
			if s.registered != nil {
				s.registered()
				s.registered = nil
			}
			continue
		case "http":
			go s.handleHTTP(ctx, message)
		case "ws_connect":
			s.handleWSConnect(ctx, message)
		case "ws_frame":
			s.handleWSFrame(ctx, message)
		case "ws_close":
			s.closeUpstream(stringField(message, "id"))
		}
	}
}

func (s *session) handleHTTP(ctx context.Context, message map[string]any) {
	requestID := stringField(message, "id")
	if requestID == "" {
		return
	}
	method := strings.ToUpper(stringField(message, "method"))
	if method == "" {
		method = http.MethodGet
	}
	target := s.upstream.ResolveReference(&url.URL{Path: "/", RawPath: ""})
	path := stringField(message, "path")
	if path == "" {
		path = "/"
	}
	joined, err := url.Parse(path)
	if err != nil {
		s.replyHTTP(ctx, requestID, http.StatusBadGateway, err.Error())
		return
	}
	if joined.IsAbs() || joined.Host != "" {
		s.replyHTTP(ctx, requestID, http.StatusBadRequest, "relative path required")
		return
	}
	target = s.upstream.ResolveReference(joined)
	var body io.Reader
	if mayHaveBody(method) {
		if encoded := stringField(message, "body"); encoded != "" {
			decoded, err := base64.StdEncoding.DecodeString(encoded)
			if err != nil {
				s.replyHTTP(ctx, requestID, http.StatusBadGateway, err.Error())
				return
			}
			body = strings.NewReader(string(decoded))
		}
	}
	req, err := http.NewRequestWithContext(ctx, method, target.String(), body)
	if err != nil {
		s.replyHTTP(ctx, requestID, http.StatusBadGateway, err.Error())
		return
	}
	for name, value := range stringMap(message["headers"]) {
		if hopByHop(name) {
			continue
		}
		req.Header.Set(name, value)
	}
	resp, err := s.http.Do(req)
	if err != nil {
		s.replyHTTP(ctx, requestID, http.StatusBadGateway, err.Error())
		return
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, readLimit))
	if err != nil {
		s.replyHTTP(ctx, requestID, http.StatusBadGateway, err.Error())
		return
	}
	headers := map[string]string{}
	for name, values := range resp.Header {
		if hopByHop(name) || len(values) == 0 {
			continue
		}
		headers[name] = strings.Join(values, ", ")
	}
	response := map[string]any{
		"type":    "http_response",
		"id":      requestID,
		"status":  resp.StatusCode,
		"headers": headers,
		"end":     true,
	}
	if len(payload) > 0 {
		response["body"] = base64.StdEncoding.EncodeToString(payload)
	}
	_ = s.send(ctx, response)
}

func (s *session) replyHTTP(ctx context.Context, requestID string, status int, message string) {
	_ = s.send(ctx, map[string]any{
		"type":    "http_response",
		"id":      requestID,
		"status":  status,
		"headers": map[string]string{"Content-Type": "text/plain"},
		"body":    base64.StdEncoding.EncodeToString([]byte(message)),
		"end":     true,
	})
}

func (s *session) handleWSConnect(ctx context.Context, message map[string]any) {
	requestID := stringField(message, "id")
	if requestID == "" {
		return
	}
	path := stringField(message, "path")
	if path == "" {
		path = "/"
	}
	upstream := *s.upstream
	switch upstream.Scheme {
	case "https":
		upstream.Scheme = "wss"
	default:
		upstream.Scheme = "ws"
	}
	joined, err := url.Parse(path)
	if err != nil {
		_ = s.send(ctx, map[string]any{"type": "ws_close", "id": requestID, "reason": err.Error()})
		return
	}
	if joined.IsAbs() || joined.Host != "" {
		_ = s.send(ctx, map[string]any{"type": "ws_close", "id": requestID, "reason": "relative path required"})
		return
	}
	target := upstream.ResolveReference(joined)
	conn, _, err := websocket.Dial(ctx, target.String(), nil)
	if err != nil {
		_ = s.send(ctx, map[string]any{"type": "ws_close", "id": requestID, "reason": err.Error()})
		return
	}
	// Editor metadata can exceed the websocket library's small default. Keep
	// the same bounded message budget as the agent tunnel.
	conn.SetReadLimit(readLimit)
	s.mu.Lock()
	s.sockets[requestID] = conn
	s.mu.Unlock()
	if err := s.send(ctx, map[string]any{"type": "ws_open", "id": requestID}); err != nil {
		s.closeUpstream(requestID)
		return
	}
	go s.pumpUpstream(ctx, requestID, conn)
}

func (s *session) pumpUpstream(ctx context.Context, requestID string, conn *websocket.Conn) {
	defer s.closeUpstream(requestID)
	for {
		kind, payload, err := conn.Read(ctx)
		if err != nil {
			_ = s.send(context.Background(), map[string]any{"type": "ws_close", "id": requestID})
			return
		}
		opcode := "binary"
		if kind == websocket.MessageText {
			opcode = "text"
		}
		if err := s.send(ctx, map[string]any{
			"type":    "ws_frame",
			"id":      requestID,
			"opcode":  opcode,
			"payload": base64.StdEncoding.EncodeToString(payload),
		}); err != nil {
			return
		}
	}
}

func (s *session) handleWSFrame(ctx context.Context, message map[string]any) {
	requestID := stringField(message, "id")
	payload := stringField(message, "payload")
	s.mu.Lock()
	conn := s.sockets[requestID]
	s.mu.Unlock()
	if conn == nil || payload == "" {
		return
	}
	raw, err := base64.StdEncoding.DecodeString(payload)
	if err != nil {
		return
	}
	kind := websocket.MessageBinary
	if stringField(message, "opcode") == "text" {
		kind = websocket.MessageText
	}
	_ = conn.Write(ctx, kind, raw)
}

func (s *session) closeAll() {
	s.mu.Lock()
	sockets := s.sockets
	s.sockets = map[string]*websocket.Conn{}
	s.mu.Unlock()
	for _, conn := range sockets {
		_ = conn.CloseNow()
	}
}

func (s *session) closeUpstream(requestID string) {
	s.mu.Lock()
	conn := s.sockets[requestID]
	delete(s.sockets, requestID)
	s.mu.Unlock()
	if conn != nil {
		conn.Close(websocket.StatusNormalClosure, "close")
	}
}

func (s *session) send(ctx context.Context, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return s.conn.Write(ctx, websocket.MessageText, raw)
}

func stringField(message map[string]any, key string) string {
	value, _ := message[key].(string)
	return value
}

func stringMap(raw any) map[string]string {
	source, ok := raw.(map[string]any)
	if !ok {
		return nil
	}
	out := make(map[string]string, len(source))
	for key, value := range source {
		out[key] = fmt.Sprint(value)
	}
	return out
}

func mayHaveBody(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodOptions, "TRACE":
		return false
	default:
		return true
	}
}

func hopByHop(name string) bool {
	switch strings.ToLower(name) {
	case "connection", "content-length", "host", "keep-alive", "proxy-authenticate",
		"proxy-authorization", "te", "trailers", "transfer-encoding", "upgrade",
		"accept-encoding", "forwarded", "x-forwarded-host":
		return true
	default:
		return strings.HasPrefix(strings.ToLower(name), "sec-websocket-")
	}
}
