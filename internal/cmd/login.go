package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newLoginCmd() *cobra.Command {
	var backendURL, orgID, orgSlug, profile, apiKey string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in to MainPath",
		RunE: func(_ *cobra.Command, _ []string) error {
			ctx, err := auth.ResolveContext(auth.ContextOptions{
				BackendURL:       backendURL,
				OrganizationID:   orgID,
				OrganizationSlug: orgSlug,
				Profile:          profile,
				StartDir:         mustCWD(),
			})
			if err != nil {
				output.Die(1, "%v", err)
			}
			var creds *auth.StoredCredentials
			if stringsTrim(apiKey) != "" {
				creds, err = auth.LoginWithAPIKey(ctx, apiKey)
			} else {
				creds, err = auth.LoginInteractive(ctx)
			}
			if err != nil {
				output.Die(1, "%v", err)
			}
			orgLabel := creds.OrganizationSlug
			if orgLabel == "" {
				orgLabel = creds.OrganizationID
			}
			output.OK("Logged in to %s as org %s.", creds.BackendURL, orgLabel)
			installAgentPluginBestEffort()
			return nil
		},
	}
	cmd.Flags().StringVar(&backendURL, "backend-url", "", "Platform backend URL (default prod)")
	cmd.Flags().StringVar(&orgID, "org-id", "", "Organization ID")
	cmd.Flags().StringVar(&orgSlug, "org-slug", "", "Organization slug")
	cmd.Flags().StringVar(&profile, "profile", "", "Profile name to save credentials under")
	cmd.Flags().StringVar(&apiKey, "api-key", "", "Authenticate with a user API key instead of OIDC")
	return cmd
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Clear stored MainPath credentials",
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := auth.ClearSession(); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Platform credentials cleared.")
			return nil
		},
	}
}

func newWhoamiCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "whoami",
		Short: "Show the current MainPath user and organization",
		RunE: func(_ *cobra.Command, _ []string) error {
			creds, err := auth.ResolveCommandCredentials()
			if err != nil {
				output.Die(1, "%v", err)
			}
			profile, err := auth.GetMe(creds)
			if err != nil {
				output.Die(1, "%v", err)
			}
			payload := map[string]any{
				"user": profile,
				"organization": map[string]string{
					"id":   creds.OrganizationID,
					"slug": creds.OrganizationSlug,
				},
				"backendUrl": creds.BackendURL,
			}
			if asJSON {
				return printJSON(payload)
			}
			fmt.Printf("User: %s (%s)\n", profile.Name, profile.Email)
			fmt.Printf("Organization: %s (%s)\n", creds.OrganizationSlug, creds.OrganizationID)
			fmt.Printf("Backend: %s\n", creds.BackendURL)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func requirePlatformClient() *apapi.Client {
	creds, err := auth.ResolveCommandCredentials()
	if err != nil {
		output.Die(1, "%v", err)
	}
	return apapi.NewClient(creds)
}

func stringsTrim(value string) string {
	return strings.TrimSpace(value)
}

func printJSON(value any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func requireYesFlag(yes bool, action string) {
	if yes {
		return
	}
	output.Die(1, "refusing to %s without --yes", action)
}
