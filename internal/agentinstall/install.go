package agentinstall

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/cliinstall"
)

type Target struct {
	Name   string `json:"name"`
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Action string `json:"action"`
}

type Result struct {
	Executable string   `json:"executable"`
	Version    string   `json:"version"`
	Targets    []Target `json:"targets"`
}

func Install() (*Result, error) {
	exe, err := ExecutablePath()
	if err != nil {
		return nil, err
	}
	version, err := pluginVersion()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	result := &Result{Executable: exe, Version: version}
	mcp := mcpServerConfig(exe)

	removeLegacyInstall(home)
	cursorPlugin := filepath.Join(home, ".cursor", "plugins", "local", pluginName)
	if err := copyPluginTree(cursorPlugin); err != nil {
		return nil, fmt.Errorf("cursor plugin: %w", err)
	}
	if err := writePluginMCP(cursorPlugin, mcp); err != nil {
		return nil, err
	}
	result.Targets = append(result.Targets, Target{
		Name: "cursor-plugin", Path: cursorPlugin, Kind: "plugin", Action: "installed",
	})

	cursorSkills := filepath.Join(home, ".cursor", "skills")
	if err := copyEmbeddedSkills(cursorSkills); err != nil {
		return nil, fmt.Errorf("cursor skills: %w", err)
	}
	result.Targets = append(result.Targets, Target{
		Name: "cursor-skills", Path: cursorSkills, Kind: "skills", Action: "installed",
	})

	cursorMCP := filepath.Join(home, ".cursor", "mcp.json")
	if err := mergeJSONMCP(cursorMCP, mcp); err != nil {
		return nil, fmt.Errorf("cursor mcp: %w", err)
	}
	result.Targets = append(result.Targets, Target{
		Name: "cursor-mcp", Path: cursorMCP, Kind: "mcp", Action: "merged",
	})

	if shouldInstallClaude(home) {
		claudePlugin := filepath.Join(home, ".claude", "plugins", pluginName)
		if err := copyPluginTree(claudePlugin); err != nil {
			return nil, fmt.Errorf("claude plugin: %w", err)
		}
		if err := writePluginMCP(claudePlugin, mcp); err != nil {
			return nil, err
		}
		claudeSkills := filepath.Join(home, ".claude", "skills")
		if err := copyEmbeddedSkills(claudeSkills); err != nil {
			return nil, fmt.Errorf("claude skills: %w", err)
		}
		claudeJSON := filepath.Join(home, ".claude.json")
		if err := mergeJSONMCP(claudeJSON, mcp); err != nil {
			return nil, fmt.Errorf("claude mcp: %w", err)
		}
		result.Targets = append(result.Targets, Target{
			Name: "claude-plugin", Path: claudePlugin, Kind: "plugin", Action: "installed",
		}, Target{
			Name: "claude-skills", Path: claudeSkills, Kind: "skills", Action: "installed",
		}, Target{
			Name: "claude-mcp", Path: claudeJSON, Kind: "mcp", Action: "merged",
		})
	}

	if shouldInstallCodex(home) {
		codexPlugin := filepath.Join(home, ".codex", "plugins", pluginName)
		if err := copyPluginTree(codexPlugin); err != nil {
			return nil, fmt.Errorf("codex plugin: %w", err)
		}
		if err := writePluginMCP(codexPlugin, mcp); err != nil {
			return nil, err
		}
		codexSkills := filepath.Join(home, ".codex", "skills")
		if err := copyEmbeddedSkills(codexSkills); err != nil {
			return nil, fmt.Errorf("codex skills: %w", err)
		}
		codexMCP := filepath.Join(home, ".codex", "mcp.json")
		if err := mergeJSONMCP(codexMCP, mcp); err != nil {
			return nil, fmt.Errorf("codex mcp: %w", err)
		}
		result.Targets = append(result.Targets, Target{
			Name: "codex-plugin", Path: codexPlugin, Kind: "plugin", Action: "installed",
		}, Target{
			Name: "codex-skills", Path: codexSkills, Kind: "skills", Action: "installed",
		}, Target{
			Name: "codex-mcp", Path: codexMCP, Kind: "mcp", Action: "merged",
		})
		result.Targets = append(result.Targets, codexNativeMCP(home, exe, true))
	}

	if shouldInstallOpenCode(home) {
		opencodeSkills := filepath.Join(home, ".config", "opencode", "skills", pluginName)
		if err := copyPluginTree(opencodeSkills); err != nil {
			return nil, fmt.Errorf("opencode skills: %w", err)
		}
		result.Targets = append(result.Targets, Target{
			Name: "opencode-skills", Path: opencodeSkills, Kind: "skills", Action: "installed",
		})
	}

	return result, nil
}

