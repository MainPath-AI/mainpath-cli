package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/remotedev"
)

func newRemoteDevCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remote-dev",
		Short: "Headless remote development for a workspace without the Toolbox",
	}
	cmd.AddCommand(newRemoteDevUpCmd())
	cmd.AddCommand(newRemoteDevBootstrapCmd())
	cmd.AddCommand(newRemoteDevToolsCmd())
	cmd.AddCommand(&cobra.Command{Use: "git-credential <operation>", Short: "Git credential helper for the configured MainPath Git host", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		return remotedev.GitCredential(cmd.Context(), args[0], cmd.InOrStdin(), cmd.OutOrStdout(), bootstrapRequestFromEnv())
	}})
	return cmd
}

func newRemoteDevUpCmd() *cobra.Command {
	var workspaceID, computerID, agentToken, backendURL, upstream, listen, projectsFile, workspaceRoot, nativeSidecar string
	var codeServer, manage, localOnly, stdioLifetime bool
	cmd := &cobra.Command{
		Use:   "up",
		Short: "Connect this machine as the workspace agent and serve code-server",
		Long: `Runs the shared remote-development engine. --manage serves the project
overview and starts selected projects in browser VS Code. --code-server also
starts the workspace primary project. The Toolbox invokes this same engine.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg := remotedev.Config{
				BackendURL:  firstNonEmpty(backendURL, os.Getenv("MP_BACKEND_URL"), "https://api.mainpath.ai"),
				WorkspaceID: firstNonEmpty(workspaceID, os.Getenv("MP_WORKSPACE_ID")),
				ComputerID:  firstNonEmpty(computerID, os.Getenv("MP_COMPUTER_ID")),
				AgentToken:  firstNonEmpty(agentToken, os.Getenv("MP_WORKSPACE_AGENT_TOKEN"), os.Getenv("MP_COMPUTER_AGENT_TOKEN")),
				Upstream:    firstNonEmpty(upstream, os.Getenv("MP_REMOTE_DEV_UPSTREAM"), "http://127.0.0.1:8080"),
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if stdioLifetime {
				go func() { _, _ = io.Copy(io.Discard, os.Stdin); stop() }()
			}
			if manage || codeServer {
				manager := remotedev.NewManager(remotedev.ManagerOptions{Config: cfg, Listen: listen, ProjectsFile: projectsFile, WorkspaceRoot: workspaceRoot, ExtensionVSIX: os.Getenv("MP_VSCODE_EXTENSION"), AutoStart: codeServer, NativeSidecar: nativeSidecar})
				defer func() {
					cleanup, cancel := context.WithTimeout(context.Background(), 15*time.Second)
					defer cancel()
					_ = manager.Close(cleanup)
				}()
				address, err := manager.Start(ctx)
				if err != nil {
					return err
				}
				cfg.Upstream = address
				cfg.ConnectionChanged = manager.SetTunnelConnected
				fmt.Fprintf(os.Stderr, "remote-dev overview: %s\n", address)
				if localOnly {
					<-ctx.Done()
					return nil
				}
			}

			for {
				err := remotedev.Run(ctx, cfg)
				if ctx.Err() != nil {
					return nil
				}
				fmt.Fprintf(os.Stderr, "remote-dev: %v\n", err)
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(3 * time.Second):
				}
			}
		},
	}
	cmd.Flags().StringVar(&workspaceID, "workspace-id", "", "Workspace id (or MP_WORKSPACE_ID)")
	cmd.Flags().StringVar(&computerID, "computer-id", "", "Developer computer id (or MP_COMPUTER_ID)")
	cmd.Flags().StringVar(&agentToken, "agent-token", "", "Workspace agent token (or MP_WORKSPACE_AGENT_TOKEN)")
	cmd.Flags().StringVar(&backendURL, "backend-url", "", "MainPath API URL (or MP_BACKEND_URL)")
	cmd.Flags().StringVar(&upstream, "upstream", "", "Local code-server URL (default http://127.0.0.1:8080)")
	cmd.Flags().BoolVar(&codeServer, "code-server", false, "Serve the workspace overview and start its primary project")
	cmd.Flags().BoolVar(&manage, "manage", false, "Serve the shared project overview and code-server manager")
	cmd.Flags().BoolVar(&localOnly, "local-only", false, "Serve local or LAN remote development without a public tunnel")
	cmd.Flags().StringVar(&listen, "listen", "127.0.0.1:9400", "Overview listen address")
	cmd.Flags().StringVar(&projectsFile, "projects-file", "", "Toolbox project manifest JSON")
	cmd.Flags().BoolVar(&stdioLifetime, "stdio-lifetime", false, "Stop when the Toolbox stdin pipe closes")
	cmd.Flags().StringVar(&nativeSidecar, "native-sidecar", "", "Loopback native desktop/RDP bridge URL")
	cmd.Flags().StringVar(&workspaceRoot, "workspace-root", "/workspace", "Cloud project checkout root")
	return cmd
}

// retryUntilSuccess keeps trying fn until it returns nil or ctx is cancelled.
// A single docker run is not enough: dockerd inside the workspace can still
// be starting, and a failed pull must not leave code-server down forever.
func retryUntilSuccess(ctx context.Context, interval time.Duration, fn func(context.Context) error) error {
	var last error
	for {
		if err := ctx.Err(); err != nil {
			if last != nil {
				return last
			}
			return err
		}
		last = fn(ctx)
		if last == nil {
			return nil
		}
		timer := time.NewTimer(interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			if last != nil {
				return last
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func newRemoteDevBootstrapCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "bootstrap",
		Short: "Clone the project into the workspace and install the VS Code extension",
		Long: `Used by Docker workspaces and by the Toolbox. Clones MP_GIT_CLONE_URL into
MP_PROJECT_DIR when that directory is empty, then installs MP_VSCODE_EXTENSION
into the mp-code-server container.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return remotedev.RunBootstrap(cmd.Context(), bootstrapRequestFromEnv())
		},
	}
}

