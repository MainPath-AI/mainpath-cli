package cmd

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
	"github.com/MainPath-AI/mainpath-cli/internal/projectexport"
	"github.com/MainPath-AI/mainpath-cli/internal/projectimport"
	"github.com/MainPath-AI/mainpath-cli/internal/projectspec"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

func newPlatformProjectsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "projects",
		Short: "Manage projects",
	}
	cmd.AddCommand(newPlatformProjectsListCmd())
	cmd.AddCommand(newPlatformProjectsRolloutCmd())
	cmd.AddCommand(newPlatformProjectsGetCmd())
	cmd.AddCommand(newPlatformProjectsCreateCmd())
	cmd.AddCommand(newPlatformProjectsUpdateCmd())
	cmd.AddCommand(newPlatformProjectsDeleteCmd())
	cmd.AddCommand(newPlatformProjectsStatusCmd())
	cmd.AddCommand(newPlatformProjectsCloneCmd())
	cmd.AddCommand(newPlatformProjectsImportLocalCmd())
	cmd.AddCommand(newPlatformProjectsDemoJSONCmd())
	cmd.AddCommand(newPlatformProjectsImportAndroidKeystoreCmd())
	cmd.AddCommand(newPlatformProjectsLoadTestsCmd())
	cmd.AddCommand(newProjectLogsCmd())
	cmd.AddCommand(newPlatformProjectsExportEmailCmd())
	return cmd
}

func newPlatformProjectsListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List projects",
		RunE: func(_ *cobra.Command, _ []string) error {
			client := requirePlatformClient()
			projects, err := client.ListProjects()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(projects)
			}
			for _, project := range projects {
				fmt.Printf("%s\t%s\t%s\n", project.ID, project.Slug, project.Name)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsGetCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "get <project-id>",
		Short: "Get full project details including repositories",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.GetProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(project)
			}
			fmt.Printf("Project: %s (%s)\n", project.Name, project.ID)
			fmt.Printf("Slug: %s\n", project.Slug)
			fmt.Printf("Repositories: %d\n", len(project.Repositories))
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsCreateCmd() *cobra.Command {
	var (
		fromJSON, slug, description, hostingMode, repositoriesJSON, membershipsJSON string
		watch                                                                       bool
		intervalRaw, timeoutRaw                                                     string
		asJSON                                                                      bool
	)
	cmd := &cobra.Command{
		Use:   "create [name]",
		Short: "Create a project (prefer --from-json for full composition)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			var req apapi.ProjectCreateRequest
			var err error
			if fromJSON != "" {
				req, err = loadProjectCreateFromJSON(fromJSON)
				if err != nil {
					output.Die(1, "%v", err)
				}
			} else {
				if len(args) == 0 {
					output.Die(1, "name argument or --from-json is required")
				}
				req = apapi.ProjectCreateRequest{Name: args[0]}
				if slug != "" {
					req.Slug = &slug
				}
				if description != "" {
					req.Description = &description
				}
				if hostingMode != "" {
					req.HostingMode = &hostingMode
				}
				if repositoriesJSON != "" {
					if err := json.Unmarshal([]byte(repositoriesJSON), &req.Repositories); err != nil {
						output.Die(1, "repositories-json: %v", err)
					}
				}
				if membershipsJSON != "" {
					if err := json.Unmarshal([]byte(membershipsJSON), &req.Memberships); err != nil {
						output.Die(1, "memberships-json: %v", err)
					}
				}
			}
			req.Memberships, err = ensureProjectMemberships(client, req.Memberships)
			if err != nil {
				output.Die(1, "%v", err)
			}
			result, err := client.CreateProject(req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectProject, result.Project.ID, result.Project.Name, provisioning.PhaseCreating, result.Sync)
			if err := printMutation(asJSON, "project", result.Project, status, fmt.Sprintf("Created project %s (%s).", result.Project.Name, result.Project.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectProject, result.Project.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&fromJSON, "from-json", "", "Path to project create JSON (see demo-json)")
	cmd.Flags().StringVar(&slug, "slug", "", "Project slug")
	cmd.Flags().StringVar(&description, "description", "", "Project description")
	cmd.Flags().StringVar(&hostingMode, "hosting-mode", "", "Hosting mode: none, customer or managed")
	cmd.Flags().StringVar(&repositoriesJSON, "repositories-json", "", "Repositories JSON array")
	cmd.Flags().StringVar(&membershipsJSON, "memberships-json", "", "Memberships JSON array")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsUpdateCmd() *cobra.Command {
	var (
		fromJSON, name, description, hostingMode, repositoriesJSON, membershipsJSON string
		watch                                                                       bool
		intervalRaw, timeoutRaw                                                     string
		asJSON                                                                      bool
	)
	cmd := &cobra.Command{
		Use:   "update <project-id>",
		Short: "Update a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			var req apapi.ProjectUpdateRequest
			var err error
			if fromJSON != "" {
				req, err = loadProjectUpdateFromJSON(fromJSON)
				if err != nil {
					output.Die(1, "%v", err)
				}
			} else {
				if name != "" {
					req.Name = &name
				}
				if description != "" {
					req.Description = &description
				}
				if hostingMode != "" {
					req.HostingMode = &hostingMode
				}
				if repositoriesJSON != "" {
					if err := json.Unmarshal([]byte(repositoriesJSON), &req.Repositories); err != nil {
						output.Die(1, "repositories-json: %v", err)
					}
				}
				if membershipsJSON != "" {
					if err := json.Unmarshal([]byte(membershipsJSON), &req.Memberships); err != nil {
						output.Die(1, "memberships-json: %v", err)
					}
				}
			}
			result, err := client.UpdateProject(args[0], req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectProject, result.Project.ID, result.Project.Name, provisioning.PhaseUpdating, result.Sync)
			if err := printMutation(asJSON, "project", result.Project, status, fmt.Sprintf("Updated project %s.", result.Project.ID)); err != nil {
				return err
			}
			if watch {
				return watchEntity(client, provisioning.SubjectProject, result.Project.ID, parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&fromJSON, "from-json", "", "Path to project update JSON")
	cmd.Flags().StringVar(&name, "name", "", "Project name")
	cmd.Flags().StringVar(&description, "description", "", "Project description")
	cmd.Flags().StringVar(&hostingMode, "hosting-mode", "", "Hosting mode: none, customer or managed")
	cmd.Flags().StringVar(&repositoriesJSON, "repositories-json", "", "Repositories JSON array")
	cmd.Flags().StringVar(&membershipsJSON, "memberships-json", "", "Memberships JSON array")
	cmd.Flags().BoolVar(&watch, "watch", false, "Wait until setup finishes")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsDeleteCmd() *cobra.Command {
	var yes, watch, asJSON bool
	var intervalRaw, timeoutRaw string
	cmd := &cobra.Command{
		Use:   "delete <project-id>",
		Short: "Delete a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete project")
			client := requirePlatformClient()
			sync, err := client.DeleteProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			status := provisioning.StatusFromSync(provisioning.SubjectProject, args[0], "", provisioning.PhaseDeleting, sync)
			if asJSON {
				if err := printJSON(map[string]any{"deleted": true, "projectId": args[0], "provisioning": status}); err != nil {
					return err
				}
			} else {
				output.OK("Deleted project %s.", args[0])
			}
			if watch {
				return watchEntity(client, provisioning.SubjectProject, args[0], parseDurationFlag(intervalRaw, provisioning.DefaultInterval), parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout), asJSON)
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

func newPlatformProjectsStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status <project-id>",
		Short: "Show user-facing setup status for a project",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			status, err := provisioning.ResolveStatus(context.Background(), client, provisioning.SubjectProject, args[0])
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

func newPlatformProjectsCloneCmd() *cobra.Command {
	var (
		workspaceRoot string
		flatLayout    bool
		gitToken      string
		skipSetup     bool
		asJSON        bool
	)
	cmd := &cobra.Command{
		Use:   "clone <project-ref>",
		Short: "Clone or update all repositories for a project locally",
		Long: `Clone or update all Git repositories for a project into the local workspace.

Project reference can be a project ID, a slug in the current organization, or org/project.`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}

			result, err := projectclone.CloneProject(client, project, projectclone.Options{
				WorkspaceRoot: workspaceRoot,
				FlatLayout:    flatLayout,
				GitToken:      gitToken,
				SkipSetup:     skipSetup,
				OnProgress: func(message string) {
					if !asJSON {
						fmt.Println(message)
					}
				},
			})
			if err != nil {
				output.Die(1, "%v", err)
			}

			if asJSON {
				return printJSON(result)
			}

			for _, warning := range result.SetupWarnings {
				output.Warn("%s", warning)
			}
			output.OK("Project cloned to %s.", result.ProjectPath)
			return nil
		},
	}
	cmd.Flags().StringVar(&workspaceRoot, "workspace-root", "", "Workspace base directory (default: ~/Documents/MainPath or AP_WORKSPACE_ROOT)")
	cmd.Flags().BoolVar(&flatLayout, "flat-layout", false, "Use {workspace-root}/{project-slug} instead of {workspace-root}/{org-slug}/{project-slug}")
	cmd.Flags().StringVar(&gitToken, "git-token", "", "GitLab personal access token (default: platform credential store or API ensure-native-app)")
	cmd.Flags().BoolVar(&skipSetup, "skip-setup", false, "Only clone/update repositories; skip hooks and local-configuration links")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsImportLocalCmd() *cobra.Command {
	var (
		name, slug, description, repositoriesJSON, workspaceRoot, gitToken, resumeID string
		flatLayout, skipSetup, skipCommit, asJSON                                    bool
		intervalRaw, timeoutRaw                                                      string
	)
	cmd := &cobra.Command{
		Use:   "import-local <path> [name]",
		Short: "Import a local source tree into a new MainPath project",
		Long: `Detect supported stacks in a local directory, create a platform project, wait until
setup is ready, clone the generated repos into the workspace, overlay the local files
(never .git or generated .gitlab-ci.yml / env/*.generated.env), then auto-commit and push. Repeating the same command resumes the saved import.

Requires ` + cmdname.Run("login") + `. Equivalent MCP tool: platform_projects_import_local.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(command *cobra.Command, args []string) error {
			client := requirePlatformClient()
			localPath := args[0]
			projectName := name
			if len(args) == 2 && strings.TrimSpace(args[1]) != "" {
				projectName = args[1]
			}
			if strings.TrimSpace(projectName) == "" {
				output.Die(1, "project name is required (argument or --name)")
			}
			var mappings []projectimport.Mapping
			if repositoriesJSON != "" {
				if err := json.Unmarshal([]byte(repositoriesJSON), &mappings); err != nil {
					output.Die(1, "repositories-json: %v", err)
				}
			}
			opts := projectimport.Options{
				Path:          localPath,
				ResumeID:      resumeID,
				Name:          projectName,
				Slug:          slug,
				Description:   description,
				Mappings:      mappings,
				WorkspaceRoot: workspaceRoot,
				FlatLayout:    flatLayout,
				GitToken:      gitToken,
				SkipSetup:     skipSetup,
				SkipCommit:    skipCommit,
				Interval:      parseDurationFlag(intervalRaw, provisioning.DefaultInterval),
				Timeout:       parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout),
				OnProgress: func(message string) {
					if !asJSON {
						fmt.Println(message)
					}
				},
			}
			result, err := projectimport.ImportLocal(command.Context(), client, opts)
			if err != nil {
				if asJSON {
					if result == nil {
						result = &projectimport.Result{Phase: "validation"}
					}
					result.Error = err.Error()
					if printErr := printJSON(result); printErr != nil {
						return printErr
					}
				} else if result != nil {
					output.Warn("Import %s stopped during %s (project %s). Repeat the same command with --resume %s.", result.ResumeID, result.Phase, result.Project.ID, result.ResumeID)
				}
				return err
			}
			if asJSON {
				return printJSON(result)
			}
			dest := ""
			if result.Clone != nil {
				dest = result.Clone.ProjectPath
			}
			output.OK("Imported project %s (%s) to %s.", result.Project.Name, result.Project.ID, dest)
			return nil
		},
	}
	cmd.Flags().StringVar(&resumeID, "resume", "", "Resume the matching saved import by its resumeId (same source, project and options)")
	cmd.Flags().StringVar(&name, "name", "", "Project name (or pass as second argument)")
	cmd.Flags().StringVar(&slug, "slug", "", "Project slug (default: derived from name)")
	cmd.Flags().StringVar(&description, "description", "", "Project description")
	cmd.Flags().StringVar(&repositoriesJSON, "repositories-json", "", "Optional repo mapping JSON array: [{\"path\":\"homepage\",\"name\":\"Marketing\"}]")
	cmd.Flags().StringVar(&workspaceRoot, "workspace-root", "", "Workspace base directory (default: ~/Documents/MainPath or AP_WORKSPACE_ROOT)")
	cmd.Flags().BoolVar(&flatLayout, "flat-layout", false, "Use {workspace-root}/{project-slug} instead of {workspace-root}/{org-slug}/{project-slug}")
	cmd.Flags().StringVar(&gitToken, "git-token", "", "GitLab personal access token (default: platform credential store)")
	cmd.Flags().BoolVar(&skipSetup, "skip-setup", false, "Only clone/update repositories; skip hooks and local-configuration links")
	cmd.Flags().BoolVar(&skipCommit, "skip-commit", false, "Overlay files but do not auto-commit or push")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Watch poll interval")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsDemoJSONCmd() *cobra.Command {
	var outPath string
	var minimal bool
	cmd := &cobra.Command{
		Use:   "demo-json",
		Short: "Print or write a demo project JSON suitable for create --from-json",
		RunE: func(_ *cobra.Command, _ []string) error {
			data, err := projectspec.DemoJSON(minimal)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if outPath == "" {
				_, err = os.Stdout.Write(append(data, '\n'))
				return err
			}
			if err := os.WriteFile(outPath, append(data, '\n'), 0o644); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Wrote demo JSON to %s.", outPath)
			return nil
		},
	}
	cmd.Flags().StringVarP(&outPath, "output", "o", "", "Write to file instead of stdout")
	cmd.Flags().BoolVar(&minimal, "minimal", false, "Emit a smaller starter project")
	return cmd
}

func newPlatformProjectsExportEmailCmd() *cobra.Command {
	var (
		to, language, message, outPath, gitToken, workspaceRoot           string
		unencrypted, notify, skipCode, skipSecrets, skipLoadTests, asJSON bool
	)
	cmd := &cobra.Command{
		Use:   "export-email <project-ref>",
		Short: "Build a project export ZIP and email a download link",
		Long: `Erstellt einen Windows-Explorer-tauglichen Projekt-Export (Standard-ZIP,
kein AES) mit Secrets, Code-Archiven und Lasttests und sendet einen
Download-Link per E-Mail. AES-verschlüsselte ZIPs gibt es nur in der
Web-Oberfläche — hier ist --unencrypted Pflicht.

Code kommt bevorzugt von den Clone-URLs (z. B. gitlab.com), sonst aus dem
lokalen Workspace, sonst von der Plattform-Archiv-API.`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if !unencrypted {
				output.Die(1, "CLI-Export ist nur als Standard-ZIP möglich. Bitte --unencrypted setzen.")
			}
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			result, err := projectexport.ExportEmail(client, project, projectexport.Options{
				RecipientEmail:   strings.TrimSpace(to),
				Language:         language,
				Message:          message,
				Encrypted:        false,
				NotifyOnDownload: notify,
				IncludeCode:      !skipCode,
				IncludeSecrets:   !skipSecrets,
				IncludeLoadTests: !skipLoadTests,
				WorkspaceRoot:    workspaceRoot,
				GitToken:         gitToken,
				OutPath:          outPath,
				Progress:         func(step string) { output.Info("%s", step) },
			})
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(result)
			}
			output.OK("Export %s an %s gesendet (gültig bis %s, %d Bytes).", result.Filename, result.SentTo, result.ExpiresAt, result.Bytes)
			for _, warning := range result.Warnings {
				output.Warn("%s", warning)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&to, "to", "", "Recipient email")
	_ = cmd.MarkFlagRequired("to")
	cmd.Flags().StringVar(&language, "language", "de", "Mail language (de or en)")
	cmd.Flags().StringVar(&message, "message", "", "Optional note in the mail")
	cmd.Flags().BoolVar(&unencrypted, "unencrypted", false, "Do not AES-encrypt the ZIP (Windows Explorer can open it)")
	cmd.Flags().BoolVar(&notify, "notify-on-download", false, "Mail the exporter when the link is used")
	cmd.Flags().BoolVar(&skipCode, "skip-code", false, "Omit repository archives")
	cmd.Flags().BoolVar(&skipSecrets, "skip-secrets", false, "Omit secrets")
	cmd.Flags().BoolVar(&skipLoadTests, "skip-load-tests", false, "Omit k6 reports")
	cmd.Flags().StringVar(&outPath, "out", "", "Also write the ZIP to this path")
	cmd.Flags().StringVar(&gitToken, "git-token", "", "Override git token for clone URLs")
	cmd.Flags().StringVar(&workspaceRoot, "workspace-root", "", "Local MainPath workspace root")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsImportAndroidKeystoreCmd() *cobra.Command {
	var (
		frontendConfigurationID, variantID, keystoreFile, keystoreBase64 string
		keystorePassword, keystorePasswordFile, keyPassword, keyAlias    string
		asJSON                                                           bool
	)
	cmd := &cobra.Command{
		Use:   "import-android-keystore <project-id>",
		Short: "Import an Android upload keystore for an app or whitelabel variant",
		Long: `Importiert einen bestehenden Android-Upload-Keystore (JKS/BKS) in MainPath.

Für Whitelabel-Apps --variant-id setzen (z. B. demo-live). Ohne Variante gilt der Keystore
für die angegebene Frontend-Komponente (z. B. android).

Der Import speichert den Keystore serverseitig und stößt die IaC-Aktualisierung an,
damit CI künftig denselben Upload-Schlüssel verwendet wie Play Console.`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if strings.TrimSpace(frontendConfigurationID) == "" {
				output.Die(1, "--frontend-configuration-id is required (e.g. android)")
			}
			if strings.TrimSpace(keystorePassword) == "" && strings.TrimSpace(keystorePasswordFile) != "" {
				raw, err := os.ReadFile(keystorePasswordFile)
				if err != nil {
					output.Die(1, "keystore password file: %v", err)
				}
				keystorePassword = strings.TrimSpace(string(raw))
			}
			if strings.TrimSpace(keystorePassword) == "" {
				output.Die(1, "--keystore-password or --keystore-password-file is required")
			}
			payload := strings.TrimSpace(keystoreBase64)
			if payload == "" {
				if strings.TrimSpace(keystoreFile) == "" {
					output.Die(1, "--keystore-file or --keystore-base64 is required")
				}
				raw, err := os.ReadFile(keystoreFile)
				if err != nil {
					output.Die(1, "keystore file: %v", err)
				}
				payload = base64.StdEncoding.EncodeToString(raw)
			}
			req := apapi.ImportAndroidKeystoreRequest{
				FrontendConfigurationID: strings.TrimSpace(frontendConfigurationID),
				VariantID:               strings.TrimSpace(variantID),
				KeystoreBase64:          payload,
				KeystorePassword:        keystorePassword,
				KeyPassword:             strings.TrimSpace(keyPassword),
				KeyAlias:                strings.TrimSpace(keyAlias),
			}
			status, err := client.ImportAndroidKeystore(project.ID, req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(status)
			}
			alias := ""
			if status.Alias != nil {
				alias = *status.Alias
			}
			sha1 := ""
			if status.SHA1 != nil {
				sha1 = *status.SHA1
			}
			if req.VariantID != "" {
				output.OK("Imported Android upload keystore for project %s variant %s (source=%s alias=%s sha1=%s).", project.ID, req.VariantID, status.Source, alias, sha1)
			} else {
				output.OK("Imported Android upload keystore for project %s frontend %s (source=%s alias=%s sha1=%s).", project.ID, req.FrontendConfigurationID, status.Source, alias, sha1)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&frontendConfigurationID, "frontend-configuration-id", "", "Frontend configuration id (e.g. android)")
	cmd.Flags().StringVar(&variantID, "variant-id", "", "Whitelabel variant id (omit for a static app)")
	cmd.Flags().StringVar(&keystoreFile, "keystore-file", "", "Path to the JKS/BKS keystore file")
	cmd.Flags().StringVar(&keystoreBase64, "keystore-base64", "", "Keystore as base64 (alternative to --keystore-file)")
	cmd.Flags().StringVar(&keystorePassword, "keystore-password", "", "Keystore password")
	cmd.Flags().StringVar(&keystorePasswordFile, "keystore-password-file", "", "File containing the keystore password")
	cmd.Flags().StringVar(&keyPassword, "key-password", "", "Key password if different from the keystore password")
	cmd.Flags().StringVar(&keyAlias, "key-alias", "", "Key alias (default: upload)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsLoadTestsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "load-tests",
		Short: "Start and inspect k6 load tests for a project",
	}
	cmd.AddCommand(newPlatformProjectsLoadTestsListCmd())
	cmd.AddCommand(newPlatformProjectsLoadTestsStartCmd())
	cmd.AddCommand(newPlatformProjectsLoadTestsGetCmd())
	cmd.AddCommand(newPlatformProjectsLoadTestsDeleteCmd())
	return cmd
}

func newPlatformProjectsLoadTestsListCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "list <project-id>",
		Short: "List k6 scenarios and recent load-test runs",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			overview, err := client.ListProjectLoadTests(project.ID)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(overview)
			}
			fmt.Printf("Scenarios: %d\n", len(overview.Scenarios))
			for _, scenario := range overview.Scenarios {
				fmt.Printf("  %s\t%s\t%s\n", scenario.ID, scenario.Profile, scenario.Title)
			}
			fmt.Printf("Runs: %d\n", len(overview.Runs))
			for _, run := range overview.Runs {
				fmt.Printf("  %s\t%s\t%s\t%s\t%s\n", run.ID, run.Environment, run.Scenario, run.Status, run.StartedAt)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsLoadTestsStartCmd() *cobra.Command {
	var (
		environment, scenario, profile, duration, dynamicSlug string
		vus                                                   int
		confirmProd, asJSON                                   bool
	)
	cmd := &cobra.Command{
		Use:   "start <project-id>",
		Short: "Start a k6 load or smoke test against an environment",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			req := apapi.StartK6LoadTestRequest{
				Environment: environment,
				Scenario:    scenario,
				Profile:     profile,
				Duration:    duration,
				DynamicSlug: dynamicSlug,
				ConfirmProd: confirmProd || environment == "prod",
			}
			if vus > 0 {
				req.Vus = &vus
			}
			run, err := client.StartProjectLoadTest(project.ID, req)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(run)
			}
			fmt.Printf("%s\t%s\t%s\t%s\n", run.ID, run.Scenario, run.Status, run.StartedAt)
			if run.PipelineWebURL != nil && *run.PipelineWebURL != "" {
				fmt.Printf("%s\n", *run.PipelineWebURL)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&environment, "env", "dev", "Target environment: dev, prod, or dynamic")
	cmd.Flags().StringVar(&scenario, "scenario", "", "Scenario id from k6/scenarios.json")
	cmd.Flags().StringVar(&profile, "k6-profile", "", "smoke or load (not --profile, that selects CLI credentials)")
	cmd.Flags().IntVar(&vus, "vus", 0, "Virtual users (capped by the backend)")
	cmd.Flags().StringVar(&duration, "duration", "", "Duration such as 30s or 2m")
	cmd.Flags().StringVar(&dynamicSlug, "dynamic-slug", "", "Required when --env=dynamic")
	cmd.Flags().BoolVar(&confirmProd, "confirm-prod", false, "Confirm a production load test")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsLoadTestsGetCmd() *cobra.Command {
	var asJSON, withReport bool
	cmd := &cobra.Command{
		Use:   "get <project-id> <run-id>",
		Short: "Get one load-test run, optionally including the HTML report",
		Args:  cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			var run *apapi.K6LoadTestRun
			if withReport {
				run, err = client.GetProjectLoadTestReport(project.ID, args[1])
			} else {
				run, err = client.GetProjectLoadTest(project.ID, args[1])
			}
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(run)
			}
			fmt.Printf("Run: %s\n", run.ID)
			fmt.Printf("Status: %s\n", run.Status)
			fmt.Printf("Scenario: %s\n", run.Scenario)
			fmt.Printf("Environment: %s\n", run.Environment)
			if run.HasReport {
				fmt.Printf("Report: available\n")
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&withReport, "report", false, "Include HTML/summary payload")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newPlatformProjectsLoadTestsDeleteCmd() *cobra.Command {
	var yes, asJSON bool
	cmd := &cobra.Command{
		Use:   "delete <project-id> <run-id>",
		Short: "Delete a load-test run and its GitLab pipeline jobs",
		Args:  cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			requireYesFlag(yes, "delete load test")
			client := requirePlatformClient()
			project, err := client.ResolveProject(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if err := client.DeleteProjectLoadTest(project.ID, args[1]); err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(map[string]any{"deleted": true, "id": args[1]})
			}
			output.OK("Deleted load test %s.", args[1])
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "Confirm deletion")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}
