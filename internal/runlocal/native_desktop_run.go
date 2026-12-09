package runlocal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func runNativeMacos(ctx context.Context, rctx *repo.Context, opts Options) error {
	if !platform.IsMacOS() {
		return fmt.Errorf("native macOS development requires macOS with Xcode")
	}

	args := opts.Args
	target := mobile.NormalizeTarget(args.Target)
	if target == "" {
		target = nativeDefaultTarget(rctx.Config.TechStack)
	}
	if target != "macos" {
		return fmt.Errorf("run target %q is not available for native-macos (available: macos)", target)
	}

	project, err := discoverMacosProject(rctx.Root)
	if err != nil {
		return err
	}

	derivedData := filepath.Join(os.TempDir(), "ap-native-macos", project.Scheme)
	output.Info("Building %s for macOS...", project.Scheme)
	xcodeArgs := []string{
		"-project", project.Project,
		"-scheme", project.Scheme,
		"-configuration", "Debug",
		"-derivedDataPath", derivedData,
		"build",
	}
	if err := executil.RunInteractive(ctx, "xcodebuild", xcodeArgs, executil.Options{Dir: project.Dir}); err != nil {
		return err
	}

	appPath := filepath.Join(derivedData, "Build", "Products", "Debug", project.Scheme+".app")
	if _, err := os.Stat(appPath); err != nil {
		found, findErr := findBuiltMacosApp(derivedData)
		if findErr != nil {
			return fmt.Errorf("built app not found at %s", appPath)
		}
		appPath = found
	}

	output.Info("Opening %s...", appPath)
	return executil.RunInteractive(ctx, "open", []string{appPath}, executil.Options{})
}

func runNativeWindows(ctx context.Context, rctx *repo.Context, opts Options) error {
	if !platform.IsWindows() {
		return fmt.Errorf("native Windows development requires Windows with the .NET SDK")
	}

	args := opts.Args
	target := mobile.NormalizeTarget(args.Target)
	if target == "" {
		target = nativeDefaultTarget(rctx.Config.TechStack)
	}
	if target != "windows" {
		return fmt.Errorf("run target %q is not available for native-windows (available: windows)", target)
	}

	csproj, err := discoverWindowsProject(rctx.Root)
	if err != nil {
		return err
	}

	output.Info("Running %s...", csproj)
	return executil.RunInteractive(ctx, "dotnet", []string{"run", "--project", csproj, "-c", "Debug"}, executil.Options{
		Dir: rctx.Root,
	})
}

func discoverMacosProject(repoRoot string) (iosProject, error) {
	searchRoots := []string{filepath.Join(repoRoot, "macos"), repoRoot}
	var projects []string
	for _, root := range searchRoots {
		if _, statErr := os.Stat(root); statErr != nil {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if !d.IsDir() || !strings.HasSuffix(d.Name(), ".xcodeproj") {
				return nil
			}
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return nil
			}
			if strings.Count(rel, string(os.PathSeparator)) > 1 {
				return nil
			}
			projects = append(projects, path)
			return nil
		})
		if len(projects) > 0 {
			break
		}
	}
	if len(projects) == 0 {
		return iosProject{}, fmt.Errorf("no Xcode project found (expected macos/*.xcodeproj)")
	}
	path := projects[0]
	scheme := strings.TrimSuffix(filepath.Base(path), ".xcodeproj")
	return iosProject{
		Dir:     filepath.Dir(path),
		Project: path,
		Scheme:  scheme,
	}, nil
}

func discoverWindowsProject(repoRoot string) (string, error) {
	searchRoots := []string{filepath.Join(repoRoot, "windows"), repoRoot}
	var csproj string
	for _, root := range searchRoots {
		if _, statErr := os.Stat(root); statErr != nil {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() {
				return nil
			}
			if strings.EqualFold(filepath.Ext(d.Name()), ".csproj") {
				csproj = path
				return filepath.SkipAll
			}
			return nil
		})
		if csproj != "" {
			return csproj, nil
		}
	}
	return "", fmt.Errorf("no .csproj found (expected windows/*.csproj)")
}

func findBuiltMacosApp(derivedData string) (string, error) {
	var found string
	_ = filepath.WalkDir(filepath.Join(derivedData, "Build", "Products"), func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if strings.HasSuffix(d.Name(), ".app") {
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	if found == "" {
		return "", fmt.Errorf("no .app in derived data")
	}
	return found, nil
}
