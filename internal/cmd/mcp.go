package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/mcp"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newMCPCmd(version string) *cobra.Command {
	cmd := &cobra.Command{
		Use:    "mcp",
		Short:  "Model Context Protocol integration",
		Hidden: false,
	}
	cmd.AddCommand(newMCPServeCmd(version))
	return cmd
}

func newMCPServeCmd(version string) *cobra.Command {
	var scope mcp.FeedbackScope
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Start MainPath MCP server over stdio",
		RunE: func(_ *cobra.Command, _ []string) error {
			if scope.Instance == "" && (scope.Only || scope.Project != "" || scope.LegacyAgent != "" || scope.UserAdmin) {
				return fmt.Errorf("Provide --feedback-instance to configure local feedback")
			}
			if scope.UserAdmin && scope.LegacyAgent != "" {
				return fmt.Errorf("--feedback-user-admin cannot be used with --feedback-agent")
			}
			if err := mcp.ServeWithFeedback(version, scope); err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&scope.Instance, "feedback-instance", "", "Limit feedback tools to this local website instance")
	cmd.Flags().StringVar(&scope.LegacyAgent, "feedback-agent", "", "Agent registration for older configurations")
	_ = cmd.Flags().MarkHidden("feedback-agent")
	cmd.Flags().StringVar(&scope.Project, "feedback-project", "", "Project ID for an imported installation")
	cmd.Flags().BoolVar(&scope.Only, "feedback-only", false, "Expose only local feedback tools")
	cmd.Flags().BoolVar(&scope.UserAdmin, "feedback-user-admin", false, "Allow reading and updating profiles within the selected feedback project")
	return cmd
}
