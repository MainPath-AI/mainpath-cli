package secrets

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/MainPath-AI/mainpath-cli/internal/tools"
)

func ApplyOpenbaoEnv(creds *StoredCredentials) {
	_ = os.Setenv("VAULT_ADDR", creds.OpenbaoAddr)
	_ = os.Setenv("VAULT_TOKEN", creds.OpenbaoToken)
	_ = os.Setenv("VAULT_NAMESPACE", creds.OpenbaoNamespace)
}

func IsSopsEncrypted(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	content := string(data)
	return strings.Contains(content, "ENC[") ||
		strings.Contains(content, "\nsops:") ||
		strings.HasPrefix(strings.TrimSpace(content), "sops:"), nil
}

// FindGitopsSopsRoot returns the directory containing .sops.yaml for a GitOps secrets file.
func FindGitopsSopsRoot(filePath string) (string, error) {
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return "", err
	}
	dir := filepath.Dir(abs)
	for {
		configPath := filepath.Join(dir, ".sops.yaml")
		if st, statErr := os.Stat(configPath); statErr == nil && !st.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf(
				"no .sops.yaml found for %s — sync gitops-configuration from MainPath",
				filepath.Base(filePath),
			)
		}
		dir = parent
	}
}

func sopsExecutable() (string, error) {
	if err := tools.EnsureSops(true); err != nil {
		return "", err
	}
	return tools.ResolveSopsPath()
}

func prepareSopsInvocation(filePath string, args ...string) (bin string, gitopsRoot string, sopsArgs []string, err error) {
	bin, err = sopsExecutable()
	if err != nil {
		return "", "", nil, err
	}
	gitopsRoot, err = FindGitopsSopsRoot(filePath)
	if err != nil {
		return "", "", nil, err
	}
	abs, err := filepath.Abs(filePath)
	if err != nil {
		return "", "", nil, err
	}
	rel, err := filepath.Rel(gitopsRoot, abs)
	if err != nil {
		return "", "", nil, err
	}
	configPath, err := resolveSopsConfigPath(gitopsRoot)
	if err != nil {
		return "", "", nil, err
	}
	sopsArgs = append([]string{"--config", configPath}, args...)
	sopsArgs = append(sopsArgs, filepath.ToSlash(rel))
	return bin, gitopsRoot, sopsArgs, nil
}

func runSopsOnFile(filePath string, args ...string) error {
	bin, gitopsRoot, sopsArgs, err := prepareSopsInvocation(filePath, args...)
	if err != nil {
		return err
	}
	cmd := exec.Command(bin, sopsArgs...)
	cmd.Dir = gitopsRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Env = os.Environ()
	return cmd.Run()
}

func runSopsOutput(filePath string, args ...string) ([]byte, error) {
	bin, gitopsRoot, sopsArgs, err := prepareSopsInvocation(filePath, args...)
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(bin, sopsArgs...)
	cmd.Dir = gitopsRoot
	cmd.Env = os.Environ()
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%s", strings.TrimSpace(collectSopsStderr(err)))
	}
	return out, nil
}

func collectSopsStderr(err error) string {
	if err == nil {
		return ""
	}
	if exitErr, ok := err.(*exec.ExitError); ok && len(exitErr.Stderr) > 0 {
		return string(exitErr.Stderr)
	}
	return err.Error()
}

// IsMacMismatchError reports whether sops failed due to an invalid integrity MAC.
func IsMacMismatchError(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToLower(err.Error()), "mac mismatch")
}

// IsPlaintextSecretsError reports whether sops found plaintext where encrypted values are required.
func IsPlaintextSecretsError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "does not match sops' data format") ||
		strings.Contains(msg, "does not match sops data format")
}

// ValidateSopsDecrypt checks that an encrypted file can be decrypted without repair.
func ValidateSopsDecrypt(path string) error {
	encrypted, err := IsSopsEncrypted(path)
	if err != nil {
		return err
	}
	if !encrypted {
		return nil
	}
	_, err = runSopsOutput(path, "--decrypt")
	return err
}

// RepairSopsFile decrypts with --ignore-mac and re-encrypts to rebuild a valid MAC.
func RepairSopsFile(path string) error {
	encrypted, err := IsSopsEncrypted(path)
	if err != nil {
		return err
	}
	if !encrypted {
		return nil
	}
	plain, err := runSopsOutput(path, "--decrypt", "--ignore-mac")
	if err != nil {
		return fmt.Errorf("repair decrypt %s: %w", filepath.Base(path), err)
	}
	if err := encryptSopsReplacement(path, plain); err != nil {
		return fmt.Errorf("repair re-encrypt %s: %w", filepath.Base(path), err)
	}
	return nil
}

