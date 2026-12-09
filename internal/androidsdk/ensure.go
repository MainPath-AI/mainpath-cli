package androidsdk

import (
	"archive/zip"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

const (
	cmdlineToolsVersion = "11076708"
	androidAPI          = "35"
	buildToolsVersion   = "35.0.0"
	javaAsdfVersion     = "latest:temurin-21"
)

// SetupPackages is the SDK slice mp confirm installs so a project can build
// for Android. The emulator image stays on the simulator path.
var SetupPackages = []string{
	"platform-tools",
	"platforms;android-" + androidAPI,
	"build-tools;" + buildToolsVersion,
}

type hooks struct {
	javaReady           func() bool
	installJava         func() error
	installCmdlineTools func(sdk string) error
	runInput            func(input, name string, args ...string) error
	persist             func(sdk string) error
}

// Ensure installs command-line tools, platform-tools, API 35 and build-tools
// into the existing SDK home, accepts the SDK licenses, and puts adb on PATH.
func Ensure() error {
	sdk := Home()
	if sdk == "" {
		sdk = DefaultHome()
	}
	return ensureAt(sdk, realHooks())
}

func DefaultHome() string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = strings.TrimSpace(os.Getenv("HOME"))
	}
	if platform.IsWindows() {
		if local := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); local != "" {
			return filepath.Join(local, "Android", "Sdk")
		}
		return filepath.Join(home, "AppData", "Local", "Android", "Sdk")
	}
	if platform.IsMacOS() {
		return filepath.Join(home, "Library", "Android", "sdk")
	}
	return filepath.Join(home, "Android", "Sdk")
}

// Ready inspects the SDK that a fresh MainPath process would select.
func Ready() bool {
	sdk := ConfigureEnv()
	return sdk != "" && sdkReady(sdk) && JavaHome() != ""
}

func sdkReady(sdk string) bool {
	return fileExists(adbPath(sdk)) && sdkManagerPath(sdk) != "" && fileExists(filepath.Join(sdk, "licenses", "android-sdk-license")) &&
		dirExists(filepath.Join(sdk, "platforms", "android-"+androidAPI)) &&
		dirExists(filepath.Join(sdk, "build-tools", buildToolsVersion))
}

func ensureAt(sdk string, h hooks) error {
	if strings.TrimSpace(sdk) == "" {
		return fmt.Errorf("android sdk directory is empty")
	}
	if err := os.MkdirAll(sdk, 0o755); err != nil {
		return err
	}
	os.Setenv("ANDROID_HOME", sdk)
	os.Setenv("ANDROID_SDK_ROOT", sdk)
	if h.javaReady == nil || !h.javaReady() {
		if h.installJava == nil {
			return fmt.Errorf("java is required to install the Android SDK")
		}
		if err := h.installJava(); err != nil {
			return err
		}
		if h.javaReady != nil && !h.javaReady() {
			return fmt.Errorf("java is required to install the Android SDK")
		}
	}
	if sdkReady(sdk) {
		ConfigureEnv()
		return persistSDK(h, sdk)
	}
	if sdkManagerPath(sdk) == "" {
		if h.installCmdlineTools == nil {
			return fmt.Errorf("android sdkmanager is missing")
		}
		output.Info("Installing Android command-line tools...")
		if err := h.installCmdlineTools(sdk); err != nil {
			return err
		}
	}
	manager := sdkManagerPath(sdk)
	if manager == "" {
		return fmt.Errorf("android sdkmanager is missing under %s", sdk)
	}
	ConfigureEnv()
	yes := strings.Repeat("y\n", 200)
	output.Info("Accepting Android SDK licenses...")
	if err := h.runInput(yes, manager, "--licenses"); err != nil {
		return fmt.Errorf("accept android sdk licenses: %w", err)
	}
	output.Info("Installing Android SDK packages...")
	args := append([]string{"--install"}, SetupPackages...)
	if err := h.runInput(yes, manager, args...); err != nil {
		return fmt.Errorf("install android sdk packages: %w", err)
	}
	if !sdkReady(sdk) {
		return fmt.Errorf("android sdk at %s is still missing adb or platform %s", sdk, androidAPI)
	}
	ConfigureEnv()
	return persistSDK(h, sdk)
}

