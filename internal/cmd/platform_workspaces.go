package cmd

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

func newPlatformWorkspacesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workspaces",
		Short: "Manage cloud workspaces",
	}
	cmd.AddCommand(newPlatformWorkspacesListCmd())
	cmd.AddCommand(newPlatformWorkspacesGetCmd())
	cmd.AddCommand(newPlatformWorkspacesCreateCmd())
	cmd.AddCommand(newPlatformWorkspacesUpdateCmd())
	cmd.AddCommand(newPlatformWorkspacesDeleteCmd())
	cmd.AddCommand(newPlatformWorkspacesStatusCmd())
	return cmd
}

func newPlatformWorkspacesListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List workspaces",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			workspaces, err := client.ListOrganizationWorkspaces()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(workspaces)
			}
			for _, ws := range workspaces {
				fmt.Printf("%s\t%s\t%s\t%s\t%s\n", ws.ID, ws.Name, ws.Flavor, ws.Location, ws.Scope)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformWorkspacesGetCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "get <workspace-id>",
		Short: "Get workspace details and connection info",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			selected, err := client.GetWorkspace(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			connection, err := client.GetWorkspaceConnection(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			payload := map[string]any{"workspace": selected, "connection": connection}
			if asJSON {
				return printJSON(payload)
			}
			fmt.Printf("Workspace: %s (%s)\n", selected.Name, selected.ID)
			fmt.Printf("Flavor: %s, Scope: %s, VM started: %t\n", selected.Flavor, selected.Scope, selected.VMStarted)
			fmt.Printf("Connection ready: %t, port: %d\n", connection.Ready, connection.Port)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformWorkspacesCreateCmd() *cobra.Command {
	var flavor, location, scope, projectID, description, userID string
	var projectIDs []string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a workspace",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			if userID == "" {
				profile, err := auth.GetMe(client.Credentials())
				if err != nil {
					output.Die(1, "%v", err)
				}
				userID = profile.ID
			}
			if err := apapi.ComingSoonWorkspaceFlavor(flavor); err != nil {
				output.Die(1, "%v", err)
			}
			normalizedLocation, err := apapi.NormalizeWorkspaceLocation(location)
			if err != nil {
				output.Die(1, "%v", err)
			}
			req := apapi.WorkspaceCreateRequest{UserID: userID, Flavor: flavor}
			if normalizedLocation != "" {
				req.Location = &normalizedLocation
			}
			if projectID != "" {
				req.ProjectID = &projectID
			}
			if scope != "" {
				req.Scope = &scope
			}
			if description != "" {
				req.Description = &description
			}
			if len(projectIDs) > 0 {
				req.ProjectIDs = projectIDs
			}
			result, err := client.CreateWorkspace(req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectWorkspace, result.Workspace.ID, result.Workspace.Name, provisioning.PhaseCreating, result.Sync)
			if err := printMutation(asJSON, "workspace", result.Workspace, status, fmt.Sprintf("Created workspace %s (%s).", result.Workspace.Name, result.Workspace.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectWorkspace, result.Workspace.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&flavor, "flavor", "ubuntu", "Workspace flavor (currently only ubuntu; macos and windows are coming soon)")
	cmd.Flags().StringVar(&location, "location", "", "Workspace location: cologne (Proxmox) or ovh (OVHcloud DE1)")
	cmd.Flags().StringVar(&scope, "scope", "", "Workspace scope: project or user")
	cmd.Flags().StringVar(&projectID, "project-id", "", "Project ID for project-scoped workspaces")
	cmd.Flags().StringArrayVar(&projectIDs, "project-ids", nil, "Initial project IDs for user-scoped workspaces")
	cmd.Flags().StringVar(&description, "description", "", "Workspace description")
	cmd.Flags().StringVar(&userID, "user-id", "", "Assignee user ID (defaults to current user)")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformWorkspacesUpdateCmd() *cobra.Command {
	var name, description string
	var desktopPort int
	var vmStarted, setVMStarted, watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "update <workspace-id>",
		Short: "Update a workspace",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			req := apapi.WorkspaceUpdateRequest{}
			if name != "" {
				req.Name = &name
			}
			if description != "" {
				req.Description = &description
			}
			if desktopPort > 0 {
				req.DesktopPort = &desktopPort
			}
			if setVMStarted {
				req.VMStarted = &vmStarted
			}
			result, err := client.UpdateWorkspace(args[0], req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectWorkspace, result.Workspace.ID, result.Workspace.Name, provisioning.PhaseUpdating, result.Sync)
			if err := printMutation(asJSON, "workspace", result.Workspace, status, fmt.Sprintf("Updated workspace %s.", result.Workspace.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectWorkspace, result.Workspace.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "Workspace name")
	cmd.Flags().StringVar(&description, "description", "", "Workspace description")
	cmd.Flags().IntVar(&desktopPort, "desktop-port", 0, "RDP desktop port")
	cmd.Flags().BoolVar(&vmStarted, "vm-started", false, "VM power state")
	cmd.Flags().BoolVar(&setVMStarted, "set-vm-started", false, "Apply --vm-started")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformWorkspacesDeleteCmd() *cobra.Command {
	var yes, watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "delete <workspace-id>",
		Short: "Delete a workspace",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete workspace")
			client := requirePlatformClient()
			sync, err := client.DeleteWorkspace(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectWorkspace, args[0], "", provisioning.PhaseDeleting, sync)
			if asJSON {
				if err := printJSON(map[string]any{"deleted": true, "workspaceId": args[0], "provisioning": status}); err != nil {
					return err
				}
			} else {
				output.OK("Deleted workspace %s.", args[0])
			}
			if watch {
				return watchEntity(client, provisioning.SubjectWorkspace, args[0], parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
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

func newPlatformWorkspacesStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status <workspace-id>",
		Short: "Show user-facing setup status for a workspace",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			status, err := provisioning.ResolveStatus(context.Background(), client, provisioning.SubjectWorkspace, args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(status)
			}
			fmt.Printf("%s\t%s\t%s\n", status.State, status.Phase, status.Message)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}
