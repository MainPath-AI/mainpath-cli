package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/remotedev"
	"github.com/MainPath-AI/mainpath-cli/internal/trytunnel"
)

func newTryCmd() *cobra.Command {
	var rawURL, backendURL, rawName string
	var newAddress, revoke bool
	cmd := &cobra.Command{
		Use:   "try [port]",
		Short: "Publish a local HTTP port on a reusable trymainpath.com address",
		Long: `Opens a public HTTPS address for a local server without a MainPath login.
The address has no automatic time limit after the first connection and is
saved privately for this backend and local origin. Run the command again to
reuse it. Keep the local server and this command running to serve requests.
Anyone with the link can open the local server. Use --new to rotate the address
or --revoke to release the saved registration. --name is optional and requests
one hostname, for example example-workspace.trymainpath.com, when that name is free.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if newAddress && revoke {
				return fmt.Errorf("use either --new or --revoke")
			}
			name, err := trytunnel.NormalizeName(rawName)
			if err != nil {
				return err
			}
			if newAddress && name != "" {
				return fmt.Errorf("use either --new or --name")
			}
			upstream, err := trytunnel.Upstream(rawURL, args)
			if err != nil {
				return err
			}
			backend := firstNonEmpty(backendURL, os.Getenv("MP_BACKEND_URL"), "https://api.mainpath.ai")
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if revoke {
				if err := trytunnel.RevokeSaved(ctx, backend, upstream); err != nil {
					return err
				}
				fmt.Fprintln(os.Stderr, "Saved preview address revoked.")
				return nil
			}
			session, err := trytunnel.Saved(ctx, backend, upstream, newAddress, name)
			if err != nil {
				return err
			}
			fmt.Fprintln(os.Stderr, "Connecting the saved preview address...")
			return remotedev.RunPublicReady(ctx, backend, session.Token, upstream, func() {
				fmt.Fprintln(os.Stdout, session.URL)
				fmt.Fprintf(os.Stderr, "Forwarding %s. Stop with Ctrl+C; run again to reuse this address.\n", upstream)
			})
		},
	}
	cmd.Flags().StringVar(&rawURL, "url", "", "Local origin, for example http://127.0.0.1:4321")
	cmd.Flags().StringVar(&backendURL, "backend-url", "", "MainPath API URL (or MP_BACKEND_URL)")
	cmd.Flags().BoolVar(&newAddress, "new", false, "Create a new address and revoke the previously saved registration")
	cmd.Flags().BoolVar(&revoke, "revoke", false, "Revoke the saved address for this backend and local origin")
	cmd.Flags().StringVar(&rawName, "name", "", "Optional public name, for example opencode")
	return cmd
}
