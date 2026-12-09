package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

func newPlatformServersCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "servers",
		Short: "Manage organization servers (SSH, Hetzner, managed, Hostinger)",
	}
	cmd.AddCommand(newPlatformServersListCmd())
	cmd.AddCommand(newPlatformServersGetCmd())
	cmd.AddCommand(newPlatformServersCreateCmd())
	cmd.AddCommand(newPlatformServersUpdateCmd())
	cmd.AddCommand(newPlatformServersDeleteCmd())
	cmd.AddCommand(newPlatformServersMonitoringCmd())
	cmd.AddCommand(newPlatformServersSetMonitoringCmd())
	cmd.AddCommand(newPlatformServersSetFirewallCmd())
	cmd.AddCommand(newPlatformServersRotateRootCmd())
	cmd.AddCommand(newPlatformServersTunnelsCmd())
	return cmd
}

func newPlatformCredentialsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "credentials",
		Short: "Manage non-server organization credentials (webspace/FTP, SMTP, store accounts, cloud API tokens)",
	}
	cmd.AddCommand(newPlatformCredentialsListCmd())
	cmd.AddCommand(newPlatformCredentialsCreateCmd())
	cmd.AddCommand(newPlatformCredentialsUpdateCmd())
	cmd.AddCommand(newPlatformCredentialsDeleteCmd())
	cmd.AddCommand(newPlatformCredentialsSentryProjectsCmd())
	return cmd
}

func newPlatformServersListCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List servers in an organization",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			servers, err := client.ListServers(orgID)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(servers)
			}
			for _, s := range servers {
				fmt.Printf("%s\t%s\t%s\t%s\n", s.ID, s.Type, s.Slug, s.Name)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformServersGetCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "get <server-id>",
		Short: "Get server details",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			server, err := client.GetServer(orgID, args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(server)
			}
			fmt.Printf("Server: %s (%s)\nType: %s\n", server.Name, server.ID, server.Type)
			fmt.Printf("Monitoring: %v\nFirewall: %v\n", server.MonitorEnabled, server.FirewallEnabled)
			if server.TunnelID != "" {
				fmt.Printf("Tunnel: %s", server.TunnelID)
				if server.TunnelName != "" {
					fmt.Printf(" (%s)", server.TunnelName)
				}
				if server.TunnelType != "" {
					fmt.Printf(" [%s]", server.TunnelType)
				}
				fmt.Println()
			}
			if len(server.FirewallAllowedCidrs) > 0 {
				fmt.Printf("Firewall CIDRs: %s\n", strings.Join(server.FirewallAllowedCidrs, ", "))
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformServersCreateCmd() *cobra.Command {
	var orgID, typ, slug, name, description, configJSON, configFile string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a server credential",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			if typ == "" || slug == "" || name == "" {
				output.Die(1, "--type, --slug, and --name are required")
			}
			if !apapi.IsServerCredentialType(typ) {
				output.Die(1, "unsupported server type %q (use ssh, hetzner_server, managed_hetzner_server, hostinger_server)", typ)
			}
			cfg, err := loadStringMap(configJSON, configFile)
			if err != nil {
				output.Die(1, "%v", err)
			}
			req := apapi.CredentialCreateRequest{Type: typ, Slug: slug, Name: name, Configuration: cfg}
			if description != "" {
				req.Description = &description
			}
			result, err := client.CreateCredential(orgID, req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseCreating, result.Sync)
			if err := printMutation(asJSON, "server", result.Credential, status, fmt.Sprintf("Created server %s (%s).", result.Credential.Name, result.Credential.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, result.Credential.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&typ, "type", "", "Server type")
	cmd.Flags().StringVar(&slug, "slug", "", "Slug")
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().StringVar(&configJSON, "configuration-json", "", "Configuration JSON object")
	cmd.Flags().StringVar(&configFile, "configuration-file", "", "Path to configuration JSON object")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformServersUpdateCmd() *cobra.Command {
	var orgID, name, description, configJSON, configFile string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "update <server-id>",
		Short: "Update a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			req := apapi.CredentialUpdateRequest{}
			if name != "" {
				req.Name = &name
			}
			if description != "" {
				req.Description = &description
			}
			if configJSON != "" || configFile != "" {
				cfg, err := loadStringMap(configJSON, configFile)
				if err != nil {
					output.Die(1, "%v", err)
				}
				req.Configuration = cfg
			}
			result, err := client.UpdateCredential(orgID, args[0], req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
			if err := printMutation(asJSON, "server", result.Credential, status, fmt.Sprintf("Updated server %s.", result.Credential.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, result.Credential.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().StringVar(&configJSON, "configuration-json", "", "Configuration JSON object")
	cmd.Flags().StringVar(&configFile, "configuration-file", "", "Path to configuration JSON object")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformServersDeleteCmd() *cobra.Command {
	var orgID string
	var yes, watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "delete <server-id>",
		Short: "Delete a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete server")
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			sync, err := client.DeleteCredential(orgID, args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, args[0], "", provisioning.PhaseDeleting, sync)
			if asJSON {
				if err := printJSON(map[string]any{"deleted": true, "serverId": args[0], "provisioning": status}); err != nil {
					return err
				}
			} else {
				output.OK("Deleted server %s.", args[0])
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, args[0], parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformServersMonitoringCmd() *cobra.Command {
	var orgID string
	cmd := &cobra.Command{
		Use:   "monitoring <server-id>",
		Short: "Get server monitoring stats",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			stats, err := client.GetCredentialMonitoringStats(orgID, args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			return printJSON(stats)
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	return cmd
}

func newPlatformServersSetMonitoringCmd() *cobra.Command {
	var orgID string
	var enabled bool
	var enabledSet bool
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "set-monitoring <server-id>",
		Short: "Enable or disable automatic monitoring for a server",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if !enabledSet {
				output.Die(1, "--enabled is required (true or false)")
			}
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			result, err := client.SetCredentialMonitoring(orgID, args[0], enabled)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
			msg := fmt.Sprintf("Disabled monitoring for server %s.", result.Credential.ID)
			if enabled {
				msg = fmt.Sprintf("Enabled monitoring for server %s.", result.Credential.ID)
			}
			if err := printMutation(asJSON, "server", result.Credential, status, msg); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, result.Credential.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&enabled, "enabled", false, "Enable (true) or disable (false) monitoring")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.PreRun = func(cmd *cobra.Command, _ []string) {
		enabledSet = cmd.Flags().Changed("enabled")
	}
	return cmd
}

func newPlatformServersSetFirewallCmd() *cobra.Command {
	var orgID string
	var enabled bool
	var enabledSet bool
	var allowedCidrs []string
	var allowedCidrsSet bool
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "set-firewall <server-id>",
		Short: "Enable or disable the optional SSH firewall for a server",
		Long:  "Restricts SSH (port 22) to the given CIDRs. HTTP and HTTPS stay public. Platform and GitLab-runner CIDRs are always allowed.",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if !enabledSet {
				output.Die(1, "--enabled is required (true or false)")
			}
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			var cidrsArg *[]string
			if allowedCidrsSet {
				cidrsArg = &allowedCidrs
			}
			result, err := client.SetCredentialFirewall(orgID, args[0], enabled, cidrsArg)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
			msg := fmt.Sprintf("Disabled firewall for server %s.", result.Credential.ID)
			if enabled {
				msg = fmt.Sprintf("Enabled firewall for server %s.", result.Credential.ID)
			}
			if err := printMutation(asJSON, "server", result.Credential, status, msg); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, result.Credential.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&enabled, "enabled", false, "Enable (true) or disable (false) the SSH firewall")
	cmd.Flags().StringSliceVar(&allowedCidrs, "allowed-cidrs", nil, "CIDRs allowed to reach SSH in addition to the platform defaults")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	cmd.PreRun = func(cmd *cobra.Command, _ []string) {
		enabledSet = cmd.Flags().Changed("enabled")
		allowedCidrsSet = cmd.Flags().Changed("allowed-cidrs")
	}
	return cmd
}

func newPlatformServersRotateRootCmd() *cobra.Command {
	var orgID, kind string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "rotate-root <server-id>",
		Short: "Rotate root password for managed or Hetzner cloud servers",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			var result *apapi.CredentialMutationResult
			var err error
			switch kind {
			case "managed":
				result, err = client.RotateManagedServerRootPassword(orgID, args[0])
			case "hetzner":
				result, err = client.RotateHetznerServerRootPassword(orgID, args[0])
			default:
				output.Die(1, "--kind must be managed or hetzner")
			}
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
			if err := printMutation(asJSON, "server", result.Credential, status, fmt.Sprintf("Rotated root password for server %s.", args[0])); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, args[0], parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&kind, "kind", "managed", "managed or hetzner")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformCredentialsSentryProjectsCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "sentry-projects <credential-id>",
		Short: "List Sentry projects for a Sentry credential (for sentryUseExistingProject)",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			projects, err := client.ListSentryProjects(orgID, args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(projects)
			}
			for _, project := range projects {
				fmt.Printf("%s\t%s\t%s\n", project.Slug, project.Name, project.Platform)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformCredentialsListCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List non-server credentials",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			org, err := client.GetOrganization(orgID)
			if err != nil {
				output.Die(1, "%v", err)
			}
			var creds []apapi.OrganizationCredential
			for _, c := range org.Credentials {
				if !apapi.IsServerCredentialType(c.Type) {
					creds = append(creds, c)
				}
			}
			if asJSON {
				return printJSON(creds)
			}
			for _, c := range creds {
				fmt.Printf("%s\t%s\t%s\t%s\n", c.ID, c.Type, c.Slug, c.Name)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformCredentialsCreateCmd() *cobra.Command {
	var orgID, typ, slug, name, description, configJSON, configFile string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a non-server credential (webspace, smtp, store accounts, …)",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			if typ == "" || slug == "" || name == "" {
				output.Die(1, "--type, --slug, and --name are required")
			}
			if apapi.IsServerCredentialType(typ) {
				output.Die(1, "use `mp platform servers create` for server types")
			}
			cfg, err := loadStringMap(configJSON, configFile)
			if err != nil {
				output.Die(1, "%v", err)
			}
			req := apapi.CredentialCreateRequest{Type: typ, Slug: slug, Name: name, Configuration: cfg}
			if description != "" {
				req.Description = &description
			}
			result, err := client.CreateCredential(orgID, req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseCreating, result.Sync)
			if err := printMutation(asJSON, "credential", result.Credential, status, fmt.Sprintf("Created credential %s (%s).", result.Credential.Name, result.Credential.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, result.Credential.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&typ, "type", "", "Credential type")
	cmd.Flags().StringVar(&slug, "slug", "", "Slug")
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().StringVar(&configJSON, "configuration-json", "", "Configuration JSON object")
	cmd.Flags().StringVar(&configFile, "configuration-file", "", "Path to configuration JSON object")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformCredentialsUpdateCmd() *cobra.Command {
	var orgID, name, description, configJSON, configFile string
	var watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "update <credential-id>",
		Short: "Update a credential",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			req := apapi.CredentialUpdateRequest{}
			if name != "" {
				req.Name = &name
			}
			if description != "" {
				req.Description = &description
			}
			if configJSON != "" || configFile != "" {
				cfg, err := loadStringMap(configJSON, configFile)
				if err != nil {
					output.Die(1, "%v", err)
				}
				req.Configuration = cfg
			}
			result, err := client.UpdateCredential(orgID, args[0], req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, result.Credential.ID, result.Credential.Name, provisioning.PhaseUpdating, result.Sync)
			if err := printMutation(asJSON, "credential", result.Credential, status, fmt.Sprintf("Updated credential %s.", result.Credential.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, result.Credential.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().StringVar(&configJSON, "configuration-json", "", "Configuration JSON object")
	cmd.Flags().StringVar(&configFile, "configuration-file", "", "Path to configuration JSON object")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformCredentialsDeleteCmd() *cobra.Command {
	var orgID string
	var yes, watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "delete <credential-id>",
		Short: "Delete a credential",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete credential")
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			sync, err := client.DeleteCredential(orgID, args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectServer, args[0], "", provisioning.PhaseDeleting, sync)
			if asJSON {
				if err := printJSON(map[string]any{"deleted": true, "credentialId": args[0], "provisioning": status}); err != nil {
					return err
				}
			} else {
				output.OK("Deleted credential %s.", args[0])
			}
			if watch {
				return watchEntity(client, provisioning.SubjectServer, args[0], parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformServersTunnelsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "tunnels",
		Short: "Manage organization network tunnels (SSH jump, WireGuard, OpenVPN)",
	}
	cmd.AddCommand(newPlatformTunnelsListCmd())
	cmd.AddCommand(newPlatformTunnelsGetCmd())
	cmd.AddCommand(newPlatformTunnelsCreateCmd())
	cmd.AddCommand(newPlatformTunnelsUpdateCmd())
	cmd.AddCommand(newPlatformTunnelsDeleteCmd())
	cmd.AddCommand(newPlatformTunnelsTestCmd())
	cmd.AddCommand(newPlatformTunnelsReconnectCmd())
	return cmd
}

func newPlatformTunnelsListCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List network tunnels in an organization",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			tunnels, err := client.ListNetworkTunnels(orgID)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(tunnels)
			}
			for _, tunnel := range tunnels {
				fmt.Printf("%s\t%s\t%s\t%s\t%s\t%d\n", tunnel.ID, tunnel.Type, tunnel.Slug, tunnel.Name, tunnel.Status, tunnel.AssignedServerCount)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformTunnelsGetCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	var includeReverseKey bool
	cmd := &cobra.Command{
		Use:   "get <tunnel-id>",
		Short: "Get network tunnel details",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			tunnel, err := client.GetNetworkTunnel(orgID, args[0], includeReverseKey)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(tunnel)
			}
			fmt.Printf("Tunnel: %s (%s)\nType: %s\nStatus: %s\nAssigned servers: %d\n", tunnel.Name, tunnel.ID, tunnel.Type, tunnel.Status, tunnel.AssignedServerCount)
			if tunnel.StatusMessage != "" {
				fmt.Printf("Message:\n%s\n", tunnel.StatusMessage)
			}
			if tunnel.OpenVPNUsername != "" {
				fmt.Printf("OpenVPN user: %s\n", tunnel.OpenVPNUsername)
			}
			if tunnel.OpenVPNConfig != "" {
				fmt.Printf("OpenVPN config: stored (%d bytes)\n", len(tunnel.OpenVPNConfig))
			}
			if tunnel.OpenVPNSummary != nil {
				for _, remote := range tunnel.OpenVPNSummary.Remotes {
					fmt.Printf("OpenVPN remote: %s:%s", remote.Host, remote.Port)
					if tunnel.OpenVPNSummary.Proto != "" {
						fmt.Printf(" (%s)", tunnel.OpenVPNSummary.Proto)
					}
					fmt.Printf("\n")
				}
				if len(tunnel.OpenVPNSummary.WindowsOnlyOptions) > 0 {
					fmt.Printf("Windows-only options ignored on Linux: %s\n", strings.Join(tunnel.OpenVPNSummary.WindowsOnlyOptions, ", "))
				}
			}
			if tunnel.WireGuardConfig != "" {
				fmt.Printf("WireGuard config: stored (%d bytes)\n", len(tunnel.WireGuardConfig))
			}
			if tunnel.ReverseCommand != "" {
				fmt.Printf("Reverse command: %s\n", tunnel.ReverseCommand)
			}
			if includeReverseKey && tunnel.ReversePrivateKey != "" {
				fmt.Printf("Reverse private key is included; use --json to print it.\n")
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&includeReverseKey, "include-reverse-key", false, "Include reverse-SSH client private key (admin only)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformTunnelsCreateCmd() *cobra.Command {
	var orgID, typ, slug, name, description, mode, configJSON, configFile string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a network tunnel",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			if typ == "" || slug == "" || name == "" {
				output.Die(1, "--type, --slug, and --name are required")
			}
			cfg, err := loadStringMap(configJSON, configFile)
			if err != nil {
				output.Die(1, "%v", err)
			}
			req := apapi.NetworkTunnelCreateRequest{
				Type:          typ,
				Slug:          slug,
				Name:          name,
				Mode:          mode,
				Configuration: cfg,
			}
			if description != "" {
				req.Description = description
			}
			tunnel, err := client.CreateNetworkTunnel(orgID, req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(tunnel)
			}
			output.OK("Created tunnel %s (%s).", tunnel.Name, tunnel.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&typ, "type", "", "Tunnel type: ssh, wireguard, openvpn")
	cmd.Flags().StringVar(&slug, "slug", "", "Slug")
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().StringVar(&mode, "mode", "platform_client", "platform_client or peer_initiated")
	cmd.Flags().StringVar(&configJSON, "configuration-json", "", "Configuration JSON object")
	cmd.Flags().StringVar(&configFile, "configuration-file", "", "Path to configuration JSON object")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformTunnelsUpdateCmd() *cobra.Command {
	var orgID, name, description, configJSON, configFile string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "update <tunnel-id>",
		Short: "Update a network tunnel",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			req := apapi.NetworkTunnelUpdateRequest{}
			if name != "" {
				req.Name = &name
			}
			if description != "" {
				req.Description = &description
			}
			if configJSON != "" || configFile != "" {
				cfg, err := loadStringMap(configJSON, configFile)
				if err != nil {
					output.Die(1, "%v", err)
				}
				req.Configuration = cfg
			}
			tunnel, err := client.UpdateNetworkTunnel(orgID, args[0], req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(tunnel)
			}
			output.OK("Updated tunnel %s.", tunnel.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&name, "name", "", "Display name")
	cmd.Flags().StringVar(&description, "description", "", "Description")
	cmd.Flags().StringVar(&configJSON, "configuration-json", "", "Configuration JSON object")
	cmd.Flags().StringVar(&configFile, "configuration-file", "", "Path to configuration JSON object")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformTunnelsDeleteCmd() *cobra.Command {
	var orgID string
	var yes, asJSON bool
	cmd := &cobra.Command{
		Use:   "delete <tunnel-id>",
		Short: "Delete a network tunnel",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete tunnel")
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			if err := client.DeleteNetworkTunnel(orgID, args[0]); err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(map[string]any{"deleted": true, "tunnelId": args[0]})
			}
			output.OK("Deleted tunnel %s.", args[0])
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformTunnelsTestCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	var destHost string
	var destPort int
	cmd := &cobra.Command{
		Use:   "test <tunnel-id>",
		Short: "Bring a tunnel up and test the gateway hop",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			result, err := client.TestNetworkTunnel(orgID, args[0], destHost, destPort)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(result)
			}
			fmt.Printf("Status: %s\n", result.Tunnel.Status)
			fmt.Printf("Ok: %t\n", result.OK)
			message := result.Message
			if message == "" {
				message = result.Tunnel.StatusMessage
			}
			if message != "" {
				fmt.Printf("Message:\n%s\n", message)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().StringVar(&destHost, "dest-host", "", "Optional internal host to probe through the tunnel")
	cmd.Flags().IntVar(&destPort, "dest-port", 22, "Port for --dest-host (default 22)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformTunnelsReconnectCmd() *cobra.Command {
	var orgID string
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "reconnect <tunnel-id>",
		Short: "Reconnect a network tunnel",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			if orgID == "" {
				orgID = currentOrgID(client)
			}
			tunnel, err := client.ReconnectNetworkTunnel(orgID, args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(tunnel)
			}
			fmt.Printf("Status: %s\n", tunnel.Status)
			if tunnel.StatusMessage != "" {
				fmt.Printf("Message:\n%s\n", tunnel.StatusMessage)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&orgID, "organization-id", "", "Organization ID (default: session org)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func loadStringMap(inlineJSON, filePath string) (map[string]string, error) {
	var data []byte
	var err error
	switch {
	case filePath != "":
		data, err = os.ReadFile(filePath)
		if err != nil {
			return nil, err
		}
	case inlineJSON != "":
		data = []byte(inlineJSON)
	default:
		return map[string]string{}, nil
	}
	var out map[string]string
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("configuration JSON: %w", err)
	}
	return out, nil
}
