package mobile

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/androidsdk"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/platform"
)

func EnsureIOSSimulator() error {
	udid, err := findAvailableSimulatorUDID()
	if err != nil {
		return err
	}
	return bootIOSSimulator(udid)
}

func findAvailableSimulatorUDID() (string, error) {
	devicesByRuntime, err := listAvailableIOSSimulators()
	if err != nil {
		return "", err
	}
	for runtime, devices := range devicesByRuntime {
		if !strings.Contains(strings.ToLower(runtime), "ios") {
			continue
		}
		for _, device := range devices {
			if !device.IsAvailable {
				continue
			}
			udid := strings.TrimSpace(device.UDID)
			if udid == "" {
				continue
			}
			if strings.Contains(strings.ToLower(device.Name), "iphone") {
				return udid, nil
			}
		}
	}
	return "", fmt.Errorf("no iOS simulator found")
}

func EnsureAndroidEmulator() error {
	_, err := ensureAndroidEmulator("", "")
	return err
}

func ensureAndroidEmulator(osKey, modelKey string) (string, error) {
	androidsdk.ConfigureEnv()
	if _, err := androidsdk.ResolveAdb(); err != nil {
		output.Die(1, "adb not found — install Android SDK platform-tools.")
	}
	if remote := androidRemoteADBHost(); remote != "" {
		output.Info("Using remote Android emulator via %s", remote)
		if err := connectAndroidRemoteADB(remote); err != nil {
			return "", err
		}
		if err := waitAndroidBootAny(); err != nil {
			return "", err
		}
		// Flutter/Expo need the adb serial (host:port), not a synthetic AVD name.
		return "", nil
	}
	// Fail before AVD/system-image install — those take minutes and cannot help on Tart guests.
	if err := assertAndroidEmulatorHostSupported(); err != nil {
		return "", err
	}
	if osKey != "" || modelKey != "" {
		if avd, _ := matchRunningAndroidEmulatorAVD(osKey, modelKey); avd != "" {
			output.Info("Android emulator %s already running", avd)
			return avd, nil
		}
	} else if out, _ := executil.RunCapture("", "adb", "devices"); strings.Contains(out, "\tdevice") {
		output.Info("Android device already available")
		return "", nil
	}
	emulator, err := resolveAndroidEmulatorBinary()
	if err != nil {
		output.Warn("No Android emulator running and emulator binary was not found.")
		return "", nil
	}
	avd, err := ensureAndroidAVD(osKey, modelKey, emulator)
	if err != nil {
		return "", err
	}
	if avd != "" {
		output.Info("Starting Android emulator %s...", avd)
		if err := startAndroidEmulator(emulator, avd); err != nil {
			return "", err
		}
		if err := waitAndroidBootForAVD(avd); err != nil {
			return "", err
		}
		return avd, nil
	}
	output.Warn("No Android emulator running and no AVD found.")
	return "", nil
}

func waitAndroidBootForAVD(avd string) error {
	adb, err := androidsdk.ResolveAdb()
	if err != nil {
		return err
	}
	output.Info("Waiting for Android emulator to finish boot...")

	const maxAttempts = 600
	var serial string
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if serial == "" {
			serial, _ = findAndroidEmulatorSerialForAVD("", avd)
		}
		if serial == "" {
			if attempt%30 == 0 {
				output.Info("Still waiting for Android emulator... (%ds)", attempt)
			}
			time.Sleep(time.Second)
			continue
		}
		// Always target the AVD serial — bare `adb shell` fails with
		// "more than one device/emulator" when another emulator is attached.
		_, _ = executil.RunCapture("", adb, "-s", serial, "wait-for-device")
		out, _ := executil.RunCapture("", adb, "-s", serial, "shell", "getprop", "sys.boot_completed")
		if strings.TrimSpace(strings.Trim(out, "\r\n")) == "1" {
			output.Info("Android emulator is ready")
			return nil
		}
		if attempt%30 == 0 {
			output.Info("Still waiting for Android emulator... (%ds)", attempt)
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("android emulator did not finish boot within %ds", maxAttempts)
}

func PrepareDevice(repoRoot, target, deviceID string) (string, error) {
	target = NormalizeTarget(target)
	switch target {
	case "ios-simulator", "ios-device":
		var udid string
		var err error
		if target == "ios-device" {
			if deviceID != "" && deviceID != "ios" {
				return deviceID, nil
			}
			return "", fmt.Errorf("device id is required for ios-device (e.g. mp run-local ios-device <UDID>)")
		}
		if strings.Contains(deviceID, "|") {
			parts := strings.SplitN(deviceID, "|", 2)
			udid, err = ensureIOSSimulatorUDID(parts[0], parts[1])
		} else if deviceID != "" && deviceID != "ios" {
			udid = deviceID
		} else {
			udid, err = findAvailableSimulatorUDID()
		}
		if err != nil {
			return "", err
		}
		if err := bootIOSSimulator(udid); err != nil {
			return "", err
		}
		return udid, nil
	case "android-emulator", "android-device":
		if target == "android-emulator" {
			if isAndroidDevicePreset(deviceID) {
				return "", nil
			}
			if deviceID == "" || deviceID == "android" {
				if _, err := ensureAndroidEmulator("", ""); err != nil {
					return "", err
				}
			}
		}
		if deviceID != "" && deviceID != "android" && !isAndroidDevicePreset(deviceID) {
			return resolveAndroidDeviceName(deviceID)
		}
		out, _ := executil.RunCapture(repoRoot, "adb", "devices")
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[1] == "device" {
				return resolveAndroidDeviceName(fields[0])
			}
		}
		return "android", nil
	default:
		return deviceID, nil
	}
}

