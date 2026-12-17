package cliupdate

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	DefaultManifestURL = "https://github.com/MainPath-AI/mainpath-cli/releases/latest/download/ap-cli-version.json"
	manifestTimeout    = 30 * time.Second
)

type Manifest struct {
	Version      string            `json:"version"`
	Build        int               `json:"build"`
	VersionLabel string            `json:"version_label"`
	UpdatedAt    string            `json:"updated_at"`
	Downloads    map[string]string `json:"downloads"`
}

func (m Manifest) Label() string {
	if m.VersionLabel != "" {
		return m.VersionLabel
	}
	if m.Build > 0 {
		return fmt.Sprintf("%s-%d", m.Version, m.Build)
	}
	return m.Version
}

func FetchManifest(url string) (*Manifest, error) {
	if strings.TrimSpace(url) == "" {
		return nil, fmt.Errorf("manifest URL is not configured")
	}
	client := &http.Client{Timeout: manifestTimeout}
	resp, err := client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("fetch manifest: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch manifest: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("read manifest: %w", err)
	}
	var manifest Manifest
	if err := json.Unmarshal(body, &manifest); err != nil {
		return nil, fmt.Errorf("parse manifest: %w", err)
	}
	if manifest.Version == "" {
		return nil, fmt.Errorf("manifest missing version")
	}
	return &manifest, nil
}
