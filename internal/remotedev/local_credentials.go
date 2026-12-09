package remotedev

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
)

// LocalUserContext is a short-lived Toolbox-to-CLI bridge. Its private file
// contains the current login, while process arguments/environment contain only
// the filename. It is deliberately separate from the project manifest.
type LocalUserContext struct {
	BackendURL  string `json:"backendUrl"`
	AccessToken string `json:"accessToken"`
}

func localGitAuthorization(ctx context.Context, req BootstrapRequest) (string, error) {
	base := strings.TrimRight(strings.TrimSpace(req.GitlabBaseURL), "/")
	if base == "" {
		base = "https://gitlab.mainpath.ai"
	}
	path, err := projectclone.PlatformGitCredentialsPath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	var authorization string
	lockCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err = withLocalCredentialLock(lockCtx, path+".lock", func() error {
		token := strings.TrimSpace(os.Getenv("AP_GIT_TOKEN"))
		explicit := token != ""
		if token == "" {
			var err error
			token, err = projectclone.LoadLocalGitAccessToken(base)
			if err != nil {
				return err
			}
		}
		if token != "" {
			active, err := localTokenActive(lockCtx, base, token)
			if err != nil {
				return err
			}
			if active {
				authorization = "Authorization: Bearer " + token
				return nil
			}
			if explicit {
				return fmt.Errorf("the configured Git credential is no longer valid")
			}
		}
		creds, err := localPlatformCredentials(req)
		if err != nil {
			return fmt.Errorf("local Git sign-in is required; sign in to MainPath Toolbox or run mp login")
		}
		if strings.TrimRight(creds.BackendURL, "/") != strings.TrimRight(req.BackendURL, "/") && req.BackendURL != "" {
			return fmt.Errorf("CLI login belongs to a different MainPath backend")
		}
		client := apapi.NewClient(creds).WithHTTPClient(&http.Client{Timeout: 20 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }})
		config, err := client.GetGitlabPublicConfig()
		if err != nil {
			return fmt.Errorf("MainPath Git configuration is temporarily unavailable")
		}
		if !trustedGitHost(base, config.WebOrigin) {
			return fmt.Errorf("CLI login belongs to a different Git host")
		}
		hostname, err := os.Hostname()
		if err != nil {
			return err
		}
		// Only a missing or definitively rejected local credential reaches renewal.
		result, err := client.EnsureNativeAppGitToken(hostname, false)
		if err != nil || result.Token == nil || strings.TrimSpace(*result.Token) == "" {
			return fmt.Errorf("MainPath could not renew the local Git credential")
		}
		token = strings.TrimSpace(*result.Token)
		active, err := localTokenActive(lockCtx, base, token)
		if err != nil {
			return err
		}
		if !active {
			return fmt.Errorf("renewed local Git credential was rejected")
		}
		if err := projectclone.SaveLocalGitAccessToken(base, token); err != nil {
			return err
		}
		authorization = "Authorization: Bearer " + token
		return nil
	})
	return authorization, err
}

func localPlatformCredentials(req BootstrapRequest) (*auth.StoredCredentials, error) {
	path := strings.TrimSpace(os.Getenv("MP_USER_CONTEXT_FILE"))
	if path == "" {
		home, _ := os.UserHomeDir()
		directory := filepath.Join(home, ".config", "application-platform")
		if runtime.GOOS == "darwin" {
			directory = filepath.Join(home, "Library", "Application Support", "application-platform")
		}
		if runtime.GOOS == "windows" {
			directory = filepath.Join(os.Getenv("APPDATA"), "application-platform")
		}
		candidate := filepath.Join(directory, "remote-development-auth", "user.json")
		if _, err := os.Stat(candidate); err == nil {
			path = candidate
		}
	}
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		var current LocalUserContext
		if err := json.Unmarshal(data, &current); err != nil {
			return nil, err
		}
		if strings.TrimSpace(current.AccessToken) == "" || current.BackendURL == "" {
			return nil, fmt.Errorf("Toolbox login is unavailable")
		}
		if req.BackendURL != "" && strings.TrimRight(current.BackendURL, "/") != strings.TrimRight(req.BackendURL, "/") {
			return nil, fmt.Errorf("Toolbox login belongs to a different backend")
		}
		return &auth.StoredCredentials{BackendURL: current.BackendURL, AccessToken: current.AccessToken}, nil
	}
	return auth.ResolveCommandCredentials()
}

func localTokenActive(ctx context.Context, base, token string) (bool, error) {
	request, err := http.NewRequestWithContext(ctx, "GET", base+"/api/v4/personal_access_tokens/self", nil)
	if err != nil {
		return false, err
	}
	request.Header.Set("PRIVATE-TOKEN", token)
	client := &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	response, err := client.Do(request)
	if err != nil {
		return false, fmt.Errorf("Git credential validation is temporarily unavailable")
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusUnauthorized {
		return false, nil
	}
	if response.StatusCode == http.StatusForbidden && strings.Contains(response.Header.Get("WWW-Authenticate"), `error="insufficient_scope"`) {
		return true, nil
	}
	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("Git credential validation temporarily unavailable (HTTP %d)", response.StatusCode)
	}
	var metadata struct {
		Active  *bool    `json:"active"`
		Revoked *bool    `json:"revoked"`
		Scopes  []string `json:"scopes"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&metadata); err != nil {
		return false, fmt.Errorf("Git credential validation returned invalid metadata")
	}
	if metadata.Active != nil && !*metadata.Active || metadata.Revoked != nil && *metadata.Revoked {
		return false, nil
	}
	if metadata.Active == nil || metadata.Revoked == nil || metadata.Scopes == nil {
		return false, fmt.Errorf("Git credential validation returned invalid metadata")
	}
	for _, scope := range metadata.Scopes {
		if scope == "read_repository" || scope == "write_repository" || scope == "api" {
			return true, nil
		}
	}
	return false, nil
}