func PrepareAndroidEmulator(repoRoot, osKey, modelKey, hardwareID string) (string, error) {
	if presetOS, presetModel, ok := parseAndroidPreset(hardwareID); ok {
		if osKey == "" {
			osKey = presetOS
		}
		if modelKey == "" {
			modelKey = presetModel
		}
		hardwareID = ""
	}

	avd, err := ensureAndroidEmulator(osKey, modelKey)
	if err != nil {
		return "", err
	}
	// Remote sidecar: flutter needs the adb serial (host:port), never a local AVD name.
	if remote := androidRemoteADBHost(); remote != "" {
		if serial := firstADBDeviceSerial(repoRoot); serial != "" {
			return serial, nil
		}
		return remote, nil
	}
	if hardwareID != "" && hardwareID != "android" {
		return resolveExpoAndroidDeviceName(hardwareID)
	}
	if avd != "" {
		return avd, nil
	}
	if osKey != "" || modelKey != "" {
		if name := androidAVDName(osKey, modelKey); name != "" {
			return name, nil
		}
	}
	if serial := firstADBDeviceSerial(repoRoot); serial != "" {
		return resolveExpoAndroidDeviceName(serial)
	}
	return "android", nil
}

func firstADBDeviceSerial(repoRoot string) string {
	out, _ := executil.RunCapture(repoRoot, "adb", "devices")
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == "device" {
			return fields[0]
		}
	}
	return ""
}

type adbTarget struct {
	Serial string
	AVD    string
}

// ResolveADBSerial maps an AVD name, emulator serial, or USB serial to a connected adb serial.
// PrepareAndroidEmulator returns AVD names such as platform_api_35_pixel8; adb only accepts emulator-5554.
func ResolveADBSerial(repoRoot, device string) (string, error) {
	out, _ := executil.RunCapture(repoRoot, "adb", "devices")
	var connected []adbTarget
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] != "device" {
			continue
		}
		target := adbTarget{Serial: fields[0]}
		if strings.HasPrefix(fields[0], "emulator-") {
			if name, err := resolveAndroidDeviceName(fields[0]); err == nil {
				target.AVD = name
			}
		}
		connected = append(connected, target)
	}
	return pickADBSerial(device, connected)
}

func pickADBSerial(requested string, connected []adbTarget) (string, error) {
	if len(connected) == 0 {
		return "", fmt.Errorf("no connected Android device or emulator found")
	}
	requested = strings.TrimSpace(requested)
	if requested == "" || requested == "android" {
		return connected[0].Serial, nil
	}
	for _, target := range connected {
		if target.Serial == requested || target.AVD == requested {
			return target.Serial, nil
		}
	}
	return "", fmt.Errorf("adb device %q not found", requested)
}

func resolveSimulatorUDID(osKey, model string) (string, error) {
	return ensureIOSSimulatorUDID(osKey, model)
}

