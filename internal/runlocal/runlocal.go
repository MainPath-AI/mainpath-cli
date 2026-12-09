package runlocal

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
	"github.com/MainPath-AI/mainpath-cli/internal/whitelabel"
)

type Options struct {
	Args              mobile.RunArgs
	Env               string
	EnvFiles          []string
	ReadyToken        string
	DefaultWebPreview bool
	Feedback          bool
}

func Run(ctx context.Context, rctx *repo.Context, opts Options) error {
	cfg := rctx.Config
	args := opts.Args
	if opts.Feedback && cfg.TechStack != "hugo" && cfg.TechStack != "astro" && cfg.TechStack != "nextjs" {
		return fmt.Errorf("--feedback supports Hugo, Astro and Next.js websites")
	}

	if opts.Env == "" {
		opts.Env = "local"
	}
	envFiles, err := ResolveEnvFiles(opts.Env, cfg.EnvFiles)
	if err != nil {
		return err
	}
	opts.EnvFiles = envFiles

	logRepoContext(rctx)
	if message, manual := ManualRunMessage(cfg); manual {
		output.Info("%s", message)
		return nil
	}
	readyToken = opts.ReadyToken
	output.Info("Environment: %s", opts.Env)

	if err := validateVariationArg(cfg, args.VariationID); err != nil {
		output.Die(1, "%s", err.Error())
	}
	if args.VariationID != "" {
		if err := handleWhitelabel(rctx, args.VariationID); err != nil {
			return err
		}
	}

	if err := bootstrap.EnsureToolVersions(rctx.Root); err != nil {
		return err
	}

	switch cfg.TechStack {
	case "nestjs":
		return runNestJS(ctx, rctx, opts)
	case "fastapi":
		return runFastAPI(ctx, rctx, args)
	case "laravel":
		return runLaravel(ctx, rctx, args)
	case "nextjs":
		return runNextJS(ctx, rctx, opts)
	case "hugo":
		return runHugo(ctx, rctx, opts)
	case "astro":
		return runAstro(ctx, rctx, opts)
	case "flutter":
		return runFlutter(ctx, rctx, opts)
	case "react-native-expo":
		return runExpo(ctx, rctx, opts)
	case "native-ios":
		return runNativeIOS(ctx, rctx, opts)
	case "native-android":
		return runNativeAndroid(ctx, rctx, opts)
	case "native-macos":
		return runNativeMacos(ctx, rctx, opts)
	case "native-windows":
		return runNativeWindows(ctx, rctx, opts)
	default:
		return fmt.Errorf("unsupported tech stack: %s", cfg.TechStack)
	}
}

// ManualRunMessage is set on packages. They have no dev server, so run-local
// exits after the message instead of reporting an unknown stack.
func ManualRunMessage(cfg *config.RunLocal) (string, bool) {
	if cfg == nil || cfg.LocalRun == nil || strings.TrimSpace(cfg.LocalRun.Mode) != "manual" {
		return "", false
	}
	message := strings.TrimSpace(cfg.LocalRun.Message)
	if message == "" {
		message = "This repository has no local server. Continue in MainPath."
	}
	return message, true
}

func logRepoContext(rctx *repo.Context) {
	cfg := rctx.Config
	output.Info("Repository: %s (%s)", cfg.DisplayName, cfg.RepoID)
	output.Info("Category: %s | Tech stack: %s | Project: %s", cfg.Category, cfg.TechStack, cfg.ProjectID)
	if cfg.Ports.BackendAPI > 0 {
		output.Info("Backend API port: %d", cfg.Ports.BackendAPI)
	}
	if cfg.Ports.Web > 0 {
		output.Info("Web port: %d", cfg.Ports.Web)
	}
	if cfg.Ports.Homepage > 0 {
		output.Info("Homepage port: %d", cfg.Ports.Homepage)
	}
	if cfg.Mobile != nil {
		output.Info("Mobile default target: %s", cfg.Mobile.DefaultTarget)
	}
}

func handleWhitelabel(rctx *repo.Context, variationID string) error {
	output.Info("Applying whitelabel variation %s...", variationID)
	if err := ApplyWhitelabelScripts(rctx.Root, variationID, rctx.Config.TechStack); err != nil {
		return err
	}
	if err := whitelabel.ApplyLocal(whitelabel.ApplyLocalOptions{
		Root:      rctx.Root,
		VariantID: variationID,
		TechStack: rctx.Config.TechStack,
	}); err != nil {
		return err
	}
	return applyNativeWhitelabel(rctx, variationID)
}

// ApplyWhitelabelScripts runs the generated and custom copy scripts on every
// local run / apply. The create-whitelabel-variation.sh wrapper is only used
// when those copy scripts are missing (older generated repos).
func ApplyWhitelabelScripts(root, variationID, techStack string) error {
	_ = os.Setenv("VARIATION_ID", variationID)
	_ = os.Setenv("REPO_ROOT", root)
	if techStack != "" {
		_ = os.Setenv("TECH_STACK", techStack)
	}
	create := filepath.Join(root, "dev-scripts", "create-whitelabel-variation.sh")
	generated := filepath.Join(root, "dev-scripts", "copy-whitelabel-content-generated.sh")
	custom := filepath.Join(root, "dev-scripts", "custom", "copy-whitelabel-content-custom.sh")
	run := func(script string) error {
		if _, err := os.Stat(script); err != nil {
			return nil
		}
		output.Info("Running %s", script)
		return executil.RunInteractive(context.Background(), "bash", []string{script, variationID}, executil.Options{Dir: root})
	}
	if _, err := os.Stat(generated); err == nil {
		if err := run(generated); err != nil {
			return err
		}
		return run(custom)
	}
	return run(create)
}

func resolveMobileContext(cfg *config.RunLocal, args *mobile.RunArgs) error {
	if cfg.Mobile == nil {
		return nil
	}
	target := mobile.NormalizeTarget(args.Target)
	if target == "" {
		target = "chrome"
	}
	args.Target = target

	instance, err := mobile.PickFreeInstance(cfg.Ports.AppPortBase, cfg.Ports.Stride, target)
	if err != nil {
		return err
	}
	args.Instance = instance

	port, err := mobile.ResolvePortForRun(cfg.Ports.AppPortBase, cfg.Ports.Stride, target, instance)
	if err != nil {
		return err
	}
	args.Port = port

	if target != "android-emulator" {
		deviceID := mobile.DeviceIDForTarget(target, args.OS, args.Model, args.HardwareID)
		prepared, err := mobile.PrepareDevice("", target, deviceID)
		if err != nil {
			return err
		}
		args.HardwareID = prepared
	}
	return nil
}
