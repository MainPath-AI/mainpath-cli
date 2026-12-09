package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
	"github.com/MainPath-AI/mainpath-cli/internal/secrets"
)

func newSecretsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "secrets",
		Short: "GitOps SOPS secrets (OpenBao Transit)",
	}
	cmd.AddCommand(newSecretsLoginCmd())
	cmd.AddCommand(newSecretsStatusCmd())
	cmd.AddCommand(newSecretsEditCmd())
	cmd.AddCommand(newSecretsViewCmd())
	cmd.AddCommand(newSecretsRepairCmd())
	cmd.AddCommand(newSecretsEncryptCmd())
	cmd.AddCommand(newSecretsLogoutCmd())
	return cmd
}

func newSecretsLoginCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "login",
		Short: "Sign in via Authentik and fetch an OpenBao editor token",
		RunE: func(_ *cobra.Command, _ []string) error {
			ws, err := secrets.ResolveWorkspaceContext(mustCWD())
			if err != nil {
				output.Die(1, "%v", err)
			}
			creds, err := secrets.LoginInteractive(ws)
			if err != nil {
				output.Die(1, "%v", err)
			}
			orgLabel := creds.OrganizationSlug
			if orgLabel == "" {
				orgLabel = creds.OrganizationID
			}
			output.OK("Logged in as org %s (OpenBao namespace %s).", orgLabel, creds.OpenbaoNamespace)
			return nil
		},
	}
}

func newSecretsLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Clear stored GitOps SOPS credentials",
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := secrets.ClearCredentials(); err != nil {
				output.Die(1, "%v", err)
			}
			output.OK("GitOps SOPS credentials cleared.")
			return nil
		},
	}
}

func newSecretsStatusCmd() *cobra.Command {
	var requireLogin bool
	cmd := &cobra.Command{
		Use:   "status",
		Short: "Show GitOps SOPS login status",
		RunE: func(_ *cobra.Command, _ []string) error {
			creds, err := secrets.LoadCredentials()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if creds == nil || creds.OpenbaoToken == "" {
				if requireLogin {
					output.Die(1, "not logged in — run: %s", cmdname.Run("secrets login"))
				}
				output.Warn("Not logged in.")
				return nil
			}
			fmt.Printf("Organization: %s (%s)\n", creds.OrganizationSlug, creds.OrganizationID)
			fmt.Printf("Backend: %s\n", creds.BackendURL)
			fmt.Printf("OpenBao: %s (namespace %s)\n", creds.OpenbaoAddr, creds.OpenbaoNamespace)
			if creds.TokenExpiresAt != "" {
				fmt.Printf("Access token expires: %s\n", creds.TokenExpiresAt)
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&requireLogin, "check", false, "Exit with code 1 when not logged in (for IDE integrations)")
	return cmd
}

func newSecretsEditCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "edit [file]",
		Short: "Decrypt, edit in $EDITOR, and re-encrypt GitOps secret fields (custom.yaml only)",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			path, err := resolveSecretsFile(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			if isTerraformManagedGitopsFile(path) {
				output.Die(1, "%s is managed by MainPath — use custom.yaml for manual secret overrides", path)
			}
			creds, err := secrets.RequireCredentials()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if err := secrets.RefreshOpenbaoSession(creds); err != nil {
				output.Die(1, "%v", err)
			}
			secrets.ApplyOpenbaoEnv(creds)
			repaired, err := secrets.EditWithEditor(path)
			if err != nil {
				output.Die(1, "%v", err)
			}
			if repaired {
				output.Warn("Invalid SOPS MAC — %s was repaired before editing.", filepath.Base(path))
			}
			output.OK("Updated and re-encrypted %s", path)
			return nil
		},
	}
}

func newSecretsViewCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "view [file]",
		Short: "Print decrypted YAML to stdout",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			path, err := resolveSecretsFile(args[0])
			if err != nil {
				output.Die(1, "%v", err)
			}
			creds, err := secrets.RequireCredentials()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if err := secrets.RefreshOpenbaoSession(creds); err != nil {
				output.Die(1, "%v", err)
			}
			secrets.ApplyOpenbaoEnv(creds)
			if err := secrets.ViewDecrypted(path); err != nil {
				output.Die(1, "%v", err)
			}
			return nil
		},
	}
}

func newSecretsRepairCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "repair [file...]",
		Short: "Fix SOPS issues in GitOps YAML (MAC repair or encrypt plaintext secrets)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			creds, err := secrets.RequireCredentials()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if err := secrets.RefreshOpenbaoSession(creds); err != nil {
				output.Die(1, "%v", err)
			}
			secrets.ApplyOpenbaoEnv(creds)
			for _, arg := range args {
				path, err := resolveSecretsFile(arg)
				if err != nil {
					output.Die(1, "%v", err)
				}
				if err := repairSecretsFile(path); err != nil {
					output.Die(1, "%v", err)
				}
			}
			return nil
		},
	}
}

func newSecretsEncryptCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "encrypt [file...]",
		Short: "Encrypt secret fields in GitOps YAML (SOPS + OpenBao Transit)",
		Args:  cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			creds, err := secrets.RequireCredentials()
			if err != nil {
				output.Die(1, "%v", err)
			}
			if err := secrets.RefreshOpenbaoSession(creds); err != nil {
				output.Die(1, "%v", err)
			}
			secrets.ApplyOpenbaoEnv(creds)
			for _, arg := range args {
				path, err := resolveSecretsFile(arg)
				if err != nil {
					output.Die(1, "%v", err)
				}
				if err := secrets.EncryptInPlace(path); err != nil {
					output.Die(1, "%v", err)
				}
				output.OK("Encrypted %s", path)
			}
			return nil
		},
	}
}

func resolveSecretsFile(arg string) (string, error) {
	if filepath.IsAbs(arg) {
		return arg, nil
	}
	cwd := mustCWD()
	if groupRoot, err := secrets.ResolveGroupRoot(cwd); err == nil {
		candidate := filepath.Join(groupRoot, filepath.FromSlash(arg))
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	if gitRoot, err := repo.GitRoot(cwd); err == nil {
		candidate := filepath.Join(gitRoot, filepath.FromSlash(arg))
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
		candidate = filepath.Join(gitRoot, arg)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("file not found: %s", arg)
}

func mustCWD() string {
	cwd, err := os.Getwd()
	if err != nil {
		output.Die(2, "%v", err)
	}
	return cwd
}

func isTerraformManagedGitopsFile(path string) bool {
	base := filepath.Base(path)
	switch base {
	case "generated.yaml":
		return true
	default:
		return false
	}
}

func repairSecretsFile(path string) error {
	encrypted, err := secrets.IsSopsEncrypted(path)
	if err != nil {
		return err
	}
	if !encrypted {
		if err := secrets.EncryptInPlace(path); err != nil {
			return err
		}
		output.OK("Encrypted secret fields in %s", path)
		return nil
	}
	validationError := secrets.ValidateSopsDecrypt(path)
	if validationError == nil {
		output.OK("%s — SOPS file is valid.", filepath.Base(path))
		return nil
	}
	if secrets.IsMacMismatchError(validationError) {
		if err := secrets.RepairSopsFile(path); err != nil {
			return err
		}
		output.OK("Repaired SOPS encryption in %s", path)
		return nil
	}
	if err := secrets.FixPlaintextSecretsFile(path); err == nil {
		if err := secrets.ValidateSopsDecrypt(path); err == nil {
			output.OK("Encrypted plaintext secret fields in %s", path)
			return nil
		}
	}
	if err := secrets.RepairSopsFile(path); err != nil {
		return err
	}
	output.OK("Repaired SOPS encryption in %s", path)
	return nil
}
