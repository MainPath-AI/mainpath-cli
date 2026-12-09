package precommit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/secrets"
)

var errSopsRepairNotLoggedIn = errors.New("not logged in for sops repair")

func gitopsSecretsYAMLGlobs() []string {
	return []string{
		"configurations/*/custom.yaml",
		"configurations/*/generated.yaml",
		"gitops-configuration/configurations/*/custom.yaml",
		"gitops-configuration/configurations/*/generated.yaml",
	}
}

func isGitopsSecretsYAML(path string) bool {
	for _, glob := range gitopsSecretsYAMLGlobs() {
		if matched, _ := doublestar.Match(glob, path); matched {
			return true
		}
	}
	return false
}

func isGitopsGeneratedYAML(path string) bool {
	globs := []string{
		"configurations/*/generated.yaml",
		"gitops-configuration/configurations/*/generated.yaml",
	}
	for _, glob := range globs {
		if matched, _ := doublestar.Match(glob, path); matched {
			return true
		}
	}
	return false
}

// prepareStagedGitopsSecretsYAML repairs MACs and encrypts plaintext secret fields in
// staged custom.yaml and generated.yaml before commit.
func prepareStagedGitopsSecretsYAML(repoRoot string, staged []string) error {
	var targets []string
	for _, relPath := range staged {
		if !isGitopsSecretsYAML(relPath) {
			continue
		}
		absPath := filepath.Join(repoRoot, filepath.FromSlash(relPath))
		needs, err := needsSopsPreparation(absPath)
		if err != nil {
			return fmt.Errorf("%s: %w", relPath, err)
		}
		if needs {
			targets = append(targets, relPath)
		}
	}
	if len(targets) == 0 {
		return nil
	}

	creds, err := secrets.RequireCredentials()
	if err != nil {
		output.Error("Staged GitOps secrets YAML requires OpenBao access.")
		fmt.Fprintln(os.Stderr, "Run: mp secrets login")
		for _, relPath := range targets {
			fmt.Fprintf(os.Stderr, "  - %s\n", relPath)
		}
		return errSopsRepairNotLoggedIn
	}
	if err := secrets.RefreshOpenbaoSession(creds); err != nil {
		return err
	}
	secrets.ApplyOpenbaoEnv(creds)

	for _, relPath := range targets {
		absPath := filepath.Join(repoRoot, filepath.FromSlash(relPath))
		action, err := ensureSopsFileReady(absPath)
		if err != nil {
			return fmt.Errorf("%s: %w", relPath, err)
		}
		if action == "" {
			continue
		}
		if _, err := executil.RunCapture(repoRoot, "git", "add", relPath); err != nil {
			return fmt.Errorf("git add %s: %w", relPath, err)
		}
		output.Warn("%s: %s — re-staged.", relPath, action)
	}
	return nil
}

func needsSopsPreparation(absPath string) (bool, error) {
	encrypted, err := secrets.IsSopsEncrypted(absPath)
	if err != nil {
		return false, err
	}
	if !encrypted {
		return true, nil
	}
	if err := secrets.ValidateSopsDecrypt(absPath); err != nil {
		return true, nil
	}
	return false, nil
}

func ensureSopsFileReady(absPath string) (string, error) {
	encrypted, err := secrets.IsSopsEncrypted(absPath)
	if err != nil {
		return "", err
	}
	if !encrypted {
		if err := secrets.EncryptInPlace(absPath); err != nil {
			return "", err
		}
		return "encrypted secret fields", nil
	}
	validationError := secrets.ValidateSopsDecrypt(absPath)
	if validationError == nil {
		return "", nil
	}
	if secrets.IsMacMismatchError(validationError) {
		if err := secrets.RepairSopsFile(absPath); err != nil {
			return "", err
		}
		return "SOPS encryption — repaired", nil
	}
	if err := secrets.FixPlaintextSecretsFile(absPath); err == nil {
		if err := secrets.ValidateSopsDecrypt(absPath); err == nil {
			return "plaintext secret fields — encrypted", nil
		}
	}
	if err := secrets.RepairSopsFile(absPath); err != nil {
		return "", err
	}
	return "SOPS encryption — repaired", nil
}

// excludeDecryptableGeneratedYAML allows committing generated.yaml after SOPS preparation
// succeeded, while still blocking edits that remain invalid or non-decryptable.
func excludeDecryptableGeneratedYAML(repoRoot string, blocked []string) []string {
	if len(blocked) == 0 {
		return blocked
	}
	var kept []string
	for _, relPath := range blocked {
		if !isGitopsGeneratedYAML(relPath) {
			kept = append(kept, relPath)
			continue
		}
		absPath := filepath.Join(repoRoot, filepath.FromSlash(relPath))
		if err := secrets.ValidateSopsDecrypt(absPath); err != nil {
			kept = append(kept, relPath)
		}
	}
	return kept
}

// Backwards-compatible alias for tests.
func isGitopsCustomYAML(path string) bool {
	globs := []string{
		"configurations/*/custom.yaml",
		"gitops-configuration/configurations/*/custom.yaml",
	}
	for _, glob := range globs {
		if matched, _ := doublestar.Match(glob, path); matched {
			return true
		}
	}
	return false
}
