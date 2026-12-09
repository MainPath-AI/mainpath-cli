package auth

import (
	"fmt"
	"os"
	"strings"
)

type Context struct {
	BackendURL       string
	OrganizationID   string
	OrganizationSlug string
	Profile          string
}

type ContextOptions struct {
	BackendURL       string
	OrganizationID   string
	OrganizationSlug string
	Profile          string
	StartDir         string
}

func ResolveContext(opts ContextOptions) (*Context, error) {
	backendURL := strings.TrimSpace(opts.BackendURL)
	orgID := strings.TrimSpace(opts.OrganizationID)
	orgSlug := strings.TrimSpace(opts.OrganizationSlug)
	profile := strings.TrimSpace(opts.Profile)

	if backendURL == "" {
		backendURL = strings.TrimSpace(os.Getenv("AP_BACKEND_URL"))
	}
	if orgSlug == "" {
		orgSlug = strings.TrimSpace(os.Getenv("AP_ORG_SLUG"))
	}
	if orgID == "" {
		orgID = strings.TrimSpace(os.Getenv("AP_ORG_ID"))
	}
	if profile == "" {
		profile = strings.TrimSpace(os.Getenv("AP_PROFILE"))
	}

	if backendURL == "" || (orgID == "" && orgSlug == "") {
		startDir := opts.StartDir
		if startDir == "" {
			cwd, err := os.Getwd()
			if err != nil {
				return nil, err
			}
			startDir = cwd
		}
		ws, err := ResolveWorkspaceContext(startDir)
		if err != nil {
			if orgID == "" && orgSlug == "" {
				return nil, fmt.Errorf(
					"platform context missing — use --org-slug, set AP_ORG_SLUG, or open a workspace root: %w",
					err,
				)
			}
		} else {
			if backendURL == "" {
				backendURL = ws.BackendURL
			}
			if orgID == "" {
				orgID = ws.OrganizationID
			}
			if orgSlug == "" {
				orgSlug = ws.OrganizationSlug
			}
		}
	}

	backendURL = strings.TrimRight(backendURL, "/")
	if backendURL == "" {
		backendURL = DefaultBackendURL
	}
	if orgID == "" && orgSlug == "" {
		return nil, fmt.Errorf("organization id or slug is required")
	}

	return &Context{
		BackendURL:       backendURL,
		OrganizationID:   orgID,
		OrganizationSlug: orgSlug,
		Profile:          profile,
	}, nil
}
