package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

type oidcConfig struct {
	AuthorizeURL string `json:"authorizeUrl"`
	ClientID     string `json:"clientId"`
	Scope        string `json:"scope"`
	TokenURL     string `json:"tokenUrl"`
}

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func LoginInteractive(ctx *Context) (*StoredCredentials, error) {
	cfg, err := loadOidcConfig(ctx.BackendURL)
	if err != nil {
		return nil, err
	}

	verifier, err := randomString(64)
	if err != nil {
		return nil, err
	}
	state, err := randomString(32)
	if err != nil {
		return nil, err
	}

	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("local callback server: %w", err)
	}
	defer listener.Close()

	redirectURI := fmt.Sprintf("http://127.0.0.1:%d/auth/callback", listener.Addr().(*net.TCPAddr).Port)
	authURL, err := url.Parse(cfg.AuthorizeURL)
	if err != nil {
		return nil, err
	}
	q := authURL.Query()
	q.Set("client_id", cfg.ClientID)
	q.Set("redirect_uri", redirectURI)
	q.Set("response_type", "code")
	q.Set("scope", cfg.Scope)
	q.Set("code_challenge", codeChallenge(verifier))
	q.Set("code_challenge_method", "S256")
	q.Set("state", state)
	authURL.RawQuery = q.Encode()

	if err := openBrowser(authURL.String()); err != nil {
		fmt.Fprintf(os.Stderr, "Open this URL in your browser:\n%s\n", authURL.String())
	}

	callbackCtx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()

	code, returnedState, err := waitForCallback(callbackCtx, listener, state)
	if err != nil {
		return nil, err
	}
	if code == "" || returnedState != state {
		return nil, fmt.Errorf("authentik login was not confirmed")
	}

	tokens, err := exchangeCode(cfg, code, redirectURI, verifier)
	if err != nil {
		return nil, err
	}

	orgID := strings.TrimSpace(ctx.OrganizationID)
	orgSlug := strings.TrimSpace(ctx.OrganizationSlug)
	if orgID == "" {
		orgID, err = resolveOrganizationID(ctx.BackendURL, tokens.AccessToken, orgSlug)
		if err != nil {
			return nil, err
		}
	}
	if orgSlug == "" {
		orgSlug, err = resolveOrganizationSlug(ctx.BackendURL, tokens.AccessToken, orgID)
		if err != nil {
			return nil, err
		}
	}

	creds := &StoredCredentials{
		BackendURL:       strings.TrimRight(ctx.BackendURL, "/"),
		AccessToken:      tokens.AccessToken,
		RefreshToken:     tokens.RefreshToken,
		OrganizationID:   orgID,
		OrganizationSlug: orgSlug,
	}
	if tokens.ExpiresIn > 0 {
		creds.TokenExpiresAt = time.Now().Add(time.Duration(tokens.ExpiresIn) * time.Second).Format(time.RFC3339)
	}

	existing, _ := LoadCredentials()
	if existing != nil {
		creds.OpenbaoAddr = existing.OpenbaoAddr
		creds.OpenbaoToken = existing.OpenbaoToken
		creds.OpenbaoNamespace = existing.OpenbaoNamespace
	}

	if err := SaveCredentials(creds); err != nil {
		return nil, err
	}
	ctx.Profile = strings.TrimSpace(ctx.Profile)
	if ctx.Profile == "" {
		ctx.Profile = "prod"
	}
	if err := SaveProfile(ctx.Profile, creds); err != nil {
		return nil, err
	}
	return creds, nil
}

func loadOidcConfig(backendURL string) (*oidcConfig, error) {
	endpoint := strings.TrimRight(backendURL, "/") + "/auth/oidc/config?native=1"
	res, err := http.Get(endpoint)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("oidc config HTTP %d", res.StatusCode)
	}
	var cfg oidcConfig
	if err := json.Unmarshal(body, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func exchangeCode(cfg *oidcConfig, code, redirectURI, verifier string) (*tokenResponse, error) {
	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("client_id", cfg.ClientID)
	form.Set("code", code)
	form.Set("redirect_uri", redirectURI)
	form.Set("code_verifier", verifier)
	res, err := http.PostForm(cfg.TokenURL, form)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("token exchange HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	var tokens tokenResponse
	if err := json.Unmarshal(body, &tokens); err != nil {
		return nil, err
	}
	if tokens.AccessToken == "" {
		return nil, fmt.Errorf("token exchange returned no access_token")
	}
	return &tokens, nil
}

func resolveOrganizationID(backendURL, accessToken, organizationSlug string) (string, error) {
	orgs, err := listOrganizations(backendURL, accessToken)
	if err != nil {
		return "", err
	}
	for _, org := range orgs {
		if org.Slug == organizationSlug {
			return org.ID, nil
		}
	}
	return "", fmt.Errorf("organization %q not found for current user", organizationSlug)
}

func resolveOrganizationSlug(backendURL, accessToken, organizationID string) (string, error) {
	orgs, err := listOrganizations(backendURL, accessToken)
	if err != nil {
		return "", err
	}
	for _, org := range orgs {
		if org.ID == organizationID {
			return org.Slug, nil
		}
	}
	return "", fmt.Errorf("organization %q not found for current user", organizationID)
}

type organizationSummary struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

func listOrganizations(backendURL, accessToken string) ([]organizationSummary, error) {
	endpoint := strings.TrimRight(backendURL, "/") + "/my/organizations"
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(res.Body)
	if res.StatusCode >= 400 {
		return nil, fmt.Errorf("organizations HTTP %d: %s", res.StatusCode, strings.TrimSpace(string(body)))
	}
	var payload []organizationSummary
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	return payload, nil
}

func waitForCallback(ctx context.Context, listener net.Listener, expectedState string) (string, string, error) {
	type callbackResult struct {
		code  string
		state string
	}
	ch := make(chan callbackResult, 1)

	server := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			code := r.URL.Query().Get("code")
			state := r.URL.Query().Get("state")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<html><body><h2>MainPath</h2><p>Login complete. You can close this window.</p></body></html>")
			ch <- callbackResult{code: code, state: state}
		}),
	}

	go func() {
		_ = server.Serve(listener)
	}()

	select {
	case <-ctx.Done():
		_ = server.Shutdown(context.Background())
		return "", "", fmt.Errorf("login timed out")
	case res := <-ch:
		_ = server.Shutdown(context.Background())
		_ = expectedState
		return res.code, res.state, nil
	}
}

func openBrowser(target string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", target).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", target).Start()
	default:
		return exec.Command("xdg-open", target).Start()
	}
}

func randomString(length int) (string, error) {
	buf := make([]byte, length)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf)[:length], nil
}

func codeChallenge(verifier string) string {
	sum := sha256.Sum256([]byte(verifier))
	return base64.RawURLEncoding.EncodeToString(sum[:])
}