// encryptSopsReplacement never overwrites the source with plaintext. It stages
// private temporary files, keeps the original filename for creation-rule matching,
// validates the new MAC and only then replaces the encrypted source atomically.
func encryptSopsReplacement(path string, plain []byte) error {
	var document yaml.Node
	if err := yaml.Unmarshal(plain, &document); err != nil {
		return err
	}
	var ciphertextLeft func(*yaml.Node) bool
	ciphertextLeft = func(node *yaml.Node) bool {
		if node.Kind == yaml.ScalarNode && strings.HasPrefix(node.Value, "ENC[") {
			return true
		}
		for _, child := range node.Content {
			if ciphertextLeft(child) {
				return true
			}
		}
		return false
	}
	if ciphertextLeft(&document) {
		return fmt.Errorf("decryption left encrypted values; refusing to encrypt ciphertext again")
	}
	root, err := FindGitopsSopsRoot(path)
	if err != nil {
		return err
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	relative, err := filepath.Rel(root, absolute)
	if err != nil {
		return err
	}
	directory, err := os.MkdirTemp(filepath.Dir(absolute), ".ap-sops-repair-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(directory)
	staged := filepath.Join(directory, "plain.yaml")
	if err := os.WriteFile(staged, plain, 0o600); err != nil {
		return err
	}
	encrypted, err := runSopsOutput(staged, "--encrypt", "--filename-override", filepath.ToSlash(relative))
	if err != nil {
		return err
	}
	if err := os.WriteFile(staged, encrypted, 0o600); err != nil {
		return err
	}
	if err := ValidateSopsDecrypt(staged); err != nil {
		return fmt.Errorf("validate repaired SOPS encryption: %w", err)
	}
	return os.Rename(staged, absolute)
}

func DecryptContent(path string) ([]byte, error) {
	encrypted, err := IsSopsEncrypted(path)
	if err != nil {
		return nil, err
	}
	if !encrypted {
		return os.ReadFile(path)
	}
	return runSopsOutput(path, "--decrypt")
}

func DecryptToTemp(path string) (string, error) {
	out, err := DecryptContent(path)
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp("", "ap-sops-decrypt-*.yaml")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(out); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return "", err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return "", err
	}
	return tmpPath, nil
}

func EncryptInPlace(path string) error {
	if err := runSopsOnFile(path, "--encrypt", "--in-place"); err != nil {
		return fmt.Errorf("encrypt %s: %w", filepath.Base(path), err)
	}
	return nil
}

func ViewDecrypted(path string) error {
	out, err := DecryptContent(path)
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(out)
	return err
}

func EditWithEditor(path string) (repaired bool, err error) {
	if err := tools.EnsureSops(true); err != nil {
		return false, err
	}
	encrypted, err := IsSopsEncrypted(path)
	if err != nil {
		return false, err
	}

	workPath := path
	var tempPath string
	if encrypted {
		tempPath, err = DecryptToTemp(path)
		if err != nil && IsMacMismatchError(err) {
			if err := RepairSopsFile(path); err != nil {
				return false, err
			}
			repaired = true
			tempPath, err = DecryptToTemp(path)
		}
		if err != nil {
			return repaired, err
		}
		defer os.Remove(tempPath)
		workPath = tempPath
	}

	editor := os.Getenv("EDITOR")
	if editor == "" {
		editor = os.Getenv("VISUAL")
	}
	if editor == "" {
		if _, err := exec.LookPath("nano"); err == nil {
			editor = "nano"
		} else {
			editor = "vi"
		}
	}

	parts := strings.Fields(editor)
	cmd := exec.Command(parts[0], append(parts[1:], workPath)...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return repaired, err
	}

	if encrypted {
		plain, err := os.ReadFile(workPath)
		if err != nil {
			return repaired, err
		}
		if err := os.WriteFile(path, plain, 0o600); err != nil {
			return repaired, err
		}
	}
	if err := EncryptInPlace(path); err != nil {
		return repaired, fmt.Errorf("re-encrypt %s: %w", filepath.Base(path), err)
	}
	return repaired, nil
}