func persistSDK(h hooks, sdk string) error {
	if h.persist == nil {
		return nil
	}
	if err := h.persist(sdk); err != nil {
		output.Warn("Could not save ANDROID_HOME: %v", err)
	}
	return nil
}

func realHooks() hooks {
	return hooks{
		javaReady:           func() bool { return JavaHome() != "" },
		installJava:         installTemurin,
		installCmdlineTools: downloadCmdlineTools,
		runInput:            runToolInput,
		persist:             persistEnv,
	}
}

func installTemurin() error {
	if !executil.CommandExists("asdf") {
		return fmt.Errorf("java is required to install the Android SDK, and asdf is not available")
	}
	dataDir := strings.TrimSpace(os.Getenv("ASDF_DATA_DIR"))
	if dataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			home = strings.TrimSpace(os.Getenv("HOME"))
		}
		dataDir = filepath.Join(home, ".asdf")
	}
	plugin := filepath.Join(dataDir, "plugins", "java")
	if info, err := os.Stat(plugin); err != nil || !info.IsDir() {
		output.Info("Adding asdf plugin java...")
		if err := executil.RunLogged(nil, "asdf", []string{"plugin", "add", "java"}, executil.Options{}); err != nil {
			return err
		}
	}
	output.Info("Installing Java for the Android SDK...")
	if err := executil.RunLogged(nil, "asdf", []string{"install", "java", javaAsdfVersion}, executil.Options{}); err != nil {
		return err
	}
	ensureJavaHomeEnv()
	if JavaHome() == "" {
		return fmt.Errorf("java was installed but no JDK was found")
	}
	return nil
}

func downloadCmdlineTools(sdk string) error {
	url := cmdlineToolsURL()
	tmp, err := os.CreateTemp("", "android-cmdline-tools-*.zip")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	tmp.Close()
	defer os.Remove(tmpName)
	if err := downloadFile(url, tmpName); err != nil {
		return err
	}
	return installCmdlineToolsZip(tmpName, sdk)
}

func cmdlineToolsURL() string {
	osName := "linux"
	switch {
	case platform.IsMacOS():
		osName = "mac"
	case platform.IsWindows():
		osName = "win"
	}
	return fmt.Sprintf(
		"https://dl.google.com/android/repository/commandlinetools-%s-%s_latest.zip",
		osName,
		cmdlineToolsVersion,
	)
}

func downloadFile(url, dest string) error {
	client := &http.Client{Timeout: 10 * time.Minute}
	resp, err := client.Get(url)
	if err != nil {
		return fmt.Errorf("download %s: %w", url, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download %s: HTTP %d", url, resp.StatusCode)
	}
	out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer out.Close()
	if _, err := io.Copy(out, resp.Body); err != nil {
		return err
	}
	return nil
}

func installCmdlineToolsZip(zipPath, sdk string) error {
	reader, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("open android command-line tools: %w", err)
	}
	defer reader.Close()
	tmp, err := os.MkdirTemp("", "android-cmdline-tools-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	for _, file := range reader.File {
		if err := extractZipFile(file, tmp); err != nil {
			return err
		}
	}
	source := filepath.Join(tmp, "cmdline-tools")
	if !dirExists(source) {
		source = tmp
	}
	dest := filepath.Join(sdk, "cmdline-tools", "latest")
	if err := os.RemoveAll(dest); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	if err := os.Rename(source, dest); err != nil {
		if copyErr := copyTree(source, dest); copyErr != nil {
			return fmt.Errorf("place android command-line tools: %w", err)
		}
	}
	if sdkManagerPath(sdk) == "" {
		return fmt.Errorf("sdkmanager was not found after unpacking command-line tools")
	}
	return nil
}

func copyTree(src, dest string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dest, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
		if err != nil {
			return err
		}
		defer out.Close()
		_, err = io.Copy(out, in)
		return err
	})
}

