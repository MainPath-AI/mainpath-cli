package auth

import (
	"encoding/base64"
	"fmt"
	"testing"
	"time"
)

func TestShouldRefreshJWT(t *testing.T) {
	exp := time.Now().Add(2 * time.Minute).Unix()
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, exp)))
	token := "header." + payload + ".sig"
	if !shouldRefreshJWT(token) {
		t.Fatal("expected refresh for token expiring in 2 minutes")
	}
}

func TestShouldNotRefreshJWT(t *testing.T) {
	exp := time.Now().Add(2 * time.Hour).Unix()
	payload := base64.RawURLEncoding.EncodeToString([]byte(fmt.Sprintf(`{"exp":%d}`, exp)))
	token := "header." + payload + ".sig"
	if shouldRefreshJWT(token) {
		t.Fatal("expected no refresh for token expiring in 2 hours")
	}
}
