package secrets

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
)

var errSessionExpired = errors.New("session expired — run: " + cmdname.Run("secrets login"))

type brokerHTTPError struct {
	StatusCode int
	Body       string
}

func (e *brokerHTTPError) Error() string {
	return fmt.Sprintf("openbao token broker HTTP %d: %s", e.StatusCode, e.Body)
}

type openbaoBrokerResponse struct {
	OpenbaoAddr          string `json:"openbaoAddr"`
	Token                string `json:"token"`
	OpenbaoNamespace     string `json:"openbaoNamespace"`
	LeaseDurationSeconds int    `json:"leaseDurationSeconds"`
}

func LoginInteractive(ws *WorkspaceContext) (*StoredCredentials, error) {
	ctx := &auth.Context{
		BackendURL:       ws.BackendURL,
		OrganizationID:   ws.OrganizationID,
		OrganizationSlug: ws.OrganizationSlug,
	}
	creds, err := auth.LoginInteractive(ctx)
	if err != nil {
		return nil, err
	}

	openbao, err := fetchOpenbaoEditorToken(creds.BackendURL, creds.AccessToken, creds.OrganizationID)
	if err != nil {
		return nil, err
	}

	creds.OpenbaoAddr = openbao.OpenbaoAddr
	creds.OpenbaoToken = openbao.Token
	creds.OpenbaoNamespace = openbao.OpenbaoNamespace
	if err := SaveCredentials(creds); err != nil {
		return nil, err
	}
	return creds, nil
}

func fetchOpenbaoEditorToken(backendURL, accessToken, organizationID string) (*openbaoBrokerResponse, error) {
	endpoint := fmt.Sprintf(
		"%s/my/organizations/%s/gitops-secrets/openbao-token",
		strings.TrimRight(backendURL, "/"),
		url.PathEscape(organizationID),
	)
	req, err := http.NewRequest(http.MethodPost, endpoint, nil)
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
		return nil, &brokerHTTPError{
			StatusCode: res.StatusCode,
			Body:       strings.TrimSpace(string(body)),
		}
	}
	var payload openbaoBrokerResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}
	if payload.Token == "" || payload.OpenbaoAddr == "" || payload.OpenbaoNamespace == "" {
		return nil, fmt.Errorf("openbao token broker returned incomplete payload")
	}
	return &payload, nil
}

func RefreshOpenbaoSession(creds *StoredCredentials) error {
	if err := auth.EnsureFreshToken(creds); err != nil {
		if errors.Is(err, auth.ErrSessionExpired) {
			return errSessionExpired
		}
		return err
	}

	openbao, err := fetchOpenbaoEditorToken(creds.BackendURL, creds.AccessToken, creds.OrganizationID)
	if err != nil {
		var brokerErr *brokerHTTPError
		if errors.As(err, &brokerErr) && brokerErr.StatusCode == http.StatusUnauthorized {
			if refreshErr := auth.RefreshAccessToken(creds); refreshErr != nil {
				if errors.Is(refreshErr, auth.ErrSessionExpired) {
					return errSessionExpired
				}
				return refreshErr
			}
			openbao, err = fetchOpenbaoEditorToken(creds.BackendURL, creds.AccessToken, creds.OrganizationID)
			if err != nil {
				var retryBrokerErr *brokerHTTPError
				if errors.As(err, &retryBrokerErr) && retryBrokerErr.StatusCode == http.StatusUnauthorized {
					return errSessionExpired
				}
				return err
			}
		} else {
			return err
		}
	}
	creds.OpenbaoAddr = openbao.OpenbaoAddr
	creds.OpenbaoToken = openbao.Token
	creds.OpenbaoNamespace = openbao.OpenbaoNamespace
	return SaveCredentials(creds)
}

func RequireCredentials() (*StoredCredentials, error) {
	creds, err := LoadCredentials()
	if err != nil {
		return nil, err
	}
	if creds == nil || creds.OpenbaoToken == "" {
		return nil, fmt.Errorf("not logged in — run: %s", cmdname.Run("secrets login"))
	}
	ApplyOpenbaoEnv(creds)
	return creds, nil
}
