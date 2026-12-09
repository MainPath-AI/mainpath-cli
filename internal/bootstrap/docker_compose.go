package bootstrap

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/tools"
)

var dockerPortConflictRe = regexp.MustCompile(`Bind for .+:(\d+) failed: port is already allocated`)

func parseDockerPortConflict(msg string) (int, bool) {
	m := dockerPortConflictRe.FindStringSubmatch(msg)
	if len(m) < 2 {
		return 0, false
	}
	port, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, false
	}
	return port, true
}

func containersUsingPort(port int) ([]string, error) {
	out, err := executil.RunCapture("", "docker", "ps", "--filter", fmt.Sprintf("publish=%d", port), "--format", "{{.Names}}")
	if err != nil {
		return nil, err
	}
	names := splitLines(out)
	if len(names) > 0 {
		return names, nil
	}
	return containersUsingPortFromPS(port)
}

func containersUsingPortFromPS(port int) ([]string, error) {
	out, err := executil.RunCapture("", "docker", "ps", "--format", "{{.Names}}\t{{.Ports}}")
	if err != nil {
		return nil, err
	}
	portMarker := fmt.Sprintf(":%d", port)
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) != 2 || !strings.Contains(parts[1], portMarker) {
			continue
		}
		names = append(names, parts[0])
	}
	return names, nil
}

func splitLines(out string) []string {
	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

func runDockerComposeUp(repoRoot string) (string, error) {
	var stderrBuf bytes.Buffer
	cmd := exec.Command("docker", "compose", "up", "-d", "--wait")
	cmd.Dir = repoRoot
	cmd.Stdout = os.Stdout
	cmd.Stderr = io.MultiWriter(os.Stderr, &stderrBuf)
	err := cmd.Run()
	return stderrBuf.String(), err
}

func removeDockerContainers(names []string) error {
	for _, name := range names {
		output.Info("Removing container %s...", name)
		if _, err := executil.RunCapture("", "docker", "rm", "-f", name); err != nil {
			return fmt.Errorf("remove container %s: %w", name, err)
		}
	}
	return nil
}

const dockerHubMirror = "mirror.gcr.io"

// hubMirrorRef maps a Docker Hub image to Google's public pull-through mirror.
// Images that already name another registry stay untouched.
func hubMirrorRef(image string) (string, bool) {
	ref := strings.TrimSpace(image)
	if ref == "" {
		return "", false
	}
	name, tag, digest := splitImageTag(ref)
	registry, path, ok := splitImageRegistry(name)
	if !ok {
		return "", false
	}
	switch registry {
	case "", "docker.io", "index.docker.io", "registry-1.docker.io":
	default:
		return "", false
	}
	if !strings.Contains(path, "/") {
		path = "library/" + path
	}
	mirror := dockerHubMirror + "/" + path
	if digest != "" {
		return mirror + "@" + digest, true
	}
	if tag != "" {
		return mirror + ":" + tag, true
	}
	return mirror, true
}

func splitImageRegistry(name string) (registry, path string, ok bool) {
	first, rest, hasSlash := strings.Cut(name, "/")
	if isImageRegistry(first) {
		if !hasSlash || rest == "" {
			return "", "", false
		}
		return first, rest, true
	}
	return "", name, true
}

func isImageRegistry(host string) bool {
	return host == "localhost" || strings.ContainsAny(host, ".:")
}

func splitImageTag(ref string) (name, tag, digest string) {
	if i := strings.LastIndex(ref, "@"); i >= 0 {
		digest = ref[i+1:]
		ref = ref[:i]
	}
	slash := strings.LastIndex(ref, "/")
	colon := strings.LastIndex(ref, ":")
	if colon > slash {
		return ref[:colon], ref[colon+1:], digest
	}
	return ref, "", digest
}

func dockerImagePresent(image string) bool {
	_, err := executil.RunCapture("", "docker", "image", "inspect", "--format", "{{.Id}}", image)
	return err == nil
}

func ensureHubImagesViaMirror(repoRoot string) {
	out, err := executil.RunCapture(repoRoot, "docker", "compose", "config", "--images")
	if err != nil {
		output.Warn("Could not list Compose images, continuing with docker compose up.")
		return
	}
	seen := map[string]struct{}{}
	for _, image := range splitLines(out) {
		if _, ok := seen[image]; ok {
			continue
		}
		seen[image] = struct{}{}
		mirror, ok := hubMirrorRef(image)
		if !ok || mirror == image {
			continue
		}
		if dockerImagePresent(image) {
			continue
		}
		output.Info("Pulling %s from %s", image, mirror)
		if _, err := executil.RunCapture("", "docker", "pull", mirror); err != nil {
			output.Warn("Mirror pull failed for %s. Docker Compose will try the image name as written.", image)
			continue
		}
		if _, err := executil.RunCapture("", "docker", "tag", mirror, image); err != nil {
			output.Warn("Could not tag %s as %s.", mirror, image)
		}
	}
}

func DockerComposeUp(repoRoot string) error {
	ensureHubImagesViaMirror(repoRoot)
	const maxAttempts = 5
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		stderr, err := runDockerComposeUp(repoRoot)
		if err == nil {
			return nil
		}
		port, ok := parseDockerPortConflict(stderr)
		if !ok {
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			return err
		}
		containers, findErr := containersUsingPort(port)
		if findErr != nil {
			return findErr
		}
		if len(containers) == 0 {
			output.Warn("Port %d is already allocated, but no running Docker container was found.", port)
			if exitErr, ok := err.(*exec.ExitError); ok {
				os.Exit(exitErr.ExitCode())
			}
			return err
		}
		output.Warn("Port %d is already in use by Docker container(s): %s", port, strings.Join(containers, ", "))
		if !tools.IsInteractiveTerminal(os.Stdin) {
			output.Die(1, "Port %d is in use and stdin is not interactive. Aborting.", port)
		}
		yes, promptErr := tools.PromptYesNo(os.Stderr, os.Stdin, "Remove container(s) and retry")
		if promptErr != nil {
			return promptErr
		}
		if !yes {
			output.Die(1, "Aborted because port %d is still in use.", port)
		}
		if err := removeDockerContainers(containers); err != nil {
			return err
		}
		output.Info("Retrying Docker Compose...")
	}
	return fmt.Errorf("docker compose up failed after %d port-conflict retries", maxAttempts)
}
