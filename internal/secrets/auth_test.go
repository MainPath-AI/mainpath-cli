package secrets

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRefreshOpenbaoSessionUnauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"message":"Authentik-Token abgelaufen oder noch nicht gueltig."}`))
	}))
	t.Cleanup(server.Close)

	err := RefreshOpenbaoSession(&StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "expired",
		OrganizationID: "org-1",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, errSessionExpired) {
		t.Fatalf("expected errSessionExpired, got: %v", err)
	}
	if err.Error() != "session expired — run: mainpath secrets login" {
		t.Fatalf("unexpected error message: %q", err.Error())
	}
}

func TestRefreshOpenbaoSessionBrokerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"forbidden"}`))
	}))
	t.Cleanup(server.Close)

	err := RefreshOpenbaoSession(&StoredCredentials{
		BackendURL:     server.URL,
		AccessToken:    "token",
		OrganizationID: "org-1",
	})
	if err == nil {
		t.Fatal("expected error")
	}
	if errors.Is(err, errSessionExpired) {
		t.Fatal("expected broker error, not session expired")
	}
	var brokerErr *brokerHTTPError
	if !errors.As(err, &brokerErr) || brokerErr.StatusCode != http.StatusForbidden {
		t.Fatalf("expected brokerHTTPError 403, got: %v", err)
	}
}

func TestBrokerHTTPError(t *testing.T) {
	err := &brokerHTTPError{StatusCode: http.StatusUnauthorized, Body: `{"message":"Authentik-Token abgelaufen"}`}
	if err.Error() != `openbao token broker HTTP 401: {"message":"Authentik-Token abgelaufen"}` {
		t.Fatalf("unexpected error string: %q", err.Error())
	}
}
