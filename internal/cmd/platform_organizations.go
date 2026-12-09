package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

func newPlatformOrganizationsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "organizations",
		Aliases: []string{"orgs"},
		Short:   "Manage organizations, members, and invitations",
	}
	cmd.AddCommand(newPlatformOrganizationsListCmd())
	cmd.AddCommand(newPlatformOrganizationsGetCmd())
	cmd.AddCommand(newPlatformOrganizationsCreateCmd())
	cmd.AddCommand(newPlatformOrganizationsUpdateCmd())
	cmd.AddCommand(newPlatformOrganizationsDeleteCmd())
	cmd.AddCommand(newPlatformOrganizationsInviteCmd())
	cmd.AddCommand(newPlatformOrganizationsRevokeInviteCmd())
	cmd.AddCommand(newPlatformOrganizationsUpdateMemberCmd())
	cmd.AddCommand(newPlatformOrganizationsRemoveMemberCmd())
	return cmd
}

func newPlatformOrganizationsListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List organizations for the current user",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			orgs, err := client.ListOrganizations()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(orgs)
			}
			for _, org := range orgs {
				fmt.Printf("%s\t%s\t%s\n", org.ID, org.Slug, org.Name)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformOrganizationsGetCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "get [organization-id]",
		Short: "Get organization details (defaults to current session org)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			id := currentOrgID(client)
			if len(args) == 1 {
				id = args[0]
			}
			org, err := client.GetOrganization(id)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(org)
			}
			fmt.Printf("Organization: %s (%s)\n", org.Name, org.ID)
			fmt.Printf("Credentials: %d, Members: %d\n", len(org.Credentials), len(org.Memberships))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformOrganizationsCreateCmd() *cobra.Command {
	var name, slug, description string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create an organization",
		RunE: func(_ *cobra.Command, _ []string) error {
			if name == "" {
				output.Die(1, "--name is required")
			}
			client := requirePlatformClient()
			req := apapi.OrganizationCreateRequest{Name: name}
			if slug != "" {
				req.Slug = &slug
			}
			if description != "" {
				req.Description = &description
			}
			result, err := client.CreateOrganization(req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectOrganization, result.Organization.ID, result.Organization.Name, provisioning.PhaseCreating, result.Sync)
			if err := printMutation(asJSON, "organization", result.Organization, status, fmt.Sprintf("Created organization %s (%s).", result.Organization.Name, result.Organization.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectOrganization, result.Organization.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Organization name")
	cmd.Flags().StringVar(&slug, "slug", "", "Organization slug")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformOrganizationsUpdateCmd() *cobra.Command {
	var name, description string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "update [organization-id]",
		Short: "Update an organization",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			id := currentOrgID(client)
			if len(args) == 1 {
				id = args[0]
			}
			req := apapi.OrganizationUpdateRequest{}
			if name != "" {
				req.Name = &name
			}
			if description != "" {
				req.Description = &description
			}
			result, err := client.UpdateOrganization(id, req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectOrganization, result.Organization.ID, result.Organization.Name, provisioning.PhaseUpdating, result.Sync)
			if err := printMutation(asJSON, "organization", result.Organization, status, fmt.Sprintf("Updated organization %s.", result.Organization.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectOrganization, result.Organization.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Organization name")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformOrganizationsDeleteCmd() *cobra.Command {
	var yes, watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "delete <organization-id>",
		Short: "Delete an organization",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete organization")
			client := requirePlatformClient()
			sync, err := client.DeleteOrganization(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectOrganization, args[0], "", provisioning.PhaseDeleting, sync)
			if asJSON {
				if err := printJSON(map[string]any{"deleted": true, "organizationId": args[0], "provisioning": status}); err != nil {
					return err
				}
			} else {
				output.OK("Deleted organization %s.", args[0])
			}
			if watch {
				return watchEntity(client, provisioning.SubjectOrganization, args[0], parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformOrganizationsInviteCmd() *cobra.Command {
	var email, role, orgID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "invite",
		Short: "Invite a user to an organization",
		RunE: func(_ *cobra.Command, _ []string) error {
			if email == "" {
				output.Die(1, "--email is required")
			}
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			req := apapi.InvitationCreateRequest{Email: email}
			if role != "" {
				req.Role = &role
			}
			inv, err := client.CreateInvitation(orgID, req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(inv)
			}
			output.OK("Invitation created for %s.", email)
			return nil
		},
	}
	cmd.Flags().StringVar(&email, "email", "", "Invitee email")
	cmd.Flags().StringVar(&role, "role", "", "Role")
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformOrganizationsRevokeInviteCmd() *cobra.Command {
	var orgID string
	cmd := &cobra.Command{
		Use:   "revoke-invite <invitation-id>",
		Short: "Revoke an organization invitation",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			if err := client.RevokeInvitation(orgID, args[0]); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Revoked invitation %s.", args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	return cmd
}

func newPlatformOrganizationsUpdateMemberCmd() *cobra.Command {
	var role, orgID string
	cmd := &cobra.Command{
		Use:   "update-member <membership-id>",
		Short: "Update a member role",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if role == "" {
				output.Die(1, "--role is required")
			}
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			if err := client.UpdateMemberRole(orgID, args[0], apapi.RoleUpdateRequest{Role: role}); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Updated member %s.", args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&role, "role", "", "Role")
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	return cmd
}

func newPlatformOrganizationsRemoveMemberCmd() *cobra.Command {
	var yes bool
	var orgID string
	cmd := &cobra.Command{
		Use:   "remove-member <membership-id>",
		Short: "Remove a member from an organization",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "remove member")
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			if err := client.RemoveMember(orgID, args[0]); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Removed member %s.", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm removal")
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	return cmd
}
