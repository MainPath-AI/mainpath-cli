package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newProfileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage MainPath stage profiles",
	}
	cmd.AddCommand(newProfileListCmd())
	cmd.AddCommand(newProfileUseCmd())
	cmd.AddCommand(newProfileShowCmd())
	return cmd
}

func newProfileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List saved profiles",
		RunE: func(_ *cobra.Command, _ []string) error {
			store, err := auth.LoadProfiles()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if len(store.Profiles) == 0 {
				fmt.Println("No profiles saved yet. Use: " + cmdname.Run("login --profile <name>"))
				return nil
			}
			for name, profile := range store.Profiles {
				marker := " "
				if name == store.ActiveProfile {
					marker = "*"
				}
				backend := profile.BackendURL
				if backend == "" {
					backend = auth.DefaultBackendURL
				}
				authMode := "oidc"
				if profile.APIKey != "" {
					authMode = "api-key"
				}
				fmt.Printf("%s %s\t%s\torg=%s\tauth=%s\n", marker, name, backend, profile.OrganizationSlug, authMode)
			}
			return nil
		},
	}
}

func newProfileUseCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use <name>",
		Short: "Activate a saved profile",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			creds, err := auth.UseProfile(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Using profile %s (%s, org %s).", args[0], creds.BackendURL, creds.OrganizationSlug)
			return nil
		},
	}
}

func newProfileShowCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "show [name]",
		Short: "Show the active or named profile",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			store, err := auth.LoadProfiles()
			if err != nil {
				output.Die(1, "%v", err)
			}
			name := store.ActiveProfile
			if len(args) == 1 {
				name = args[0]
			}
			profile, ok := store.Profiles[name]
			if !ok {
				output.Die(1, "profile %q not found", name)
			}
			payload := map[string]any{
				"name":             name,
				"active":           name == store.ActiveProfile,
				"backendUrl":       profile.BackendURL,
				"organizationId":   profile.OrganizationID,
				"organizationSlug": profile.OrganizationSlug,
				"auth":             "oidc",
			}
			if profile.APIKey != "" {
				payload["auth"] = "api-key"
			}
			if asJSON {
				return printJSON(payload)
			}
			fmt.Printf("Profile: %s%s\n", name, func() string {
				if name == store.ActiveProfile {
					return " (active)"
				}
				return ""
			}())
			fmt.Printf("Backend: %s\n", profile.BackendURL)
			fmt.Printf("Organization: %s (%s)\n", profile.OrganizationSlug, profile.OrganizationID)
			fmt.Printf("Auth: %s\n", payload["auth"])
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}