func resolveExpoAndroidDeviceName(serial string) (string, error) {
	if !strings.HasPrefix(serial, "emulator-") {
		return serial, nil
	}
	name, err := resolveAndroidDeviceName(serial)
	if err != nil {
		return "", err
	}
	if strings.HasPrefix(name, "emulator-") {
		return "", fmt.Errorf("could not resolve expo device name for %s", serial)
	}
	return name, nil
}

func resolveAndroidDeviceName(serial string) (string, error) {
	if !strings.HasPrefix(serial, "emulator-") {
		return serial, nil
	}
	// Prefer getprop — `adb emu avd name` appends a trailing "OK" line that must not
	// become part of the AVD name (breaks matching + boot waits with multiple emulators).
	for _, args := range [][]string{
		{"-s", serial, "shell", "getprop", "ro.boot.qemu.avd_name"},
		{"-s", serial, "shell", "getprop", "ro.kernel.qemu.avd_name"},
		{"-s", serial, "emu", "avd", "name"},
	} {
		out, err := executil.RunCapture("", "adb", args...)
		if err != nil {
			continue
		}
		if name := firstAndroidAVDNameLine(out); name != "" {
			return name, nil
		}
	}
	return serial, nil
}

func firstAndroidAVDNameLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(strings.Trim(line, "\r"))
		if name == "" || strings.EqualFold(name, "OK") {
			continue
		}
		return name
	}
	return ""
}

func resolveAndroidEmulatorBinary() (string, error) {
	if path, err := executil.LookPath("emulator"); err == nil {
		return path, nil
	}
	sdk := androidSDKHome()
	if sdk == "" {
		return "", fmt.Errorf("android SDK not found")
	}
	name := "emulator"
	if platform.IsWindows() {
		name = "emulator.exe"
	}
	candidate := filepath.Join(sdk, "emulator", name)
	if _, err := os.Stat(candidate); err == nil {
		return candidate, nil
	}
	return "", fmt.Errorf("emulator binary not found")
}

func ensureAndroidAVD(osKey, modelKey, emulator string) (string, error) {
	avd, err := matchAndroidAVD(osKey, modelKey, emulator)
	if err != nil {
		return "", err
	}
	if avd != "" {
		return avd, nil
	}
	if osKey == "" && modelKey == "" {
		return firstAndroidAVD(emulator)
	}
	output.Info("No matching Android AVD found; creating one (%s%s%s)...", osKey, separatorForLog(osKey, modelKey), modelKey)
	return createAndroidAVD(osKey, modelKey)
}

func matchAndroidAVD(osKey, modelKey, emulator string) (string, error) {
	avds, err := listAndroidAVDs(emulator)
	if err != nil {
		return "", err
	}
	if len(avds) == 0 {
		return "", nil
	}
	if osKey == "" && modelKey == "" {
		return avds[0], nil
	}
	if osKey == "" {
		for _, avd := range avds {
			if avd == modelKey {
				return avd, nil
			}
		}
	}
	expected := androidAVDName(osKey, modelKey)
	if expected != "" {
		for _, avd := range avds {
			if avd == expected {
				return avd, nil
			}
		}
	}
	for _, avd := range avds {
		if androidAVDMatchesPreset(avd, osKey, modelKey) {
			return avd, nil
		}
	}
	return "", nil
}

func firstAndroidAVD(emulator string) (string, error) {
	avds, err := listAndroidAVDs(emulator)
	if err != nil {
		return "", err
	}
	if len(avds) == 0 {
		return "", nil
	}
	return avds[0], nil
}

func listAndroidAVDs(emulator string) ([]string, error) {
	out, err := executil.RunCapture("", emulator, "-list-avds")
	if err != nil {
		return nil, err
	}
	var avds []string
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		avd := strings.TrimSpace(line)
		if avd != "" {
			avds = append(avds, avd)
		}
	}
	return avds, nil
}

