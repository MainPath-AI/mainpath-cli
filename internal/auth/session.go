package auth

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
)

var refreshMu sync.Mutex

func LoadSession() (*StoredCredentials, error) {
	return LoadCredentials()
}

func SaveSession(creds *StoredCredentials) error {
	return SaveCredentials(creds)
}

func ClearSession() error {
	return ClearCredentials()
}

func RequireSession() (*StoredCredentials, error) {
	return ResolveCommandCredentials()
}

func AuthToken(creds *StoredCredentials) string {
	return authToken(creds)
}

func UsesAPIKey(creds *StoredCredentials) bool {
	return usesAPIKey(creds)
}

func authToken(creds *StoredCredentials) string {
	if creds == nil {
		return ""
	}
	if strings.TrimSpace(creds.APIKey) != "" {
		return strings.TrimSpace(creds.APIKey)
	}
	return strings.TrimSpace(creds.AccessToken)
}

func usesAPIKey(creds *StoredCredentials) bool {
	return strings.TrimSpace(creds.APIKey) != ""
}

func EnsureFreshToken(creds *StoredCredentials) error {
	if creds == nil {
		return fmt.Errorf("not logged in — run: %s", cmdname.Run("login"))
	}
	if usesAPIKey(creds) {
		return nil
	}
	if strings.TrimSpace(creds.AccessToken) == "" {
		return fmt.Errorf("not logged in — run: %s", cmdname.Run("login"))
	}
	if !shouldRefreshJWT(creds.AccessToken) {
		return nil
	}
	return RefreshAccessToken(creds)
}

func RefreshAccessToken(creds *StoredCredentials) error {
	refreshMu.Lock()
	defer refreshMu.Unlock()

	refreshToken := strings.TrimSpace(creds.RefreshToken)
	if refreshToken == "" {
		return ErrSessionExpired
	}

	cfg, err := loadOidcConfig(creds.BackendURL)
	if err != nil {
		return err
	}

	form := url.Values{}
	form.Set("grant_type", "refresh_token")
	form.Set("client_id", cfg.ClientID)
	form.Set("refresh_token", refreshToken)
	res, err := http.PostForm(cfg.TokenURL, form)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		if res.StatusCode == http.StatusUnauthorized {
			return ErrSessionExpired
		}
		return fmt.Errorf("token refresh HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}

	var tokens tokenResponse
	if err := json.Unmarshal(body, &tokens); err != nil {
		return err
	}
	if tokens.AccessToken == "" {
		return ErrSessionExpired
	}

	creds.AccessToken = tokens.AccessToken
	if strings.TrimSpace(tokens.RefreshToken) != "" {
		creds.RefreshToken = tokens.RefreshToken
	}
	if tokens.ExpiresIn > 0 {
		creds.TokenExpiresAt = time.Now().Add(time.Duration(tokens.ExpiresIn) * time.Second).Format(time.RFC3339)
	}
	return SaveCredentials(creds)
}

type UserProfile struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Language string `json:"language"`
}

func GetMe(creds *StoredCredentials) (*UserProfile, error) {
	if err := EnsureFreshToken(creds); err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(creds.BackendURL, "/") + "/auth/me"
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+AuthToken(creds))
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode == http.StatusUnauthorized {
		if usesAPIKey(creds) {
			return nil, ErrSessionExpired
		}
		if refreshErr := RefreshAccessToken(creds); refreshErr != nil {
			return nil, refreshErr
		}
		return GetMe(creds)
	}
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("auth/me HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	var profile UserProfile
	if err := json.Unmarshal(body, &profile); err != nil {
		return nil, err
	}
	return &profile, nil
}
