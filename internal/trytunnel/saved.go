package trytunnel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

type savedSession struct {
	Version    int     `json:"version"`
	BackendURL string  `json:"backendUrl"`
	Upstream   string  `json:"upstream"`
	Session    Session `json:"session"`
}

// Saved reuses the registration for this backend and local origin. It never
// replaces a saved address because a network request failed.
func Saved(ctx context.Context, backendURL, upstream string, newAddress bool, name string) (Session, error) {
	path, backend, origin, err := savedPath(backendURL, upstream)
	if err != nil {
		return Session{}, err
	}
	var session Session
	err = withSavedLock(ctx, path, func() error {
		var acquireErr error
		session, acquireErr = acquireSaved(ctx, path, backend, origin, newAddress, name)
		return acquireErr
	})
	return session, err
}

func acquireSaved(ctx context.Context, path, backend, origin string, newAddress bool, name string) (Session, error) {
	previous, exists, err := loadSaved(path, backend, origin)
	if err != nil {
		return Session{}, err
	}
	if exists && !newAddress && (name == "" || hostnameLabel(previous.URL) == name) {
		return previous, nil
	}
	created, err := Open(ctx, backend, name)
	if err != nil {
		return Session{}, err
	}
	// Prove that the new credential can be saved before changing the previous
	// reservation. A failure leaves the existing registration untouched.
	if err := saveSaved(path, backend, origin, created); err != nil {
		_ = Revoke(ctx, backend, created)
		return Session{}, err
	}
	if exists {
		if err := Revoke(ctx, backend, previous); err != nil {
			// Retain the previous credential on an ambiguous network failure.
			rollbackErr := saveSaved(path, backend, origin, previous)
			_ = Revoke(ctx, backend, created)
			if rollbackErr != nil {
				return Session{}, fmt.Errorf("preview: could not rotate or restore the saved registration")
			}
			return Session{}, err
		}
	}
	return created, nil
}

// RevokeSaved explicitly releases the saved registration and removes its local
// credential only after the backend confirms revocation.
func RevokeSaved(ctx context.Context, backendURL, upstream string) error {
	path, backend, origin, err := savedPath(backendURL, upstream)
	if err != nil {
		return err
	}
	return withSavedLock(ctx, path, func() error { return revokeSaved(ctx, path, backend, origin) })
}

func revokeSaved(ctx context.Context, path, backend, origin string) error {
	session, exists, err := loadSaved(path, backend, origin)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("preview: no saved address for this local origin")
	}
	if err := Revoke(ctx, backend, session); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("preview: address revoked but its local credential could not be removed")
	}
	return nil
}

func savedPath(backendURL, upstream string) (path, backend, origin string, err error) {
	backend, err = normaliseURL(backendURL, false)
	if err != nil {
		return "", "", "", fmt.Errorf("preview: invalid backend URL")
	}
	origin, err = normaliseURL(upstream, true)
	if err != nil {
		return "", "", "", fmt.Errorf("preview: invalid local origin")
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", "", "", fmt.Errorf("preview: cannot locate the private configuration directory")
	}
	key := sha256.Sum256([]byte(backend + "\n" + origin))
	path = filepath.Join(base, "mainpath", "try", "sessions", hex.EncodeToString(key[:])+".json")
	return path, backend, origin, nil
}

func normaliseURL(raw string, originOnly bool) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return "", fmt.Errorf("invalid URL")
	}
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if (u.Scheme == "http" && port == "80") || (u.Scheme == "https" && port == "443") {
		port = ""
	}
	if port != "" {
		u.Host = net.JoinHostPort(host, port)
	} else if strings.Contains(host, ":") {
		u.Host = "[" + host + "]"
	} else {
		u.Host = host
	}
	if originOnly {
		u.Path, u.RawPath = "", ""
	} else {
		u.Path = strings.TrimRight(u.Path, "/")
		u.RawPath = ""
	}
	u.RawQuery, u.Fragment, u.ForceQuery = "", "", false
	return u.String(), nil
}

func loadSaved(path, backend, origin string) (Session, bool, error) {
	if err := privateSessionDir(filepath.Dir(path)); err != nil {
		return Session{}, false, err
	}
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return Session{}, false, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return Session{}, false, fmt.Errorf("preview: saved registration is not a regular private file")
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return Session{}, false, fmt.Errorf("preview: could not protect the saved registration")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return Session{}, false, fmt.Errorf("preview: could not read the saved registration")
	}
	var saved savedSession
	if len(raw) > 32<<10 || json.Unmarshal(raw, &saved) != nil || saved.Version != 1 || saved.BackendURL != backend || saved.Upstream != origin || saved.Session.Token == "" || strings.ContainsAny(saved.Session.Token, " \t\r\n") {
		return Session{}, false, fmt.Errorf("preview: saved registration is invalid; remove its private session file to create a new address")
	}
	u, err := url.Parse(saved.Session.URL)
	if err != nil || u.Hostname() == "" || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.RawQuery != "" || u.Fragment != "" {
		return Session{}, false, fmt.Errorf("preview: saved address is invalid")
	}
	return saved.Session, true, nil
}

func saveSaved(path, backend, origin string, session Session) error {
	dir := filepath.Dir(path)
	if err := privateSessionDir(dir); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(savedSession{Version: 1, BackendURL: backend, Upstream: origin, Session: session}, "", "  ")
	if err != nil {
		return fmt.Errorf("preview: could not encode the saved registration")
	}
	f, err := os.CreateTemp(dir, ".session-*.tmp")
	if err != nil {
		return fmt.Errorf("preview: could not save the registration")
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(raw, '\n')); err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil || os.Rename(f.Name(), path) != nil {
		return fmt.Errorf("preview: could not save the registration")
	}
	return nil
}

func privateSessionDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("preview: could not create the private session directory")
	}
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("preview: session directory is not a private directory")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("preview: could not protect the session directory")
	}
	return nil
}
