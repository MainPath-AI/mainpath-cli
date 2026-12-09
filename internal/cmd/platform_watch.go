package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

func newPlatformWatchCmd() *cobra.Command {
	var (
		projectID, workspaceID, organizationID, serverID, gitlabAccessID string
		intervalRaw, timeoutRaw                                          string
		asJSON                                                           bool
	)
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Wait until setup finishes for a project, workspace, organization, server, or access change",
		Long:  "Polls MainPath every 5s by default (same cadence as the web UI) until setup succeeds, fails, or times out. Output never mentions internal infrastructure terms.",
		RunE: func(_ *cobra.Command, _ []string) error {
			subject, entityID, err := pickWatchTarget(projectID, workspaceID, organizationID, serverID, gitlabAccessID)
			if err != nil {
				output.Die(1, "%v", err)
			}
			client := requirePlatformClient()
			return watchEntity(
				client,
				subject,
				entityID,
				parseDurationFlag(intervalRaw, provisioning.DefaultInterval),
				parseDurationFlag(timeoutRaw, provisioning.DefaultTimeout),
				asJSON,
			)
		},
	}
	cmd.Flags().StringVar(&projectID, "project", "", "Project ID")
	cmd.Flags().StringVar(&workspaceID, "workspace", "", "Workspace ID")
	cmd.Flags().StringVar(&organizationID, "organization", "", "Organization ID")
	cmd.Flags().StringVar(&serverID, "server", "", "Server credential ID")
	cmd.Flags().StringVar(&gitlabAccessID, "gitlab-access", "", "GitLab access entity ID")
	cmd.Flags().StringVar(&intervalRaw, "interval", "5s", "Poll interval (default 5s)")
	cmd.Flags().StringVar(&timeoutRaw, "timeout", "30m", "Watch timeout (default 30m)")
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print final status JSON")
	return cmd
}

func pickWatchTarget(projectID, workspaceID, organizationID, serverID, gitlabAccessID string) (provisioning.Subject, string, error) {
	set := 0
	var subject provisioning.Subject
	var id string
	if projectID != "" {
		set++
		subject, id = provisioning.SubjectProject, projectID
	}
	if workspaceID != "" {
		set++
		subject, id = provisioning.SubjectWorkspace, workspaceID
	}
	if organizationID != "" {
		set++
		subject, id = provisioning.SubjectOrganization, organizationID
	}
	if serverID != "" {
		set++
		subject, id = provisioning.SubjectServer, serverID
	}
	if gitlabAccessID != "" {
		set++
		subject, id = provisioning.SubjectGitlabAccess, gitlabAccessID
	}
	if set != 1 {
		return "", "", fmt.Errorf("exactly one of --project, --workspace, --organization, --server, --gitlab-access is required")
	}
	return subject, id, nil
}
