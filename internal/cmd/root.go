package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/cliupdate"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
)

var (
	globalProfile     string
	globalBackendURL  string
	globalOrgSlug     string
	globalOrgID       string
	globalAPIKey      string
	cliReleaseVersion string
	cliReleaseBuild   string
)

func NewRootCmd(version, build string) *cobra.Command {
	cliReleaseVersion = version
	cliReleaseBuild = build
	root := &cobra.Command{
		Use:   cmdname.Current(),
		Short: "MainPath developer CLI",
		Long:  fmt.Sprintf("Developer tooling for doppelt.digital MainPath projects. The command is %s. ap still runs the same CLI.", cmdname.Default()),
		PersistentPreRun: func(_ *cobra.Command, _ []string) {
			bootstrap.ConfigureAsdfPath()
			auth.SetCommandOverrides(auth.CommandOverrides{
				Profile:          strings.TrimSpace(globalProfile),
				BackendURL:       strings.TrimSpace(globalBackendURL),
				OrganizationSlug: strings.TrimSpace(globalOrgSlug),
				OrganizationID:   strings.TrimSpace(globalOrgID),
				APIKey:           strings.TrimSpace(globalAPIKey),
			})
			cliupdate.MaybeScheduleBackgroundCheck(cliupdate.CurrentVersion{
				Version: version,
				Build:   build,
			})
		},
	}
	root.PersistentFlags().StringVar(&globalProfile, "profile", "", "Use credentials from a named stage profile")
	root.PersistentFlags().StringVar(&globalBackendURL, "backend-url", "", "Override MainPath backend URL")
	root.PersistentFlags().StringVar(&globalOrgSlug, "org-slug", "", "Override organization slug for this command")
	root.PersistentFlags().StringVar(&globalOrgID, "org-id", "", "Override organization ID for this command")
	root.PersistentFlags().StringVar(&globalAPIKey, "api-key", "", "Override API key for this command")
	root.Version = version
	if build != "" && build != "0" {
		root.Version = version + "-" + build
	}
	root.AddCommand(newRunLocalCmd())
	root.AddCommand(newFeedbackCmd())
	root.AddCommand(newGitCmd())
	root.AddCommand(newDevicesCmd())
	root.AddCommand(newBootstrapCmd())
	root.AddCommand(newDoctorCmd())
	root.AddCommand(newConfirmCmd())
	root.AddCommand(newWorkspaceCmd())
	root.AddCommand(newLoginCmd())
	root.AddCommand(newInitCmd())
	root.AddCommand(newLogoutCmd())
	root.AddCommand(newWhoamiCmd())
	root.AddCommand(newProfileCmd())
	root.AddCommand(newPlatformCmd())
	root.AddCommand(newMCPCmd(version))
	root.AddCommand(newSecretsCmd())
	root.AddCommand(newToolsCmd())
	root.AddCommand(newPortsCmd())
	root.AddCommand(newHomepageCmd())
	root.AddCommand(newAppCmd())
	root.AddCommand(newBackendCmd())
	root.AddCommand(newCLIUpdateCmd(version, build))
	root.AddCommand(newAgentCmd())
	root.AddCommand(newRemoteDevCmd())
	root.AddCommand(newTryCmd())
	root.AddCommand(newPipelinesCmd())
	root.AddCommand(newProjectLogsCmd())
	return root
}

func ensureCurrentCLI() {
	cliupdate.ApplyAndReexec(cliupdate.CurrentVersion{
		Version: cliReleaseVersion,
		Build:   cliReleaseBuild,
	})
}
