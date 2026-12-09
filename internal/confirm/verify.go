package confirm

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/androidsdk"
	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/tools"
)

// Inspect uses the same post-install checks as confirm, without installing or reporting.
func Inspect(startDir string) error {
	loaded, err := Load(startDir)
	if err != nil {
		return err
	}
	var missing []string
	for _, tool := range Plan(loaded.Repos, runtime.GOOS) {
		if err := verifyTool(tool); err != nil {
			output.Warn("%s: %v", tool.Name, err)
			missing = append(missing, tool.Name)
		} else {
			output.OK("%s", tool.Name)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("required project tools unavailable: %s", strings.Join(missing, ", "))
	}
	return nil
}

func verifyTool(tool Tool) error {
	if tool.Plugin != "" {
		bootstrap.ConfigureAsdfPath()
		name := commandForPlugin(tool.Plugin)
		if runtime.GOOS == "windows" {
			_, err := bootstrap.ResolveTool(tool.RepoRoot, name)
			return err
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		defer cancel()
		which := exec.CommandContext(ctx, "asdf", "which", name)
		which.Dir = tool.RepoRoot
		// Pin selection in the repository, including workspaces that use two
		// versions of the same tool in different subdirectories.
		value, err := which.Output()
		if err != nil {
			return fmt.Errorf("asdf cannot resolve %s for %s", name, tool.ID)
		}
		path := strings.TrimSpace(string(value))
		if _, err := exec.LookPath(path); err != nil {
			return fmt.Errorf("%s is not executable", tool.ID)
		}
		_, err = exec.LookPath(name)
		return err
	}
	switch tool.ID {
	case "sops":
		_, err := tools.ResolveSopsPath()
		return err
	case "docker":
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := exec.CommandContext(ctx, "docker", "info").Run(); err != nil {
			return fmt.Errorf("Docker daemon is not reachable")
		}
	case "adb":
		if !androidsdk.Ready() {
			return fmt.Errorf("Android setup incomplete (Java, command-line tools, licenses, platform-tools, SDK platform or build tools)")
		}
	default:
		if _, err := bootstrap.ResolveTool(tool.RepoRoot, tool.Command); err != nil {
			return err
		}
	}
	return nil
}