func createAndroidAVD(osKey, modelKey string) (string, error) {
	sdk := androidSDKHome()
	if sdk == "" {
		return "", fmt.Errorf("ANDROID_HOME or ANDROID_SDK_ROOT is required to create Android emulators")
	}
	avdmanager, err := androidCLITool(sdk, "avdmanager")
	if err != nil {
		return "", err
	}
	sdkmanager, err := androidCLITool(sdk, "sdkmanager")
	if err != nil {
		return "", err
	}
	api := androidAPIDigits(osKey)
	if api == "" {
		api = "35"
	}
	abi := androidABI()
	requestedImage := fmt.Sprintf("system-images;android-%s;google_apis;%s", api, abi)
	systemImage := requestedImage
	if !androidSystemImageInstalled(sdk, api, abi) {
		output.Info("Installing Android system image %s...", systemImage)
		installErr := runAndroidToolWithInput("y\n", sdkmanager, systemImage)
		if !androidSystemImageInstalled(sdk, api, abi) {
			fallbackAPI, fallbackImage, ok := androidFirstInstalledSystemImage(sdk, abi)
			if !ok {
				hint := androidSDKWritableHint(sdk)
				if installErr != nil {
					return "", fmt.Errorf(
						"android system image %s is missing and could not be installed: %w%s",
						requestedImage, installErr, hint,
					)
				}
				return "", fmt.Errorf(
					"android system image %s is missing and could not be installed%s",
					requestedImage, hint,
				)
			}
			output.Warn(
				"Could not install %s; using installed image %s instead",
				requestedImage, fallbackImage,
			)
			api = fallbackAPI
			systemImage = fallbackImage
		}
	}

	avd := androidAVDName(api, modelKey)
	deviceCandidates := androidDeviceIDCandidates(modelKey)
	output.Info("Creating Android emulator %s...", avd)
	var lastErr error
	for i, deviceID := range deviceCandidates {
		if err := runAndroidToolWithInput("no\n", avdmanager, "create", "avd", "-n", avd, "-k", systemImage, "-d", deviceID); err != nil {
			lastErr = err
			msg := err.Error()
			if strings.Contains(msg, "Package path is not valid") {
				return "", fmt.Errorf(
					"android system image %s is not usable by avdmanager (valid images may differ from the requested API)\n%w",
					systemImage, err,
				)
			}
			if i+1 < len(deviceCandidates) {
				output.Warn("Device profile %q not found in Android SDK; trying %q", deviceID, deviceCandidates[i+1])
			}
			continue
		}
		return avd, nil
	}
	if lastErr != nil {
		return "", lastErr
	}
	return "", fmt.Errorf("failed to create Android emulator %s", avd)
}

func androidSystemImageInstalled(sdk, api, abi string) bool {
	path := filepath.Join(sdk, "system-images", "android-"+api, "google_apis", abi)
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func androidFirstInstalledSystemImage(sdk, abi string) (api, packagePath string, ok bool) {
	root := filepath.Join(sdk, "system-images")
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", "", false
	}
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), "android-") {
			continue
		}
		candidateAPI := strings.TrimPrefix(entry.Name(), "android-")
		if !androidSystemImageInstalled(sdk, candidateAPI, abi) {
			continue
		}
		return candidateAPI,
			fmt.Sprintf("system-images;android-%s;google_apis;%s", candidateAPI, abi),
			true
	}
	return "", "", false
}

func androidSDKWritableHint(sdk string) string {
	testPath := filepath.Join(sdk, ".ap-write-test")
	if err := os.WriteFile(testPath, []byte("ok"), 0o644); err != nil {
		return fmt.Sprintf(
			"\nAndroid SDK at %s is not writable by the current user — sdkmanager cannot install new system images.\n"+
				"Ask an admin to install the needed image or use an already installed API level / physical android-device.",
			sdk,
		)
	}
	_ = os.Remove(testPath)
	return ""
}

func startAndroidEmulator(emulator, avd string) error {
	if err := assertAndroidEmulatorHostSupported(); err != nil {
		return err
	}
	args := []string{"-avd", avd, "-netdelay", "none", "-netspeed", "full", "-no-metrics"}
	cmd := exec.Command(emulator, args...)
	var stderr strings.Builder
	cmd.Stdout = nil
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	// Emulator often spends ~10–20s shutting down after HV_UNSUPPORTED.
	select {
	case err := <-done:
		return androidEmulatorStartFailure(err, stderr.String())
	case <-time.After(25 * time.Second):
		return nil
	}
}

