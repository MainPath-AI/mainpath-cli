package feedback

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const Repository = "gitlab.mainpath.ai:5050/open-source/doppelt-digital-gmbh/mainpath-feedback-tool/packages/docker/feedback-tool"
const Image = Repository + "@sha256:9206888586b877ecf4d3058722be76333b07effdb70baa8d2820d865176fe5ed"
const prefix = "mainpath-feedback-"
const instanceLabel = "ai.mainpath.feedback.instance"
const targetLabel = "ai.mainpath.feedback.target"
const portLabel = "ai.mainpath.feedback.port"
const appURLLabel = "ai.mainpath.feedback.app-url"

var instanceName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,40}$`)

type Instance struct {
	ID         string `json:"id"`
	Target     string `json:"website"`
	URL        string `json:"feedbackUrl"`
	Running    bool   `json:"running"`
	ReviewPath string `json:"reviewPath,omitempty"`
	external   bool
}

type containerInfo struct {
	ID     string
	Config struct{ Labels map[string]string }
	State  struct{ Running bool }
}

func docker(ctx context.Context, input []byte, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "docker", args...)
	if input != nil {
		cmd.Stdin = bytes.NewReader(input)
	}
	out, err := cmd.Output()
	if err != nil {
		var failed *exec.ExitError
		if errors.As(err, &failed) {
			return nil, fmt.Errorf("Docker %s: %s", args[0], strings.TrimSpace(string(failed.Stderr)))
		}
		return nil, fmt.Errorf("Docker %s: %w", args[0], err)
	}
	return out, nil
}

func inspect(ctx context.Context, reference string) (containerInfo, error) {
	var rows []containerInfo
	raw, err := docker(ctx, nil, "container", "inspect", reference)
	if err != nil {
		return containerInfo{}, err
	}
	if err = json.Unmarshal(raw, &rows); err != nil {
		return containerInfo{}, err
	}
	if len(rows) != 1 || !instanceName.MatchString(rows[0].Config.Labels[instanceLabel]) {
		return containerInfo{}, errors.New("This container is not a MainPath Feedback instance")
	}
	return rows[0], nil
}

func describe(item containerInfo) Instance {
	labels := item.Config.Labels
	id := labels[instanceLabel]
	appURL := labels[appURLLabel]
	external := appURL != ""
	if !external {
		appURL = "http://" + prefix + id + ".localhost:" + labels[portLabel]
	}
	return Instance{ID: id, Target: labels[targetLabel], URL: appURL, Running: item.State.Running, external: external}
}

func List(ctx context.Context) ([]Instance, error) {
	out, err := docker(ctx, nil, "ps", "-a", "--filter", "label="+instanceLabel, "--format", "{{.ID}}")
	if err != nil {
		return nil, err
	}
	result := make([]Instance, 0)
	for _, id := range strings.Fields(string(out)) {
		item, err := inspect(ctx, id)
		if err != nil {
			return nil, err
		}
		result = append(result, describe(item))
	}
	return result, nil
}

func targetURL(raw string) (*url.URL, string, error) {
	target, err := url.Parse(raw)
	if err != nil || target.Hostname() == "" || target.User != nil || target.Fragment != "" || (target.Scheme != "http" && target.Scheme != "https") {
		return nil, "", errors.New("Use an HTTP(S) website URL without credentials or fragment")
	}
	original := target.String()
	switch strings.ToLower(target.Hostname()) {
	case "localhost", "127.0.0.1", "::1":
		if target.Scheme != "http" || target.Port() == "" {
			return nil, "", errors.New("Local websites need HTTP and an explicit port")
		}
		target.Host = net.JoinHostPort("host.docker.internal", target.Port())
	}
	return target, original, nil
}

func Start(ctx context.Context, name, rawTarget, image string) (Instance, error) {
	if !instanceName.MatchString(name) {
		return Instance{}, errors.New("Use a lowercase instance name of up to 41 letters, digits or hyphens")
	}
	target, original, err := targetURL(rawTarget)
	if err != nil {
		return Instance{}, err
	}
	if image == "" {
		image = Image
	}
	localTarget := ""
	if target.Hostname() == "host.docker.internal" {
		localTarget = target.Scheme + "://" + target.Host
	}
	containerName := prefix + name
	list, err := List(ctx)
	if err != nil {
		return Instance{}, err
	}
	port := ""
	for _, existing := range list {
		if existing.ID != name {
			continue
		}
		if existing.external {
			return Instance{}, fmt.Errorf("Feedback instance %q is managed by its Docker deployment", name)
		}
		if existing.Running && existing.Target != original {
			return Instance{}, fmt.Errorf("Stop %q before changing its website", name)
		}
		if existing.Target == original {
			if !existing.Running {
				if _, err = docker(ctx, nil, "start", containerName); err != nil {
					return Instance{}, err
				}
			}
			existing.Running = true
			return configure(ctx, existing, target.String())
		}
		current, err := inspect(ctx, containerName)
		if err != nil {
			return Instance{}, err
		}
		port = current.Config.Labels[portLabel]
		if _, err = docker(ctx, nil, "container", "rm", current.ID); err != nil {
			return Instance{}, err
		}
	}
	if port == "" {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return Instance{}, err
		}
		_, port, _ = net.SplitHostPort(listener.Addr().String())
		_ = listener.Close()
	}
	instance := Instance{ID: name, Target: original, URL: "http://" + containerName + ".localhost:" + port, Running: true}
	args := []string{"run", "-d", "--name", containerName, "--label", instanceLabel + "=" + name, "--label", targetLabel + "=" + original, "--label", portLabel + "=" + port,
		"-p", "127.0.0.1:" + port + ":8080", "--mount", "type=volume,source=" + containerName + ",target=/data",
		"-e", "APP_URL=" + instance.URL, "-e", "PREVIEW_BASE_URL=" + instance.URL}
	if localTarget != "" {
		args = append(args, "--add-host", "host.docker.internal:host-gateway", "-e", "FEEDBACK_LOCAL_TARGET="+localTarget)
	}
	if _, err = docker(ctx, nil, append(args, image)...); err != nil {
		return Instance{}, err
	}
	return configure(ctx, instance, target.String())
}

func configure(ctx context.Context, instance Instance, target string) (Instance, error) {
	ready, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	client := &http.Client{Timeout: 2 * time.Second, Transport: &http.Transport{}}
	defer client.CloseIdleConnections()
	parsed, _ := url.Parse(instance.URL)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		req, _ := http.NewRequestWithContext(ready, "GET", "http://127.0.0.1:"+parsed.Port()+"/api/health", nil)
		req.Host = parsed.Host
		if res, err := client.Do(req); err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				break
			}
		}
		select {
		case <-ready.Done():
			return Instance{}, fmt.Errorf("Feedback instance %q did not become ready: %w", instance.ID, ready.Err())
		case <-ticker.C:
		}
	}
	raw, err := Call(ctx, instance.ID, map[string]any{"action": "configure", "name": instance.ID, "target": target})
	if err != nil {
		return Instance{}, err
	}
	var result struct {
		Path string `json:"path"`
	}
	if err = json.Unmarshal(raw, &result); err != nil {
		return Instance{}, err
	}
	instance.ReviewPath = result.Path
	return instance, nil
}

func Stop(ctx context.Context, id string) error {
	item, err := find(ctx, id)
	if err != nil {
		return err
	}
	if !item.State.Running {
		return nil
	}
	_, err = docker(ctx, nil, "stop", item.ID)
	return err
}

func find(ctx context.Context, id string) (containerInfo, error) {
	if !instanceName.MatchString(id) {
		return containerInfo{}, errors.New("Invalid feedback instance")
	}
	item, err := inspect(ctx, prefix+id)
	if err != nil {
		return containerInfo{}, err
	}
	if item.Config.Labels[instanceLabel] != id {
		return containerInfo{}, errors.New("Feedback instance identity mismatch")
	}
	return item, nil
}

func Call(ctx context.Context, id string, request map[string]any) (json.RawMessage, error) {
	item, err := find(ctx, id)
	if err != nil {
		return nil, err
	}
	if !item.State.Running {
		return nil, fmt.Errorf("Feedback instance %q is stopped", id)
	}
	raw, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	result, err := docker(ctx, raw, "exec", "-i", item.ID, "node", "/app/docker/all-in-one/operator.mjs")
	if err != nil {
		return nil, err
	}
	if !json.Valid(result) {
		return nil, errors.New("Invalid response from feedback instance")
	}
	return json.RawMessage(result), nil
}
