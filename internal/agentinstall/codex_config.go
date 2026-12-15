package agentinstall

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const codexLocalServer = "mainpath-local"

type codexServer struct {
	Name      string `json:"name"`
	Enabled   bool   `json:"enabled"`
	Transport struct {
		Type    string   `json:"type"`
		Command string   `json:"command"`
		Args    []string `json:"args"`
	} `json:"transport"`
}

func codexExecutable(home string) string {
	if candidate, err := exec.LookPath("codex"); err == nil {
		return candidate
	}
	if runtime.GOOS == "darwin" {
		for _, apps := range []string{"/Applications", filepath.Join(home, "Applications")} {
			candidate := filepath.Join(apps, "ChatGPT.app", "Contents", "Resources",
				"codex-cli", "CodexCLI.app", "Contents", "MacOS", "codex")
			if resolved, err := exec.LookPath(candidate); err == nil {
				return resolved
			}
		}
	}
	return ""
}

func codexLocalAction(servers []codexServer) string {
	localNameTaken := false
	disabled := false
	for _, server := range servers {
		if server.Name != codexLocalServer && server.Name != mcpServerName {
			continue
		}
		localNameTaken = localNameTaken || server.Name == codexLocalServer
		transport := server.Transport
		base := strings.TrimSuffix(strings.ToLower(filepath.Base(transport.Command)), ".exe")
		if transport.Type == "stdio" && (base == "mp" || base == "mainpath" || base == "ap") &&
			len(transport.Args) == 2 && transport.Args[0] == "mcp" && transport.Args[1] == "serve" {
			if server.Enabled {
				return "present"
			}
			disabled = true
		}
	}
	if disabled {
		return "disabled"
	}
	if localNameTaken {
		return "manual"
	}
	return "missing"
}

func codexNativeMCP(home, exe string, install bool) Target {
	configRoot := os.Getenv("CODEX_HOME")
	if configRoot == "" {
		configRoot = filepath.Join(home, ".codex")
	}
	target := Target{
		Name: "codex-native-mcp", Path: filepath.Join(configRoot, "config.toml"),
		Kind: "mcp", Action: "manual",
	}
	codex := codexExecutable(home)
	if codex == "" {
		return target
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	raw, err := exec.CommandContext(ctx, codex, "mcp", "list", "--json").Output()
	if err != nil {
		return target
	}
	var servers []codexServer
	if err := json.Unmarshal(raw, &servers); err != nil {
		return target
	}
	target.Action = codexLocalAction(servers)
	if target.Action != "missing" || !install {
		return target
	}
	if err := exec.CommandContext(ctx, codex, "mcp", "add", codexLocalServer, "--",
		exe, "mcp", "serve").Run(); err != nil {
		target.Action = "manual"
		return target
	}
	target.Action = "installed"
	return target
}
