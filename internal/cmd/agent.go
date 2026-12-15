package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/agentinstall"
	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func newAgentCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Install MainPath skills, rules, and MCP for local AI agents",
	}
	cmd.AddCommand(newAgentInstallCmd())
	cmd.AddCommand(newAgentStatusCmd())
	cmd.AddCommand(newAgentUpdateCmd())
	cmd.AddCommand(newAgentReportCmd())
	return cmd
}

func newAgentInstallCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "install",
		Short: "Copy bundled skills into Cursor, Claude Code, Codex, and write user MCP config",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runAgentInstall()
		},
	}
}

func newAgentUpdateCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: "Reinstall bundled skills from this MainPath binary (same as install)",
		RunE: func(_ *cobra.Command, _ []string) error {
			return runAgentInstall()
		},
	}
}

func newAgentStatusCmd() *cobra.Command {
	var asJSON bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show whether MainPath skills and MCP are installed",
		RunE: func(_ *cobra.Command, _ []string) error {
			result, err := agentinstall.Status()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if asJSON {
				return printJSON(result)
			}
			fmt.Printf("%s: %s\n", cmdname.Default(), result.Executable)
			fmt.Printf("plugin: %s\n", result.Version)
			for _, target := range result.Targets {
				fmt.Printf("%s\t%s\t%s\n", target.Name, target.Action, target.Path)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&asJSON, "json", false, "Print JSON")
	return cmd
}

func newAgentReportCmd() *cobra.Command {
	var subject, message, projectID, repositoryName, commitSHA, pipelineURL, category string
	cmd := &cobra.Command{
		Use:   "report",
		Short: "Report a MainPath blocker to platform operators",
		RunE: func(_ *cobra.Command, _ []string) error {
			if strings.TrimSpace(subject) == "" || strings.TrimSpace(message) == "" {
				output.Die(1, "subject and message are required")
			}
			client := requirePlatformClient()
			out, err := client.CreateAgentReport(apapi.AgentReportRequest{
				Subject:        subject,
				Message:        message,
				ProjectID:      projectID,
				RepositoryName: repositoryName,
				CommitSHA:      commitSHA,
				PipelineURL:    pipelineURL,
				Category:       category,
			})
			if err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("Reported (%s).", out.ID)
			return nil
		},
	}
	cmd.Flags().StringVar(&subject, "subject", "", "Short subject")
	cmd.Flags().StringVar(&message, "message", "", "What you tried and why you are blocked")
	cmd.Flags().StringVar(&projectID, "project", "", "Project id or slug")
	cmd.Flags().StringVar(&repositoryName, "repo", "", "Repository name")
	cmd.Flags().StringVar(&commitSHA, "sha", "", "Commit SHA")
	cmd.Flags().StringVar(&pipelineURL, "pipeline-url", "", "Pipeline URL")
	cmd.Flags().StringVar(&category, "category", "", "generated-file|unsupported-stack|pipeline-infra|permissions|other")
	return cmd
}

func runAgentInstall() error {
	result, err := agentinstall.Install()
	if err != nil {
		output.Die(1, "%v", err)
	}
	output.OK("Installed MainPath agent plugin %s.", result.Version)
	for _, target := range result.Targets {
		output.Info("%s → %s (%s)", target.Name, target.Path, target.Action)
		if target.Name == "codex-native-mcp" && target.Action == "manual" {
			output.Warn("Configure local Codex MCP manually: https://github.com/MainPath-AI/mainpath-cli/blob/main/docs/ai-integrations.md#full-development-tools")
		}
	}
	output.Info("Reload Cursor, Claude Code, or Codex so MCP and skills load.")
	return nil
}

func installAgentPluginBestEffort() {
	if _, err := agentinstall.Install(); err != nil {
		output.Warn("Could not install MainPath agent skills: %v", err)
		output.Warn("Run: %s", cmdname.Run("agent install"))
		return
	}
}

func installAgentPluginFromUpdatedBinary(binaryPath string) {
	cmd := exec.Command(binaryPath, "agent", "install")
	cmd.Stdout = os.Stderr
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		output.Warn("Updated CLI, but agent install failed: %v", err)
		output.Warn("Run: %s", cmdname.Run("agent install"))
	}
}