func androidEmulatorStartFailure(err error, stderr string) error {
	msg := strings.TrimSpace(stderr)
	if msg == "" {
		msg = "emulator process exited immediately"
	}
	if strings.Contains(msg, "HV_UNSUPPORTED") || strings.Contains(msg, "failed to initialize HVF") {
		return fmt.Errorf(
			"android emulator cannot run here: nested Hypervisor (HVF) is unavailable\n"+
				"macOS cloud workspaces are Tart VMs — Apple only allows nested virtualization for Linux guests, not macOS\n"+
				"use a physical Android device (android-device) or run the emulator on a native Mac / Ubuntu workspace\n%s",
			msg,
		)
	}
	if err != nil {
		return fmt.Errorf("android emulator failed to start: %w\n%s", err, msg)
	}
	return fmt.Errorf("android emulator failed to start:\n%s", msg)
}

func assertAndroidEmulatorHostSupported() error {
	if !platform.IsMacOS() {
		return nil
	}
	if androidRemoteADBHost() != "" {
		return nil
	}
	// Tart/Virtualization.framework macOS guests cannot nest HVF for the Android emulator.
	// Apple only exposes nested virtualization for Linux guests.
	model, _ := executil.RunCapture("", "/usr/sbin/sysctl", "-n", "hw.model")
	hw, _ := executil.RunCapture("", "/usr/sbin/sysctl", "-n", "machdep.cpu.brand_string")
	combined := strings.ToLower(strings.TrimSpace(model) + " " + strings.TrimSpace(hw))
	if strings.Contains(combined, "virtual") || strings.Contains(combined, "tart") {
		return fmt.Errorf(
			"android emulator is not supported inside macOS cloud workspaces (nested HVF unavailable)\n" +
				"configure ANDROID_REMOTE_ADB_HOST (Sidecar-VM), use android-device, or run on a native Mac / Ubuntu workspace",
		)
	}
	return nil
}

func androidRemoteADBHost() string {
	if host := strings.TrimSpace(os.Getenv("ANDROID_REMOTE_ADB_HOST")); host != "" {
		return host
	}
	for _, path := range []string{
		"/usr/local/etc/doppelt-digital/workspace/android-remote.env",
		filepath.Join(os.Getenv("HOME"), ".config/doppelt-digital/android-remote.env"),
	} {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(data), "\n") {
			line = strings.TrimSpace(line)
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			if strings.TrimSpace(key) == "ANDROID_REMOTE_ADB_HOST" {
				return strings.Trim(strings.TrimSpace(value), `"'`)
			}
		}
	}
	return ""
}

func connectAndroidRemoteADB(hostPort string) error {
	adb, err := androidsdk.ResolveAdb()
	if err != nil {
		return err
	}
	output.Info("Connecting adb to %s...", hostPort)
	out, err := executil.RunCapture("", adb, "connect", hostPort)
	msg := strings.TrimSpace(out)
	if err != nil {
		return fmt.Errorf("adb connect %s failed: %w\n%s", hostPort, err, msg)
	}
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "unable to connect") || strings.Contains(lower, "failed to connect") {
		return fmt.Errorf("adb connect %s failed: %s", hostPort, msg)
	}
	if msg != "" {
		output.Info("%s", msg)
	}
	return nil
}

func waitAndroidBootAny() error {
	adb, err := androidsdk.ResolveAdb()
	if err != nil {
		return err
	}
	output.Info("Waiting for remote Android emulator to finish boot...")
	_, _ = executil.RunCapture("", adb, "wait-for-device")

	const maxAttempts = 600
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		out, _ := executil.RunCapture("", adb, "shell", "getprop", "sys.boot_completed")
		if strings.TrimSpace(strings.Trim(out, "\r\n")) == "1" {
			output.Info("Android emulator is ready")
			return nil
		}
		if attempt%30 == 0 {
			output.Info("Still waiting for Android emulator... (%ds)", attempt)
		}
		time.Sleep(time.Second)
	}
	return fmt.Errorf("android emulator did not finish boot within %ds", maxAttempts)
}

