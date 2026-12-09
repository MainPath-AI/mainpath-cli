package cmd

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
)

func newInitCmd() *cobra.Command {
	var token, orgSlug, orgID, project, backendURL string
	var full bool
	cmd := &cobra.Command{
		Use:   "init",
		Short: "Sign in, install MainPath skills, and clone a project",
		Long: `Prepare a cloud computer for MainPath.

mp init --full clones the selected project and installs the agent skills.
Supply a setup token on a new computer or omit it to reuse your login.`,
		SilenceUsage: true,
		RunE: func(_ *cobra.Command, _ []string) error {
			ensureCurrentCLI()
			if !full {
				return fmt.Errorf("use mp init --full --org-slug … --project …")
			}
			token = strings.TrimSpace(token)
			project = strings.TrimSpace(project)
			if project == "" {
				return fmt.Errorf("--project is required with --full")
			}
			if strings.TrimSpace(backendURL) == "" {
				backendURL = globalBackendURL
			}
			if strings.TrimSpace(orgSlug) == "" {
				orgSlug = globalOrgSlug
			}
			if strings.TrimSpace(orgID) == "" {
				orgID = globalOrgID
			}
			ctx, err := auth.ResolveContext(auth.ContextOptions{
				BackendURL:       backendURL,
				OrganizationID:   orgID,
				OrganizationSlug: orgSlug,
				StartDir:         mustCWD(),
			})
			if err != nil {
				return err
			}
			client, resolved, err := initProjectClient(ctx, token, project)
			if err != nil {
				return err
			}
			output.OK("Signed in to the selected project.")
			installAgentPluginBestEffort()
			result, err := projectclone.CloneProject(client, resolved, projectclone.Options{
				CheckGitHosts: true,
				OnProgress:    func(message string) { fmt.Println(message) },
			})
			if err != nil {
				return fmt.Errorf("project setup stopped before completion. Retry mp init after resolving this error: %w", err)
			}
			for _, warning := range result.SetupWarnings {
				output.Warn("%s", warning)
			}
			if token != "" {
				if err := finishSetupLogin(ctx, client, resolved.ID); err != nil {
					return err
				}
			}
			output.OK("Project ready at %s.", result.ProjectPath)
			output.Info("Next, in that directory: mp confirm")
			return nil
		},
	}
	cmd.Flags().BoolVar(&full, "full", false, "Prepare the selected project with a new or existing login")
	cmd.Flags().StringVar(&token, "token", "", "One-time setup token")
	cmd.Flags().StringVar(&orgSlug, "org-slug", "", "Organization slug")
	cmd.Flags().StringVar(&orgID, "org-id", "", "Organization ID")
	cmd.Flags().StringVar(&project, "project", "", "Project id or org/project slug")
	cmd.Flags().StringVar(&backendURL, "backend-url", "", "Platform backend URL")
	return cmd
}

// Keep the bootstrap secret in memory. A failed clone must not replace the
// user's existing profile with a temporary key.
func initProjectClient(ctx *auth.Context, token, project string) (*apapi.Client, *apapi.Project, error) {
	creds := &auth.StoredCredentials{BackendURL: ctx.BackendURL, APIKey: token, OrganizationID: ctx.OrganizationID, OrganizationSlug: ctx.OrganizationSlug}
	if token == "" {
		saved, err := auth.ResolveCommandCredentials()
		if err != nil {
			return nil, nil, err
		}
		if strings.TrimRight(saved.BackendURL, "/") != strings.TrimRight(ctx.BackendURL, "/") {
			return nil, nil, fmt.Errorf("the current login belongs to a different backend; use the profile for %s", ctx.BackendURL)
		}
		creds = saved
	}
	client := apapi.NewClient(creds)
	projects, err := client.ListProjects()
	if err != nil {
		return nil, nil, fmt.Errorf("cannot open the project with this login: %w", err)
	}
	for _, candidate := range projects {
		if candidate.OrganizationID == "" || (ctx.OrganizationID != "" && candidate.OrganizationID != ctx.OrganizationID) ||
			(ctx.OrganizationSlug != "" && candidate.OrganizationSlug != ctx.OrganizationSlug) {
			continue
		}
		if project != candidate.ID && project != candidate.Slug && project != candidate.OrganizationSlug+"/"+candidate.Slug {
			continue
		}
		ctx.OrganizationID, ctx.OrganizationSlug = candidate.OrganizationID, candidate.OrganizationSlug
		creds.OrganizationID, creds.OrganizationSlug = candidate.OrganizationID, candidate.OrganizationSlug
		return client, &candidate, nil
	}
	return nil, nil, fmt.Errorf("project %q was not found in the selected organization", project)
}

func finishSetupLogin(ctx *auth.Context, setup *apapi.Client, projectID string) error {
	created, err := setup.CreateAccountAPIKey("Cloud computer", "", ctx.OrganizationID)
	if err != nil {
		return fmt.Errorf("could not create the computer login; the setup token has not been retired: %w", err)
	}
	replacement := *setup.Credentials()
	replacement.APIKey = created.Key
	durable := apapi.NewClient(&replacement)
	if strings.TrimSpace(created.Key) == "" {
		err = fmt.Errorf("the platform returned an empty computer login")
	} else {
		var visible []apapi.Project
		visible, err = durable.ListOrganizationProjects()
		if err == nil && !slices.ContainsFunc(visible, func(project apapi.Project) bool { return project.ID == projectID && project.AccessLevel != "" }) {
			err = fmt.Errorf("the computer login does not have access to the selected project")
		}
		if err == nil {
			err = auth.StoreSetupLogin(ctx, &replacement)
		}
	}
	if err != nil {
		if errors.Is(err, auth.ErrIncompleteLogin) {
			return fmt.Errorf("setup token and computer login retained for recovery: %w", err)
		}
		var cleanupErr error
		if created.APIKey.ID != "" {
			cleanupErr = setup.RevokeAccountAPIKey(created.APIKey.ID)
		} else if created.Key != "" {
			cleanupErr = durable.RevokeCurrentAPIKey()
		}
		if cleanupErr != nil {
			return fmt.Errorf("could not activate the computer login (%w) or retire its replacement key (%v); the setup token was retained", err, cleanupErr)
		}
		return fmt.Errorf("could not activate the computer login; the setup token has not been retired: %w", err)
	}
	if err := setup.RevokeCurrentAPIKey(); err != nil {
		var apiErr *apapi.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != 401 {
			return fmt.Errorf("computer login saved, but retiring the setup token failed. Revoke the setup token in MainPath and continue with mp confirm: %w", err)
		}
	}
	output.OK("Setup token retired.")
	return nil
}
