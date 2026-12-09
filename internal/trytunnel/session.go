package trytunnel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Session is a public hostname reserved by the MainPath backend. A successful
// tunnel registration claims it without an automatic expiry.
type Session struct {
	URL      string `json:"url"`
	Hostname string `json:"hostname"`
	Token    string `json:"token"`
}

// Open asks the backend for a preview hostname. An empty name keeps the random
// address. It does not log in.
func Open(ctx context.Context, backendURL, name string) (Session, error) {
	requestBody := []byte("{}")
	if name != "" {
		encoded, err := json.Marshal(map[string]string{"name": name})
		if err != nil {
			return Session{}, err
		}
		requestBody = encoded
	}
	endpoint := strings.TrimRight(strings.TrimSpace(backendURL), "/") + "/try/sessions"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(requestBody))
	if err != nil {
		return Session{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	client := previewHTTPClient()
	resp, err := client.Do(req)
	if err != nil {
		return Session{}, fmt.Errorf("preview: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return Session{}, err
	}
	if resp.StatusCode == http.StatusConflict {
		return Session{}, fmt.Errorf("preview: the name %q is already taken", name)
	}
	if resp.StatusCode == http.StatusBadRequest {
		return Session{}, fmt.Errorf("preview: the name %q is not allowed", name)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Session{}, fmt.Errorf("preview: backend returned %s", resp.Status)
	}
	var payload struct {
		URL      string `json:"url"`
		Hostname string `json:"hostname"`
		Token    string `json:"token"`
	}
	if err := json.Unmarshal(body, &payload); err != nil {
		return Session{}, fmt.Errorf("preview: %w", err)
	}
	if payload.URL == "" || payload.Token == "" {
		return Session{}, fmt.Errorf("preview: backend response is incomplete")
	}
	return Session{URL: payload.URL, Hostname: payload.Hostname, Token: payload.Token}, nil
}

// Revoke releases a saved public hostname. A missing registration is already
// revoked, so a 404 is safe to treat as success. Credentials never enter the URL.
func Revoke(ctx context.Context, backendURL string, session Session) error {
	endpoint := strings.TrimRight(strings.TrimSpace(backendURL), "/") + "/try/sessions"
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return fmt.Errorf("preview: invalid backend URL")
	}
	req.Header.Set("Authorization", "Bearer "+session.Token)
	resp, err := previewHTTPClient().Do(req)
	if err != nil {
		return fmt.Errorf("preview: could not revoke the address")
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || (resp.StatusCode >= 200 && resp.StatusCode < 300) {
		return nil
	}
	return fmt.Errorf("preview: revoke returned HTTP %d", resp.StatusCode)
}

func previewHTTPClient() *http.Client {
	return &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}
}
