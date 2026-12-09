package auth

import (
	"fmt"
	"os"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
)

const DefaultBackendURL = "https://api.mainpath.ai"

type CommandOverrides struct {
	Profile          string
	BackendURL       string
	OrganizationID   string
	OrganizationSlug string
	APIKey           string
}

var currentOverrides CommandOverrides

func SetCommandOverrides(overrides CommandOverrides) {
	currentOverrides = overrides
}

func CurrentCommandOverrides() CommandOverrides {
	return currentOverrides
}

func ResolveCommandCredentials() (*StoredCredentials, error) {
	overrides := currentOverrides
	base, err := loadCredentialsBase(overrides.Profile)
	if err != nil {
		return nil, err
	}
	if base == nil {
		base = &StoredCredentials{BackendURL: DefaultBackendURL}
	}

	merged := cloneCredentials(base)
	applyOverrides(merged, overrides)
	applyEnvOverrides(merged)

	merged.BackendURL = stringsTrimRight(merged.BackendURL)
	if merged.BackendURL == "" {
		merged.BackendURL = DefaultBackendURL
	}

	if stringsTrim(merged.APIKey) != "" {
		merged.AccessToken = ""
		merged.RefreshToken = ""
		merged.TokenExpiresAt = ""
		return merged, nil
	}

	if stringsTrim(merged.AccessToken) == "" {
		return nil, fmt.Errorf("not logged in — run: %s or %s", cmdname.Run("login"), cmdname.Run("login --api-key <key>"))
	}
	return merged, nil
}

func loadCredentialsBase(profileName string) (*StoredCredentials, error) {
	profileName = stringsTrim(profileName)
	if profileName != "" {
		store, err := LoadProfiles()
		if err != nil {
			return nil, err
		}
		profile, ok := store.Profiles[profileName]
		if !ok {
			return nil, fmt.Errorf("profile %q not found — run: ap profile list", profileName)
		}
		return profileCredentials(&profile), nil
	}

	store, err := LoadProfiles()
	if err == nil && store.ActiveProfile != "" {
		if profile, ok := store.Profiles[store.ActiveProfile]; ok {
			return profileCredentials(&profile), nil
		}
	}

	return LoadCredentials()
}

func profileCredentials(profile *Profile) *StoredCredentials {
	if profile == nil {
		return nil
	}
	return &StoredCredentials{
		BackendURL:       profile.BackendURL,
		AccessToken:      profile.AccessToken,
		RefreshToken:     profile.RefreshToken,
		APIKey:           profile.APIKey,
		OrganizationID:   profile.OrganizationID,
		OrganizationSlug: profile.OrganizationSlug,
		OpenbaoAddr:      profile.OpenbaoAddr,
		OpenbaoToken:     profile.OpenbaoToken,
		OpenbaoNamespace: profile.OpenbaoNamespace,
		TokenExpiresAt:   profile.TokenExpiresAt,
	}
}

func applyOverrides(creds *StoredCredentials, overrides CommandOverrides) {
	if stringsTrim(overrides.BackendURL) != "" {
		creds.BackendURL = stringsTrim(overrides.BackendURL)
	}
	if stringsTrim(overrides.OrganizationID) != "" {
		creds.OrganizationID = stringsTrim(overrides.OrganizationID)
	}
	if stringsTrim(overrides.OrganizationSlug) != "" {
		creds.OrganizationSlug = stringsTrim(overrides.OrganizationSlug)
	}
	if stringsTrim(overrides.APIKey) != "" {
		creds.APIKey = stringsTrim(overrides.APIKey)
		creds.AccessToken = ""
		creds.RefreshToken = ""
		creds.TokenExpiresAt = ""
	}
}

func applyEnvOverrides(creds *StoredCredentials) {
	if v := stringsTrim(os.Getenv("AP_BACKEND_URL")); v != "" {
		creds.BackendURL = v
	}
	if v := stringsTrim(os.Getenv("AP_ORG_ID")); v != "" {
		creds.OrganizationID = v
	}
	if v := stringsTrim(os.Getenv("AP_ORG_SLUG")); v != "" {
		creds.OrganizationSlug = v
	}
	if v := stringsTrim(os.Getenv("AP_API_KEY")); v != "" {
		creds.APIKey = v
		creds.AccessToken = ""
		creds.RefreshToken = ""
		creds.TokenExpiresAt = ""
	}
}

func cloneCredentials(creds *StoredCredentials) *StoredCredentials {
	if creds == nil {
		return &StoredCredentials{}
	}
	copy := *creds
	return &copy
}

func stringsTrim(value string) string {
	return strings.TrimSpace(value)
}

func stringsTrimRight(value string) string {
	return strings.TrimRight(strings.TrimSpace(value), "/")
}
