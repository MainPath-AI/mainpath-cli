package remotedev

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/url"
	"os/exec"
	"strings"
)

// GitCredential writes Git's credential-helper protocol to its private pipe.
// It never supplies a MainPath credential to an external or mismatched host.
func GitCredential(ctx context.Context, operation string, input io.Reader, output io.Writer, req BootstrapRequest) error {
	if operation != "get" {
		return nil
	}
	fields := map[string]string{}
	scanner := bufio.NewScanner(io.LimitReader(input, 64<<10))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			break
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			fields[parts[0]] = parts[1]
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	target := fields["protocol"] + "://" + fields["host"]
	if !trustedGitHost(target, req.GitlabBaseURL) {
		return nil
	}
	header, err := fetchAgentGitAuthorization(ctx, req)
	if err != nil {
		return err
	}
	token := strings.TrimPrefix(header, "Authorization: Bearer ")
	if token == "" || token == header || strings.ContainsAny(token, "\r\n") {
		return nil
	}
	_, err = fmt.Fprintf(output, "username=oauth2\npassword=%s\n\n", token)
	return err
}
func configureAgentGitHelper(ctx context.Context, dest string, req BootstrapRequest) error {
	if !trustedGitHost(req.CloneURL, req.GitlabBaseURL) {
		return nil
	}
	parsed, err := url.Parse(req.CloneURL)
	if err != nil {
		return err
	}
	// The shared checkout works both on the host and in Docker; mp is installed
	// in each environment. No identity or token is persisted in this command.
	helper := "!mp remote-dev git-credential"
	key := "credential." + parsed.Scheme + "://" + parsed.Host + ".helper"
	existing, err := exec.CommandContext(ctx, "git", "-C", dest, "config", "--local", "--get-all", key).Output()
	if err == nil && strings.TrimSpace(string(existing)) != "" && strings.TrimSpace(string(existing)) != helper {
		return nil
	}
	// Clear inherited stores for this host so an expired cached password cannot
	// bypass the validating CLI helper. Existing explicit custom helpers remain.
	if _, err := exec.CommandContext(ctx, "git", "-C", dest, "config", "--local", "--replace-all", key, "").CombinedOutput(); err != nil {
		return fmt.Errorf("configure workspace Git helper: %w", err)
	}
	if _, err := exec.CommandContext(ctx, "git", "-C", dest, "config", "--local", "--add", key, helper).CombinedOutput(); err != nil {
		return fmt.Errorf("configure workspace Git helper: %w", err)
	}

	return nil
}
