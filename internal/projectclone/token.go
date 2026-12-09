package projectclone

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/configdir"
)

const platformGitCredentialsFile = "workspace-git-credentials"

func PlatformGitCredentialsPath() (string, error) {
	root, err := configdir.Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, platformGitCredentialsFile), nil
}

func LoadLocalGitAccessToken(webOrigin string) (string, error) {
	host, err := GitlabHost(webOrigin)
	if err != nil {
		return "", err
	}
	return LoadLocalGitAccessTokenForHost(host)
}

func LoadLocalGitAccessTokenForHost(host string) (string, error) {
	host = strings.TrimSpace(host)
	if host == "" {
		return "", nil
	}
	path, err := PlatformGitCredentialsPath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}

	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		parsed, err := url.Parse(line)
		if err != nil {
			continue
		}
		if !strings.EqualFold(parsed.Host, host) {
			continue
		}
		userInfo := parsed.User
		if userInfo == nil {
			continue
		}
		password, ok := userInfo.Password()
		if !ok {
			continue
		}
		if decoded, err := url.QueryUnescape(password); err == nil && strings.TrimSpace(decoded) != "" {
			return strings.TrimSpace(decoded), nil
		}
		if strings.TrimSpace(password) != "" {
			return strings.TrimSpace(password), nil
		}
	}
	return "", nil
}

func ResolveGitAccessToken(client *apapi.Client, webOrigin, explicitToken string) (string, error) {
	if token := strings.TrimSpace(explicitToken); token != "" {
		return token, nil
	}
	if token := strings.TrimSpace(os.Getenv("AP_GIT_TOKEN")); token != "" {
		return token, nil
	}

	localToken, err := LoadLocalGitAccessToken(webOrigin)
	if err != nil {
		return "", err
	}
	hasLocalToken := localToken != ""
	if hasLocalToken {
		return localToken, nil
	}

	hostname, err := os.Hostname()
	if err != nil {
		return "", fmt.Errorf("resolve hostname: %w", err)
	}
	result, err := client.EnsureNativeAppGitToken(hostname, hasLocalToken)
	if err != nil {
		return "", err
	}
	if result.Token == nil || strings.TrimSpace(*result.Token) == "" {
		return "", fmt.Errorf("no git access token available; configure git credentials in the platform app or pass --git-token")
	}
	return strings.TrimSpace(*result.Token), nil
}

// SaveLocalGitAccessToken updates only this host in the established private store.
func SaveLocalGitAccessToken(base, token string) error {
	host, err := GitlabHost(base)
	if err != nil {
		return err
	}
	path, err := PlatformGitCredentialsPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		parsed, parseErr := url.Parse(strings.TrimSpace(line))
		if parseErr == nil && strings.EqualFold(parsed.Host, host) {
			continue
		}
		lines = append(lines, line)
	}
	parsed := &url.URL{Scheme: "https", Host: host, User: url.UserPassword("oauth2", token)}
	lines = append(lines, parsed.String())
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(path), ".workspace-git-credentials-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0o600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.WriteString(strings.Join(lines, "\n") + "\n"); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
