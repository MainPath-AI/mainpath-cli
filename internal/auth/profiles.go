package auth

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const profilesFileName = "profiles.json"

type Profile struct {
	BackendURL       string `json:"backendUrl,omitempty"`
	AccessToken      string `json:"accessToken,omitempty"`
	RefreshToken     string `json:"refreshToken,omitempty"`
	APIKey           string `json:"apiKey,omitempty"`
	OrganizationID   string `json:"organizationId,omitempty"`
	OrganizationSlug string `json:"organizationSlug,omitempty"`
	OpenbaoAddr      string `json:"openbaoAddr,omitempty"`
	OpenbaoToken     string `json:"openbaoToken,omitempty"`
	OpenbaoNamespace string `json:"openbaoNamespace,omitempty"`
	TokenExpiresAt   string `json:"tokenExpiresAt,omitempty"`
}

type ProfileStore struct {
	ActiveProfile string             `json:"activeProfile,omitempty"`
	Profiles      map[string]Profile `json:"profiles"`
}

func profilesPath() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "ap")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	return filepath.Join(dir, profilesFileName), nil
}

func LoadProfiles() (*ProfileStore, error) {
	path, err := profilesPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &ProfileStore{Profiles: map[string]Profile{}}, nil
		}
		return nil, err
	}
	var store ProfileStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, fmt.Errorf("parse profiles: %w", err)
	}
	if store.Profiles == nil {
		store.Profiles = map[string]Profile{}
	}
	return &store, nil
}

func SaveProfiles(store *ProfileStore) error {
	if store == nil {
		return fmt.Errorf("profile store is nil")
	}
	if store.Profiles == nil {
		store.Profiles = map[string]Profile{}
	}
	path, err := profilesPath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(store, "", "  ")
	if err != nil {
		return err
	}
	return writeCredentialsFile(path, data)
}

func SaveProfile(name string, creds *StoredCredentials) error {
	name = stringsTrim(name)
	if name == "" {
		name = "prod"
	}
	store, err := LoadProfiles()
	if err != nil {
		return err
	}
	setStoredProfile(store, name, creds)
	return SaveProfiles(store)
}

func setStoredProfile(store *ProfileStore, name string, creds *StoredCredentials) {
	store.Profiles[name] = Profile{
		BackendURL:       creds.BackendURL,
		AccessToken:      creds.AccessToken,
		RefreshToken:     creds.RefreshToken,
		APIKey:           creds.APIKey,
		OrganizationID:   creds.OrganizationID,
		OrganizationSlug: creds.OrganizationSlug,
		OpenbaoAddr:      creds.OpenbaoAddr,
		OpenbaoToken:     creds.OpenbaoToken,
		OpenbaoNamespace: creds.OpenbaoNamespace,
		TokenExpiresAt:   creds.TokenExpiresAt,
	}
	store.ActiveProfile = name

}

func UseProfile(name string) (*StoredCredentials, error) {
	name = stringsTrim(name)
	if name == "" {
		return nil, fmt.Errorf("profile name is required")
	}
	store, err := LoadProfiles()
	if err != nil {
		return nil, err
	}
	profile, ok := store.Profiles[name]
	if !ok {
		return nil, fmt.Errorf("profile %q not found", name)
	}
	creds := profileCredentials(&profile)
	if creds.BackendURL == "" {
		creds.BackendURL = DefaultBackendURL
	}
	store.ActiveProfile = name
	if err := SaveProfiles(store); err != nil {
		return nil, err
	}
	if err := SaveCredentials(creds); err != nil {
		return nil, err
	}
	return creds, nil
}

func LoginWithAPIKey(ctx *Context, apiKey string) (*StoredCredentials, error) {
	apiKey = stringsTrim(apiKey)
	if apiKey == "" {
		return nil, fmt.Errorf("api key is required")
	}
	backendURL := stringsTrimRight(ctx.BackendURL)
	if backendURL == "" {
		backendURL = DefaultBackendURL
	}

	creds := &StoredCredentials{
		BackendURL:       backendURL,
		APIKey:           apiKey,
		OrganizationID:   stringsTrim(ctx.OrganizationID),
		OrganizationSlug: stringsTrim(ctx.OrganizationSlug),
	}

	profile, err := resolveProfileName(ctx)
	if err != nil {
		return nil, err
	}
	if err := SaveProfile(profile, creds); err != nil {
		return nil, err
	}
	if err := SaveCredentials(creds); err != nil {
		return nil, err
	}
	return creds, nil
}

func resolveProfileName(ctx *Context) (string, error) {
	if ctx != nil && stringsTrim(ctx.Profile) != "" {
		return stringsTrim(ctx.Profile), nil
	}
	if name := stringsTrim(CurrentCommandOverrides().Profile); name != "" {
		return name, nil
	}
	store, err := LoadProfiles()
	if err != nil {
		return "prod", err
	}
	if stringsTrim(store.ActiveProfile) != "" {
		return stringsTrim(store.ActiveProfile), nil
	}
	return "prod", nil
}
