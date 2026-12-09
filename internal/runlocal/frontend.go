package runlocal

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/androidsdk"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/mobile"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/remotedev"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
	"github.com/MainPath-AI/mainpath-cli/internal/trytunnel"
)

// expoWebWithoutChrome starts Expo's web bundler without a browser when the
// machine has no visible display. The public preview is the window.
func expoWebWithoutChrome(target string, webServer bool) bool {
	return mobile.NormalizeTarget(target) == "chrome" && webServer
}

// useFlutterWebServer prefers Flutter's web-server device in MainPath
// workspaces / code-server, where a desktop Chrome window is not visible in the IDE.
func useFlutterWebServer() bool {
	if v := strings.TrimSpace(os.Getenv("APPLICATION_PLATFORM_FLUTTER_WEB_SERVER")); v != "" {
		switch strings.ToLower(v) {
		case "1", "true", "yes", "on":
			return true
		case "0", "false", "no", "off":
			return false
		}
	}
	if os.Getenv("VSCODE_PROXY_URI") != "" {
		return true
	}
	if os.Getenv("CODE_SERVER") != "" || os.Getenv("CS_DISABLE_GETTING_STARTED_OVERRIDE") != "" {
		return true
	}
	if strings.Contains(os.Getenv("HOSTNAME"), "workspace") {
		return true
	}
	return headlessMachine()
}

// headlessMachine is a Linux or other Unix host without a display. macOS and
// Windows keep a normal Chrome window.
func headlessMachine() bool {
	return headlessOS(runtime.GOOS, os.Getenv("DISPLAY"), os.Getenv("WAYLAND_DISPLAY"))
}

func headlessOS(goos, display, wayland string) bool {
	if goos == "darwin" || goos == "windows" {
		return false
	}
	return strings.TrimSpace(display) == "" && strings.TrimSpace(wayland) == ""
}

func openHeadlessPreview(port int) string {
	if !headlessMachine() {
		return ""
	}
	return openWebPreview(port)
}

func openWebPreview(port int) string {
	if port <= 0 {
		return ""
	}
	ctx := context.Background()
	backend := strings.TrimSpace(os.Getenv("MP_BACKEND_URL"))
	if backend == "" {
		backend = auth.DefaultBackendURL
	}
	upstream := fmt.Sprintf("http://127.0.0.1:%d", port)
	session, err := trytunnel.Saved(ctx, backend, upstream, false, "")
	if err != nil {
		output.Warn("No public preview address: %v", err)
		return ""
	}
	fmt.Fprintf(os.Stdout, "Public preview: %s\n", session.URL)
	go func() {
		if err := remotedev.RunPublic(ctx, backend, session.Token, upstream); err != nil && ctx.Err() == nil {
			output.Warn("Public preview stopped: %v", err)
		}
	}()
	return session.URL
}

func runNextJS(ctx context.Context, rctx *repo.Context, opts Options) error {
	port := rctx.Config.Ports.Web
	if err := bootstrap.EnsurePortAvailable(port); err != nil {
		return err
	}
	if err := bootstrap.NPMInstall(rctx.Root, false); err != nil {
		return err
	}
	output.Info("Starting Next.js at http://localhost:%d/", port)
	previewURL := ""
	if opts.DefaultWebPreview || headlessMachine() {
		previewURL = openWebPreview(port)
	}
	AnnounceWhenListening(rctx, port, previewURL)
	defer startFeedbackForWebsite(ctx, rctx, opts, port)()
	return bootstrap.ExecNPMRun(rctx.Root, "dev", "--port", fmt.Sprintf("%d", port))
}

func runHugo(ctx context.Context, rctx *repo.Context, opts Options) error {
	port := rctx.Config.Ports.Homepage
	if port == 0 {
		port = rctx.Config.Ports.Web
	}
	if err := bootstrap.EnsurePortAvailable(port); err != nil {
		return err
	}
	output.Info("Going to run the Hugo Server at http://localhost:%d/", port)
	AnnounceWhenListening(rctx, port, openHeadlessPreview(port))
	defer startFeedbackForWebsite(ctx, rctx, opts, port)()
	return bootstrap.ExecTool(rctx.Root, "hugo", "server", "--port", fmt.Sprintf("%d", port))
}

func runAstro(ctx context.Context, rctx *repo.Context, opts Options) error {
	port := rctx.Config.Ports.Homepage
	if port == 0 {
		port = rctx.Config.Ports.Web
	}
	if err := bootstrap.EnsurePortAvailable(port); err != nil {
		return err
	}
	if err := bootstrap.NPMInstall(rctx.Root, false); err != nil {
		return err
	}
	output.Info("Going to run the Astro dev server at http://localhost:%d/", port)
	AnnounceWhenListening(rctx, port, openHeadlessPreview(port))
	defer startFeedbackForWebsite(ctx, rctx, opts, port)()
	return bootstrap.ExecNPMExec(rctx.Root, "astro", "dev", "--port", fmt.Sprintf("%d", port), "--host")
}

