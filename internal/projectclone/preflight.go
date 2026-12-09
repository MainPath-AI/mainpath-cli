package projectclone

import (
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

// Check proxy reachability before requesting Git credentials or changing the
// checkout. Any HTTP response proves the host was reachable, even if its root
// requires authentication. Never forward a repository credential to this probe.
func checkGitHosts(defaultHost string, repositories []apapi.ProjectCloneRepository) error {
	seen := make(map[string]bool)
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for _, repository := range repositories {
		if !repository.IsValid() {
			continue
		}
		origin := &url.URL{Scheme: "https", Host: defaultHost}
		if repository.CloneURL != "" {
			remote, err := url.Parse(repository.CloneURL)
			if err != nil {
				return fmt.Errorf("invalid Git address for %s", repository.Name)
			}
			if remote.Scheme != "https" && remote.Scheme != "http" {
				continue
			}
			origin.Scheme, origin.Host = remote.Scheme, remote.Host
		}
		if seen[origin.String()] {
			continue
		}
		seen[origin.String()] = true
		response, err := client.Head(origin.String())
		if err != nil {
			return fmt.Errorf("cannot reach Git host %s. In Claude Code cloud, allow this host in the environment network settings and retry setup: %w", origin.Host, err)
		}
		response.Body.Close()
	}
	return nil
}
