package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newPlatformCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "platform",
		Short: "Manage MainPath resources",
	}
	cmd.AddCommand(newPlatformWorkspacesCmd())
	cmd.AddCommand(newPlatformProjectsCmd())
	cmd.AddCommand(newPlatformOrganizationsCmd())
	cmd.AddCommand(newPlatformServersCmd())
	cmd.AddCommand(newPlatformCredentialsCmd())
	cmd.AddCommand(newPlatformComputersCmd())
	cmd.AddCommand(newPlatformWatchCmd())
	return cmd
}

func newPlatformComputersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "computers",
		Short: "Manage developer computers",
	}
	cmd.AddCommand(newPlatformComputersListCmd())
	cmd.AddCommand(newPlatformComputersGetCmd())
	cmd.AddCommand(newPlatformComputersUpdateCmd())
	cmd.AddCommand(newPlatformComputersDeleteCmd())
	return cmd
}

func newPlatformComputersListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List developer computers",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			computers, err := client.ListComputers()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(computers)
			}
			for _, computer := range computers {
				fmt.Printf("%s\t%s\t%s\n", computer.ID, computer.DisplayName, computer.PublicHostname)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformComputersGetCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "get <computer-id>",
		Short: "Get developer computer details",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			computer, err := client.GetComputer(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(computer)
			}
			fmt.Printf("Computer: %s (%s)\n", computer.DisplayName, computer.ID)
			fmt.Printf("Hostname: %s\n", computer.PublicHostname)
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformComputersUpdateCmd() *cobra.Command {
	var displayName string
	var remoteDevEnabled bool
	var setRemoteDevEnabled bool
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "update <computer-id>",
		Short: "Update a developer computer",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			req := apapi.ComputerUpdateRequest{}
			if displayName != "" {
				req.DisplayName = &displayName
			}
			if setRemoteDevEnabled {
				req.RemoteDevEnabled = &remoteDevEnabled
			}
			computer, err := client.UpdateComputer(args[0], req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(computer)
			}
			output.OK("Updated computer %s.", computer.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&displayName, "display-name", "", "Display name")
	cmd.Flags().BoolVar(&remoteDevEnabled, "remote-dev-enabled", false, "Enable remote development")
	cmd.Flags().BoolVar(&setRemoteDevEnabled, "set-remote-dev-enabled", false, "Apply --remote-dev-enabled")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformComputersDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <computer-id>",
		Short: "Delete a developer computer",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete computer")
			client := requirePlatformClient()
			if err := client.DeleteComputer(args[0]); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Deleted computer %s.", args[0])
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion")
	return cmd
}
