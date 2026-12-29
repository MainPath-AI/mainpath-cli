package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/MainPath-AI/mainpath-cli/internal/feedback"
)

func newFeedbackCmd() *cobra.Command {
	root := &cobra.Command{Use: "feedback", Short: "Manage local MainPath Feedback instances"}
	var name, target, image string
	start := &cobra.Command{Use: "start", Short: "Attach feedback to a running website", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		result, err := feedback.Start(cmd.Context(), name, target, image)
		if err != nil {
			return err
		}
		fmt.Fprintln(cmd.OutOrStdout(), result.URL+result.ReviewPath)
		return nil
	}}
	start.Flags().StringVar(&name, "name", "", "Instance ID")
	start.Flags().StringVar(&target, "url", "", "Website URL")
	start.Flags().StringVar(&image, "image", "", "Image reference for local builds or a pinned release")
	_ = start.MarkFlagRequired("name")
	_ = start.MarkFlagRequired("url")
	root.AddCommand(start)

	instances := &cobra.Command{Use: "instances", Short: "List feedback instances and their websites"}
	instances.AddCommand(&cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		rows, err := feedback.List(cmd.Context())
		if err != nil {
			return err
		}
		for _, row := range rows {
			state := "stopped"
			if row.Running {
				state = "running"
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\t%s\t%s\n", row.ID, state, row.Target, row.URL)
		}
		return nil
	}})
	root.AddCommand(instances)

	var projectsInstance string
	projects := &cobra.Command{Use: "projects", Short: "Find the project ID for an imported instance"}
	projects.PersistentFlags().StringVar(&projectsInstance, "instance", "", "Feedback instance")
	projects.AddCommand(&cobra.Command{Use: "list", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		id, err := chooseFeedbackInstance(cmd, projectsInstance)
		if err != nil {
			return err
		}
		raw, err := feedback.Call(cmd.Context(), id, map[string]any{"action": "projects"})
		if err == nil {
			fmt.Fprintln(cmd.OutOrStdout(), string(raw))
		}
		return err
	}})
	root.AddCommand(projects)

	var stopID string
	stop := &cobra.Command{Use: "stop", Short: "Stop an instance and preserve its feedback", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		id, err := chooseFeedbackInstance(cmd, stopID)
		if err != nil {
			return err
		}
		return feedback.Stop(cmd.Context(), id)
	}}
	stop.Flags().StringVar(&stopID, "instance", "", "Feedback instance")
	root.AddCommand(stop)

	var instance, project string
	users := &cobra.Command{Use: "users", Short: "Manage website accounts"}
	users.PersistentFlags().StringVar(&instance, "instance", "", "Feedback instance")
	users.PersistentFlags().StringVar(&project, "project", "", "Project ID for an imported installation with several projects")
	for _, action := range []string{"list", "get", "add", "reset", "disable", "enable", "grant"} {
		use := action + " <email>"
		args := cobra.ExactArgs(1)
		if action == "list" {
			use = action
			args = cobra.NoArgs
		}
		var display string
		var replace bool
		command := &cobra.Command{Use: use, Args: args, RunE: func(cmd *cobra.Command, args []string) error {
			id, err := chooseFeedbackInstance(cmd, instance)
			if err != nil {
				return err
			}
			request := map[string]any{"action": action}
			if action == "list" {
				request["action"] = "users"
			} else {
				request["email"] = args[0]
			}
			if action == "get" {
				request["action"] = "get-profile"
			}
			if (action == "add" || action == "grant" || action == "get") && project != "" {
				request["projectId"] = project
			}
			if replace {
				request["replace"] = true
			}
			if action == "add" {
				request["name"] = display
			}
			if action == "add" || action == "reset" {
				password, err := readFeedbackPassword(cmd)
				if err != nil {
					return err
				}
				request["password"] = password
			}
			raw, err := feedback.Call(cmd.Context(), id, request)
			if err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), string(raw))
			}
			return err
		}}
		if action == "add" {
			command.Flags().StringVar(&display, "name", "", "Display name")
			_ = command.MarkFlagRequired("name")
		}
		if action == "get" {
			command.Short = "Read a reviewer profile by email"
		}
		if action == "grant" {
			command.Short = "Grant a reviewer access to a project"
			command.Flags().BoolVar(&replace, "replace", false, "Replace this reviewer's previous project access in the selected instance")
		}
		users.AddCommand(command)
	}
	users.AddCommand(newFeedbackUserUpdateCmd(&instance, &project))
	root.AddCommand(users)

	var agentInstance, agentProject string
	agents := &cobra.Command{Use: "agents", Short: "Manage grants used by older Feedback MCP clients", Hidden: true}
	agents.PersistentFlags().StringVar(&agentInstance, "instance", "", "Feedback instance")
	agents.PersistentFlags().StringVar(&agentProject, "project", "", "Project ID for an imported installation")
	for _, action := range []string{"add", "disable"} {
		agents.AddCommand(&cobra.Command{Use: action + " <agent-name>", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
			id, err := chooseFeedbackInstance(cmd, agentInstance)
			if err != nil {
				return err
			}
			request := map[string]any{"action": "agent-" + action, "agent": args[0]}
			if agentProject != "" && action == "add" {
				request["projectId"] = agentProject
			}
			raw, err := feedback.Call(cmd.Context(), id, request)
			if err == nil {
				fmt.Fprintln(cmd.OutOrStdout(), string(raw))
			}
			return err
		}})
	}
	root.AddCommand(agents)
	return root
}

func chooseFeedbackInstance(cmd *cobra.Command, id string) (string, error) {
	if id != "" {
		return id, nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("Specify --instance when running without an interactive terminal")
	}
	rows, err := feedback.List(cmd.Context())
	if err != nil {
		return "", err
	}
	ids := []string{}
	for _, row := range rows {
		if row.Running {
			ids = append(ids, row.ID)
			fmt.Fprintf(cmd.ErrOrStderr(), "%d. %s — %s\n", len(ids), row.ID, row.Target)
		}
	}
	if len(ids) == 0 {
		return "", fmt.Errorf("No feedback instances are running")
	}
	fmt.Fprint(cmd.ErrOrStderr(), "Select a website: ")
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil {
		return "", err
	}
	selection, err := strconv.Atoi(strings.TrimSpace(line))
	if err != nil || selection < 1 || selection > len(ids) {
		return "", fmt.Errorf("Invalid website selection")
	}
	return ids[selection-1], nil
}

func readFeedbackPassword(cmd *cobra.Command) (string, error) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", fmt.Errorf("Set passwords from an interactive terminal")
	}
	read := func(prompt string) (string, error) {
		fmt.Fprint(cmd.ErrOrStderr(), prompt)
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(cmd.ErrOrStderr())
		return string(value), err
	}
	password, err := read("New password: ")
	if err != nil {
		return "", err
	}
	again, err := read("Confirm password: ")
	if err != nil {
		return "", err
	}
	if password != again {
		return "", fmt.Errorf("The passwords do not match")
	}
	return password, nil
}
