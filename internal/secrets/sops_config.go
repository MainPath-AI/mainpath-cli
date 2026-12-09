package secrets

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
)

var hcVaultTransitURIRe = regexp.MustCompile(`(?m)^(\s*hc_vault_transit_uri:\s*)(\S+)\s*$`)

func openbaoAddrForSops() (string, error) {
	if addr := strings.TrimSpace(os.Getenv("VAULT_ADDR")); addr != "" {
		return strings.TrimSuffix(addr, "/"), nil
	}
	creds, err := LoadCredentials()
	if err != nil {
		return "", err
	}
	if creds != nil && strings.TrimSpace(creds.OpenbaoAddr) != "" {
		return strings.TrimSuffix(strings.TrimSpace(creds.OpenbaoAddr), "/"), nil
	}
	return "", fmt.Errorf("OpenBao address not configured — run: %s", cmdname.Run("secrets login"))
}

func transitURINeedsPatch(uri string) bool {
	uri = strings.TrimSpace(uri)
	return uri == "" || strings.HasPrefix(uri, "/") || !strings.Contains(uri, "://")
}

func patchSopsConfigContent(content string, openbaoAddr string) (string, error) {
	if !hcVaultTransitURIRe.MatchString(content) {
		return "", fmt.Errorf(".sops.yaml has no hc_vault_transit_uri")
	}
	fullURI := openbaoAddr + "/v1/transit/keys/gitops-sops"
	return hcVaultTransitURIRe.ReplaceAllString(
		content,
		"${1}"+fullURI,
	), nil
}

// resolveSopsConfigPath returns a .sops.yaml path with a complete hc_vault_transit_uri.
// When the repo file only has a relative URI (IaC without openbao_addr), ap patches it
// using the OpenBao address from mp secrets login.
func resolveSopsConfigPath(gitopsRoot string) (string, error) {
	repoConfig := filepath.Join(gitopsRoot, ".sops.yaml")
	data, err := os.ReadFile(repoConfig)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", repoConfig, err)
	}
	content := string(data)

	match := hcVaultTransitURIRe.FindStringSubmatch(content)
	if match == nil {
		return "", fmt.Errorf(".sops.yaml has no hc_vault_transit_uri")
	}
	currentURI := match[2]
	if !transitURINeedsPatch(currentURI) {
		return repoConfig, nil
	}

	openbaoAddr, err := openbaoAddrForSops()
	if err != nil {
		return "", err
	}

	patched, err := patchSopsConfigContent(content, openbaoAddr)
	if err != nil {
		return "", err
	}

	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cacheDir, "ap", "sops-config")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}

	cached := filepath.Join(dir, strings.ReplaceAll(filepath.Base(gitopsRoot), " ", "_")+".sops.yaml")
	if err := os.WriteFile(cached, []byte(patched), 0o600); err != nil {
		return "", err
	}
	return cached, nil
}