func runFlutter(ctx context.Context, rctx *repo.Context, opts Options) error {
	args := opts.Args
	if err := bootstrap.EnsureWindowsDeveloperMode(); err != nil {
		return err
	}
	if err := resolveMobileContext(rctx.Config, &args); err != nil {
		return err
	}
	if err := bootstrap.EnsurePortAvailable(args.Port); err != nil {
		return err
	}
	bootstrap.EnsureFlutterGitSafe()
	bootstrap.EnsureGitSafeDirectory(rctx.Root)
	output.Info("Installing dependencies...")
	if err := bootstrap.ExecTool(rctx.Root, "flutter", "pub", "get"); err != nil {
		return err
	}
	output.Info("Generating localizations...")
	if err := bootstrap.ExecTool(rctx.Root, "flutter", "gen-l10n"); err != nil {
		return err
	}
	output.OK("Done!")
	logEnvFiles(opts.EnvFiles)
	device := args.HardwareID
	target := mobile.NormalizeTarget(args.Target)
	if target == "chrome" {
		// Prefer Flutter web-server in remote/code-server workspaces so the IDE
		// Simple Browser can load localhost without a visible Chrome window.
		if opts.DefaultWebPreview || useFlutterWebServer() {
			device = "web-server"
			output.Info("Using Flutter web-server (no desktop Chrome window) on port %d", args.Port)
		} else {
			if err := bootstrap.EnsureChrome(); err != nil {
				return err
			}
			if device == "" {
				device = "chrome"
			}
		}
	} else {
		var prepared string
		var err error
		if target == "android-emulator" {
			prepared, err = mobile.PrepareAndroidEmulator(rctx.Root, args.OS, args.Model, device)
		} else {
			prepared, err = mobile.PrepareDevice(rctx.Root, args.Target, device)
		}
		if err != nil {
			return err
		}
		device = prepared
	}
	output.Info("Going to run Flutter on target %s (device %s, port %d)...", args.Target, device, args.Port)
	previewURL := ""
	if target == "chrome" && device == "web-server" {
		previewURL = openWebPreview(args.Port)
	}
	if target == "chrome" {
		AnnounceWhenListening(rctx, args.Port, previewURL)
	}
	runArgs := []string{"run", "--no-enable-impeller", "--web-port", fmt.Sprintf("%d", args.Port), "-d", device}
	if device == "web-server" {
		runArgs = append(runArgs, "--web-hostname", "0.0.0.0")
		if headlessMachine() {
			runArgs = append(runArgs, "--release")
		}
	}
	for _, envFile := range opts.EnvFiles {
		runArgs = append(runArgs, "--dart-define-from-file="+envFile)
	}
	return bootstrap.ExecTool(rctx.Root, "flutter", runArgs...)
}

func runExpo(ctx context.Context, rctx *repo.Context, opts Options) error {
	args := opts.Args
	if err := resolveMobileContext(rctx.Config, &args); err != nil {
		return err
	}
	target := mobile.NormalizeTarget(args.Target)

	if err := bootstrap.NPMInstall(rctx.Root, false); err != nil {
		return err
	}

	logEnvFiles(opts.EnvFiles)
	if err := bootstrap.ApplyExpoEnvFiles(rctx.Root, opts.EnvFiles); err != nil {
		return err
	}

	if target == "chrome" {
		headless := expoWebWithoutChrome(target, opts.DefaultWebPreview || useFlutterWebServer())
		if !headless {
			if err := bootstrap.EnsureChrome(); err != nil {
				return err
			}
		}
		if err := bootstrap.EnsurePortAvailable(args.Port); err != nil {
			return err
		}
		previewURL := ""
		if headless {
			previewURL = openWebPreview(args.Port)
			output.Info("Starting Expo web server (no Chrome window) at http://127.0.0.1:%d/ ...", args.Port)
			// Expo opens a browser unless CI is set. The public preview is the window.
			_ = os.Setenv("CI", "1")
			_ = os.Setenv("BROWSER", "none")
		} else {
			output.Info("Starting Expo web at http://localhost:%d/ ...", args.Port)
		}
		AnnounceWhenListening(rctx, args.Port, previewURL)
		return bootstrap.ExecNPMExec(rctx.Root, "expo", "start", "--web", "--port", fmt.Sprintf("%d", args.Port))
	}

	if !mobile.IsMobileIOSOrAndroid(args.Target) {
		if err := bootstrap.EnsurePortAvailable(args.Port); err != nil {
			return err
		}
	}
	var device string
	var err error
	if target == "android-emulator" {
		device, err = mobile.PrepareAndroidEmulator(rctx.Root, args.OS, args.Model, args.HardwareID)
	} else {
		device, err = mobile.PrepareDevice(rctx.Root, args.Target, args.HardwareID)
	}
	if err != nil {
		return err
	}
	output.Info("Starting Expo for target %s (device %s, Metro port %d)...", args.Target, device, args.Port)
	if target == "android-emulator" || target == "android-device" {
		if androidsdk.ConfigureEnv() == "" {
			return fmt.Errorf("android SDK not found (set ANDROID_HOME or install the SDK under ~/Library/Android/sdk)")
		}
		// Single command: build/install/launch + Metro on the project port.
		// A follow-up `expo start --android` without --device often opens a
		// different emulator when several are attached ("No development build").
		if err := bootstrap.EnsurePortAvailable(args.Port); err != nil {
			return err
		}
		return bootstrap.ExecNPMExec(
			rctx.Root,
			"expo",
			"run:android",
			"--device",
			device,
			"--port",
			fmt.Sprintf("%d", args.Port),
		)
	}
	if target == "ios-simulator" || target == "ios-device" {
		return bootstrap.ExecNPMExec(rctx.Root, "expo", "run:ios", "--device", device)
	}
	return bootstrap.ExecNPMExec(rctx.Root, "expo", "start", "--dev-client", "--port", fmt.Sprintf("%d", args.Port))
}

func logEnvFiles(files []string) {
	if len(files) == 0 {
		return
	}
	output.Info("Using these env files:")
	for _, f := range files {
		output.Info("  - %s", f)
	}
}