func Status() (*Result, error) {
	exe, err := ExecutablePath()
	if err != nil {
		return nil, err
	}
	version, err := pluginVersion()
	if err != nil {
		return nil, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	result := &Result{Executable: exe, Version: version}
	cursorPlugin := filepath.Join(home, ".cursor", "plugins", "local", pluginName)
	result.Targets = append(result.Targets, statusTarget("cursor-plugin", cursorPlugin, "plugin"))
	result.Targets = append(result.Targets, statusTarget("cursor-skills", filepath.Join(home, ".cursor", "skills"), "skills"))
	result.Targets = append(result.Targets, statusTarget("cursor-mcp", filepath.Join(home, ".cursor", "mcp.json"), "mcp"))
	if shouldInstallClaude(home) {
		result.Targets = append(result.Targets, statusTarget("claude-plugin", filepath.Join(home, ".claude", "plugins", pluginName), "plugin"))
		result.Targets = append(result.Targets, statusTarget("claude-skills", filepath.Join(home, ".claude", "skills"), "skills"))
		result.Targets = append(result.Targets, statusTarget("claude-mcp", filepath.Join(home, ".claude.json"), "mcp"))
	}
	if shouldInstallCodex(home) {
		result.Targets = append(result.Targets, statusTarget("codex-plugin", filepath.Join(home, ".codex", "plugins", pluginName), "plugin"))
		result.Targets = append(result.Targets, statusTarget("codex-skills", filepath.Join(home, ".codex", "skills"), "skills"))
		result.Targets = append(result.Targets, statusTarget("codex-mcp", filepath.Join(home, ".codex", "mcp.json"), "mcp"))
		result.Targets = append(result.Targets, codexNativeMCP(home, exe, false))
	}
	return result, nil
}

func ExecutablePath() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("resolve MainPath executable: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if stable := cliinstall.HomebrewExecutable(exe); stable != "" && fileExists(stable) {
		return stable, nil
	}
	return preferredMCPExecutable(exe, runtime.GOOS), nil
}

func pluginVersion() (string, error) {
	raw, err := pluginFS.ReadFile(pluginDirName + "/plugin.json")
	if err != nil {
		return "", err
	}
	var doc struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		return "", err
	}
	if strings.TrimSpace(doc.Version) == "" {
		return "unknown", nil
	}
	return doc.Version, nil
}

func preferredMCPExecutable(exe, goos string) string {
	name := filepath.Base(exe)
	candidates := []string{"mainpath"}
	if goos == "windows" {
		name = strings.TrimSuffix(strings.ToLower(name), ".exe")
		candidates = []string{"mainpath.exe"}
	} else if name == "ap" {
		candidates = append(candidates, "mp")
	}
	if name == "ap" || name == "mp" {
		for _, preferred := range candidates {
			candidate := filepath.Join(filepath.Dir(exe), preferred)
			if fileExists(candidate) {
				return candidate
			}
		}
	}
	return exe
}

func mcpServerConfig(exe string) map[string]any {
	return map[string]any{
		"command": exe,
		"args":    []string{"mcp", "serve"},
	}
}

func copyEmbeddedSkills(destRoot string) error {
	if err := os.MkdirAll(destRoot, 0o755); err != nil {
		return err
	}
	skillsRoot := pluginDirName + "/skills"
	entries, err := fs.ReadDir(pluginFS, skillsRoot)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if err := os.RemoveAll(filepath.Join(destRoot, entry.Name())); err != nil {
			return err
		}
	}
	return fs.WalkDir(pluginFS, skillsRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(skillsRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(destRoot, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := pluginFS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func copyPluginTree(dest string) error {
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	if err := os.MkdirAll(dest, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(pluginFS, pluginDirName, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(pluginDirName, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		target := filepath.Join(dest, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := pluginFS.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}

func writePluginMCP(pluginRoot string, server map[string]any) error {
	payload := map[string]any{
		"mcpServers": map[string]any{
			mcpServerName: server,
		},
	}
	return writeJSON(filepath.Join(pluginRoot, "mcp.json"), payload)
}

func mergeJSONMCP(path string, server map[string]any) error {
	doc := map[string]any{}
	raw, err := os.ReadFile(path)
	if err == nil && len(strings.TrimSpace(string(raw))) > 0 {
		if err := json.Unmarshal(raw, &doc); err != nil {
			return fmt.Errorf("parse %s: %w", path, err)
		}
	}
	servers, _ := doc["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	if legacyName != mcpServerName {
		delete(servers, legacyName)
	}
	if existing, ok := servers[mcpServerName]; !ok || cliMCPCommand(existing) {
		servers[mcpServerName] = server
	}
	doc["mcpServers"] = servers
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return writeJSON(path, doc)
}

func cliMCPCommand(value any) bool {
	server, ok := value.(map[string]any)
	if !ok {
		return false
	}
	command, _ := server["command"].(string)
	base := strings.TrimSuffix(strings.ToLower(filepath.Base(command)), ".exe")
	return base == "mp" || base == "ap" || base == "mainpath"
}

func writeJSON(path string, value any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func removeLegacyInstall(home string) {
	if legacyName == pluginName {
		return
	}
	paths := []string{
		filepath.Join(home, ".cursor", "plugins", "local", legacyName),
		filepath.Join(home, ".claude", "plugins", legacyName),
		filepath.Join(home, ".codex", "plugins", legacyName),
		filepath.Join(home, ".config", "opencode", "skills", legacyName),
	}
	for _, path := range paths {
		_ = os.RemoveAll(path)
	}
}

func statusTarget(name, path, kind string) Target {
	action := "missing"
	if _, err := os.Stat(path); err == nil {
		action = "present"
	}
	return Target{Name: name, Path: path, Kind: kind, Action: action}
}

func shouldInstallClaude(home string) bool {
	if commandExists("claude") {
		return true
	}
	return dirExists(filepath.Join(home, ".claude")) || fileExists(filepath.Join(home, ".claude.json"))
}

func shouldInstallCodex(home string) bool {
	if codexExecutable(home) != "" {
		return true
	}
	return dirExists(filepath.Join(home, ".codex"))
}

func shouldInstallOpenCode(home string) bool {
	if commandExists("opencode") {
		return true
	}
	return dirExists(filepath.Join(home, ".config", "opencode"))
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
