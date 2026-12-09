package bootstrap

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

type ToolVersion struct {
	Plugin  string
	Version string
}

var asdfPluginNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

// normalizeFvmFlutterVersion maps asdf-style channel versions (e.g. 3.44.0-stable)
// to the bare version FVM expects (3.44.0).
func normalizeFvmFlutterVersion(version string) string {
	version = strings.TrimSpace(version)
	for _, suffix := range []string{"-stable", "-beta", "-dev"} {
		if strings.HasSuffix(version, suffix) {
			return strings.TrimSuffix(version, suffix)
		}
	}
	return version
}

func EnsureToolVersions(repoRoot string) error {
	path := filepath.Join(repoRoot, ".tool-versions")
	if _, err := os.Stat(path); os.IsNotExist(err) {
		output.Warn("No .tool-versions found, skipping tool bootstrap")
		return nil
	}
	versions, err := parseToolVersions(path)
	if err != nil {
		return err
	}
	if len(versions) == 0 {
		return nil
	}
	output.Info("Ensuring tool versions from .tool-versions...")
	if platform.IsWindows() {
		return ensureToolVersionsWindows(repoRoot, versions)
	}
	return ensureToolVersionsUnix(versions)
}

func parseToolVersions(path string) ([]ToolVersion, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var versions []ToolVersion
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		versions = append(versions, ToolVersion{Plugin: fields[0], Version: fields[1]})
	}
	return versions, scanner.Err()
}

func ReadToolVersions(path string) ([]ToolVersion, error) {
	return parseToolVersions(path)
}

func ToolVersionInstalled(plugin, version string) bool {
	ok, _ := asdfVersionInstalled(plugin, version)
	return ok
}

// InstallToolVersion installs one pinned tool and returns an error when it
// cannot. It does not exit the process.
func InstallToolVersion(repoRoot string, tv ToolVersion) error {
	if platform.IsWindows() {
		return installWindowsToolVersion(repoRoot, tv)
	}
	if !executil.CommandExists("asdf") {
		return fmt.Errorf("asdf is not installed")
	}
	return installUnixToolVersion(tv)
}

func ensureToolVersionsUnix(versions []ToolVersion) error {
	if !executil.CommandExists("asdf") {
		output.Error("Required tool 'asdf' was not found.")
		output.Info("Open MainPath app and verify that all required developer tools are installed.")
		os.Exit(1)
	}
	for _, tv := range versions {
		if err := installUnixToolVersion(tv); err != nil {
			return err
		}
	}
	output.Info("Tool versions ready")
	return nil
}

func installUnixToolVersion(tv ToolVersion) error {
	if !asdfPluginNamePattern.MatchString(tv.Plugin) {
		return fmt.Errorf("invalid asdf plugin name %q", tv.Plugin)
	}
	installed, _ := asdfVersionInstalled(tv.Plugin, tv.Version)
	if installed {
		output.Info("%s %s is already installed", tv.Plugin, tv.Version)
		markFlutterSDKSafe(tv.Plugin)
		return nil
	}
	return withAsdfInstallLock(func() error {
		// Another repository may have finished the same installation while
		// this process waited for the shared asdf lock.
		if installed, _ := asdfVersionInstalled(tv.Plugin, tv.Version); installed {
			markFlutterSDKSafe(tv.Plugin)
			return nil
		}
		if err := ensureAsdfPlugin(tv.Plugin); err != nil {
			return err
		}
		output.Info("Installing %s %s via asdf...", tv.Plugin, tv.Version)
		if err := executil.RunInteractive(nil, "asdf", []string{"install", tv.Plugin, tv.Version}, executil.Options{}); err != nil {
			return err
		}
		markFlutterSDKSafe(tv.Plugin)
		return nil
	})
}

func markFlutterSDKSafe(plugin string) {
	if plugin == "flutter" {
		EnsureFlutterGitSafe()
	}
}

func asdfVersionInstalled(plugin, version string) (bool, error) {
	home := os.Getenv("ASDF_DATA_DIR")
	if home == "" {
		home = filepath.Join(os.Getenv("HOME"), ".asdf")
	}
	p := filepath.Join(home, "installs", plugin, version)
	_, err := os.Stat(p)
	if err == nil {
		return true, nil
	}
	return false, nil
}

// asdf stores plugins alongside its runtime installs, including when the
// user overrides ASDF_DATA_DIR. Keep custom and already installed plugins.
func ensureAsdfPlugin(plugin string) error {
	dataDir := os.Getenv("ASDF_DATA_DIR")
	if dataDir == "" {
		dataDir = filepath.Join(os.Getenv("HOME"), ".asdf")
	}
	info, err := os.Stat(filepath.Join(dataDir, "plugins", plugin))
	if err == nil {
		if !info.IsDir() {
			return fmt.Errorf("asdf plugin %q is not a directory", plugin)
		}
		return nil
	}
	if !os.IsNotExist(err) {
		return fmt.Errorf("inspect asdf plugin %q: %w", plugin, err)
	}
	args := []string{"plugin", "add", plugin}
	if plugin == "php" {
		args = append(args, "https://github.com/asdf-community/asdf-php.git")
	}
	output.Info("Adding asdf plugin %s...", plugin)
	return executil.RunLogged(nil, "asdf", args, executil.Options{})
}

func ExecTool(repoRoot, tool string, args ...string) error {
	if platform.IsWindows() {
		return execWindowsTool(repoRoot, tool, args...)
	}
	if !executil.CommandExists("asdf") {
		output.Error("Required tool 'asdf' was not found.")
		os.Exit(1)
	}
	all := append([]string{"exec", tool}, args...)
	return executil.RunInteractive(nil, "asdf", all, executil.Options{Dir: repoRoot})
}

func ExecNPM(repoRoot string, args ...string) error {
	return ExecTool(repoRoot, "npm", args...)
}

func ExecNPMRun(repoRoot, script string, extra ...string) error {
	args := append([]string{"run", script, "--"}, extra...)
	return ExecNPM(repoRoot, args...)
}

func npmExecArgs(cli string, args ...string) []string {
	return append([]string{"exec", "--", cli}, args...)
}

func ExecNPMExec(repoRoot, cli string, args ...string) error {
	return ExecNPM(repoRoot, npmExecArgs(cli, args...)...)
}