func extractZipFile(file *zip.File, dest string) error {
	name := filepath.Clean(file.Name)
	if name == "." || strings.HasPrefix(name, "..") || strings.Contains(name, ".."+string(os.PathSeparator)) {
		return fmt.Errorf("zip entry %q escapes the destination", file.Name)
	}
	target := filepath.Join(dest, name)
	if !strings.HasPrefix(target, dest+string(os.PathSeparator)) && target != dest {
		return fmt.Errorf("zip entry %q escapes the destination", file.Name)
	}
	if file.FileInfo().IsDir() {
		return os.MkdirAll(target, 0o755)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	in, err := file.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	mode := file.Mode()
	if mode == 0 {
		mode = 0o644
	}
	out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode.Perm())
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func runToolInput(input, name string, args ...string) error {
	ConfigureEnv()
	cmdName := name
	cmdArgs := args
	if platform.IsWindows() && strings.HasSuffix(strings.ToLower(name), ".bat") {
		cmdName = "cmd"
		cmdArgs = append([]string{"/c", name}, args...)
	}
	return executil.RunWithInput(input, cmdName, cmdArgs...)
}

func persistEnv(sdk string) error {
	if platform.IsWindows() {
		return persistWindowsEnv(sdk)
	}
	return persistUnixEnv(sdk)
}

func persistUnixEnv(sdk string) error {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return fmt.Errorf("home directory is unknown")
	}
	profile := filepath.Join(home, ".zshrc")
	if _, err := os.Stat(filepath.Join(home, ".bashrc")); err == nil {
		if _, zerr := os.Stat(profile); zerr != nil {
			profile = filepath.Join(home, ".bashrc")
		}
	}
	data, _ := os.ReadFile(profile)
	const marker = "# BEGIN application-platform android-sdk"
	if strings.Contains(string(data), marker) {
		return nil
	}
	block := fmt.Sprintf(`
%s
export ANDROID_HOME=%q
export ANDROID_SDK_ROOT=%q
export PATH="$ANDROID_HOME/emulator:$ANDROID_HOME/platform-tools:$ANDROID_HOME/cmdline-tools/latest/bin:$PATH"
# END application-platform android-sdk
`, marker, sdk, sdk)
	f, err := os.OpenFile(profile, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(block)
	return err
}

func persistWindowsEnv(sdk string) error {
	if !executil.CommandExists("powershell.exe") && !executil.CommandExists("powershell") {
		return fmt.Errorf("powershell is not available")
	}
	name := "powershell.exe"
	if !executil.CommandExists(name) {
		name = "powershell"
	}
	script := fmt.Sprintf(`$sdk=%q; $p=[Environment]::GetEnvironmentVariable('Path','User'); $dirs=@("$sdk\emulator","$sdk\platform-tools","$sdk\cmdline-tools\latest\bin"); [Environment]::SetEnvironmentVariable('ANDROID_HOME',$sdk,'User'); [Environment]::SetEnvironmentVariable('ANDROID_SDK_ROOT',$sdk,'User'); foreach($d in $dirs){ if([string]::IsNullOrEmpty($p)){ $p=$d } elseif($p -notlike ('*'+$d+'*')){ $p=$d+';'+$p } }; [Environment]::SetEnvironmentVariable('Path',$p,'User')`, sdk)
	return executil.RunLogged(nil, name, []string{"-NoProfile", "-Command", script}, executil.Options{})
}

func sdkManagerPath(sdk string) string {
	name := "sdkmanager"
	if platform.IsWindows() {
		name = "sdkmanager.bat"
	}
	candidates := []string{
		filepath.Join(sdk, "cmdline-tools", "latest", "bin", name),
		filepath.Join(sdk, "cmdline-tools", "current", "bin", name),
		filepath.Join(sdk, "tools", "bin", name),
	}
	for _, candidate := range candidates {
		if fileExists(candidate) {
			return candidate
		}
	}
	root := filepath.Join(sdk, "cmdline-tools")
	entries, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		candidate := filepath.Join(root, entry.Name(), "bin", name)
		if fileExists(candidate) {
			return candidate
		}
	}
	return ""
}

func adbPath(sdk string) string {
	name := "adb"
	if platform.IsWindows() {
		name = "adb.exe"
	}
	return filepath.Join(sdk, "platform-tools", name)
}