func runAndroidToolWithInput(input, name string, args ...string) error {
	androidsdk.ConfigureEnv()
	cmd := exec.Command(name, args...)
	cmd.Stdin = strings.NewReader(input)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func androidCLITool(sdk, name string) (string, error) {
	if path, err := executil.LookPath(name); err == nil {
		return path, nil
	}
	candidates := []string{
		fmt.Sprintf("%s/cmdline-tools/latest/bin/%s", sdk, name),
		fmt.Sprintf("%s/cmdline-tools/current/bin/%s", sdk, name),
		fmt.Sprintf("%s/tools/bin/%s", sdk, name),
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("%s not found in Android SDK", name)
}

func androidSDKHome() string {
	return androidsdk.Home()
}

func androidABI() string {
	return androidsdk.DefaultABI()
}

func androidDeviceID(modelKey string) string {
	candidates := androidDeviceIDCandidates(modelKey)
	if len(candidates) == 0 {
		return "pixel"
	}
	return candidates[0]
}

func androidDeviceIDCandidates(modelKey string) []string {
	switch androidNormKey(modelKey) {
	case "pixel8pro":
		// Older cmdline-tools device catalogs stop at Pixel 7 Pro.
		return []string{"pixel_8_pro", "pixel_7_pro", "pixel"}
	case "pixel8":
		return []string{"pixel_8", "pixel_7", "pixel"}
	case "pixel7pro":
		return []string{"pixel_7_pro", "pixel"}
	case "pixel7":
		return []string{"pixel_7", "pixel"}
	default:
		return []string{"pixel"}
	}
}

func androidAVDName(osKey, modelKey string) string {
	api := androidAPIDigits(osKey)
	if api == "" {
		api = "35"
	}
	model := androidNormKey(modelKey)
	if model == "" {
		model = "device"
	}
	return "platform_api_" + api + "_" + model
}

func androidAPIDigits(osKey string) string {
	return regexp.MustCompile(`[^0-9]`).ReplaceAllString(osKey, "")
}

func androidNormKey(value string) string {
	return regexp.MustCompile(`[^a-z0-9]+`).ReplaceAllString(strings.ToLower(value), "")
}

func separatorForLog(left, right string) string {
	if left != "" && right != "" {
		return ", "
	}
	return ""
}

func isAndroidDevicePreset(deviceID string) bool {
	if deviceID == "" || deviceID == "android" {
		return false
	}
	if strings.HasPrefix(deviceID, "emulator-") {
		return false
	}
	return strings.Contains(deviceID, "|")
}

func parseAndroidPreset(deviceID string) (osKey, modelKey string, ok bool) {
	if !isAndroidDevicePreset(deviceID) {
		return "", "", false
	}
	parts := strings.SplitN(deviceID, "|", 2)
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1]), true
}

func matchRunningAndroidEmulatorAVD(osKey, modelKey string) (string, error) {
	out, _ := executil.RunCapture("", "adb", "devices")
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] != "device" || !strings.HasPrefix(fields[0], "emulator-") {
			continue
		}
		name, err := resolveAndroidDeviceName(fields[0])
		if err != nil {
			continue
		}
		if androidAVDMatchesPreset(name, osKey, modelKey) {
			return name, nil
		}
	}
	return "", nil
}

var androidPlatformAVDModel = regexp.MustCompile(`(?i)^platform_api_\d+_(.+)$`)

// androidAVDModelFromName extracts the model segment from platform_api_{api}_{model}.
func androidAVDModelFromName(avdName string) string {
	if m := androidPlatformAVDModel.FindStringSubmatch(strings.TrimSpace(avdName)); len(m) == 2 {
		return androidNormKey(m[1])
	}
	return ""
}

func androidAVDMatchesPreset(avdName, osKey, modelKey string) bool {
	if osKey == "" && modelKey == "" {
		return true
	}
	expected := androidAVDName(osKey, modelKey)
	if avdName == expected {
		return true
	}
	osDigits := androidAPIDigits(osKey)
	modelNorm := androidNormKey(modelKey)
	key := androidNormKey(avdName)
	if osDigits != "" && !strings.Contains(key, osDigits) {
		return false
	}
	if modelNorm == "" {
		return true
	}
	// Exact model segment only — "pixel8" must not match "pixel8pro".
	if avdModel := androidAVDModelFromName(avdName); avdModel != "" {
		return avdModel == modelNorm
	}
	return key == modelNorm
}

func findAndroidEmulatorSerialForAVD(repoRoot, avd string) (string, error) {
	out, _ := executil.RunCapture(repoRoot, "adb", "devices")
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[1] != "device" || !strings.HasPrefix(fields[0], "emulator-") {
			continue
		}
		name, err := resolveAndroidDeviceName(fields[0])
		if err != nil {
			continue
		}
		if name == avd {
			return fields[0], nil
		}
	}
	return "", nil
}