func bootstrapRequestFromEnv() remotedev.BootstrapRequest {
	request := remotedev.BootstrapRequest{
		CloneURL:      os.Getenv("MP_GIT_CLONE_URL"),
		Destination:   firstNonEmpty(os.Getenv("MP_PROJECT_DIR"), "/workspace/project"),
		ExtensionVSIX: os.Getenv("MP_VSCODE_EXTENSION"),
		BackendURL:    firstNonEmpty(os.Getenv("MP_BACKEND_URL"), "https://api.mainpath.ai"),
		WorkspaceID:   os.Getenv("MP_WORKSPACE_ID"),
		ComputerID:    os.Getenv("MP_COMPUTER_ID"),
		AgentToken:    firstNonEmpty(os.Getenv("MP_WORKSPACE_AGENT_TOKEN"), os.Getenv("MP_COMPUTER_AGENT_TOKEN")),
		GitlabBaseURL: os.Getenv("MP_GITLAB_URL"),
	}
	if path := os.Getenv("MP_AGENT_CONTEXT_FILE"); path != "" {
		if data, err := os.ReadFile(path); err == nil {
			var stored remotedev.BootstrapRequest
			if json.Unmarshal(data, &stored) == nil {
				request.BackendURL = stored.BackendURL
				request.WorkspaceID = stored.WorkspaceID
				request.ComputerID = stored.ComputerID
				request.AgentToken = stored.AgentToken
				request.GitlabBaseURL = stored.GitlabBaseURL
			}
		}
	}
	return request
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			return trimmed
		}
	}
	return ""
}

func newRemoteDevToolsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "tools", Short: "Check runtime tools used by remote development", RunE: func(cmd *cobra.Command, _ []string) error { return printJSON(remotedev.CheckTools(cmd.Context())) }}
	cmd.Flags().Bool("json", false, "Print JSON")
	return cmd
}
