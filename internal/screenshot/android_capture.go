package screenshot

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func generateAndroid(opts Options) error {
	gradlew, androidDir, err := findGradlew(opts.Root)
	if err != nil {
		return err
	}
	output.Info("Android-Screenshots: assembleDebug + Emulator-Capture")
	warnIfMissingAndroidMapsKey(opts.Root)
	if err := invalidateAndroidPackaging(androidDir); err != nil {
		return err
	}
	if err := runLogged(androidDir, gradlew, "assembleDebug"); err != nil {
		return fmt.Errorf("assembleDebug: %w", err)
	}
	apk := findDebugAPK(androidDir)
	if apk == "" {
		return fmt.Errorf("Debug-APK nicht gefunden unter %s", androidDir)
	}
	serial, err := pickAndroidSerial()
	if err != nil {
		return err
	}
	pkg := androidApplicationID(opts.Root)
	// Change size before install/launch — wm size often pops the shade.
	defer func() {
		_ = runADB(serial, "shell", "wm", "size", "reset")
		_ = runADB(serial, "shell", "wm", "density", "reset")
	}()
	if err := applyAndroidCaptureSpec(serial, androidCaptureSizes[0]); err != nil {
		return err
	}
	dismissAndroidOverlays(serial)
	if err := runADB(serial, "install", "-r", apk); err != nil {
		return fmt.Errorf("adb install: %w", err)
	}
	dismissAndroidOverlays(serial)
	_ = runADB(serial, "shell", "pm", "grant", pkg, "android.permission.ACCESS_FINE_LOCATION")
	_ = runADB(serial, "shell", "pm", "grant", pkg, "android.permission.ACCESS_COARSE_LOCATION")
	lat, lng := cityMapCenter(opts)
	output.Info("Karten-Zentrum: %.4f, %.4f", lat, lng)
	setEmulatorGeo(serial, lng, lat)
	out := GoldensScreenshotsDir(opts)
	for _, locale := range []string{"de-DE", "en-US"} {
		locDir := filepath.Join(out, locale)
		if err := os.MkdirAll(locDir, 0o755); err != nil {
			return err
		}
		if err := clearRawScreenshots(locDir); err != nil {
			return err
		}
		setAndroidAppLocale(serial, pkg, locale)
		for _, spec := range androidCaptureSizes {
			if err := captureAndroidLocale(serial, pkg, locDir, spec, lat, lng); err != nil {
				return err
			}
		}
	}
	if err := NormalizeGoldensForFrameit(opts); err != nil {
		output.Warn("Frameit-Normalisierung: %v", err)
	}
	output.OK("Raw-Screenshots: %s", out)
	return nil
}

func invalidateAndroidPackaging(androidDir string) error {
	for _, rel := range []string{
		filepath.Join("app", "build", "intermediates", "assets"),
		filepath.Join("app", "build", "intermediates", "compressed_assets"),
		filepath.Join("app", "build", "outputs", "apk"),
	} {
		if err := os.RemoveAll(filepath.Join(androidDir, rel)); err != nil {
			return err
		}
	}
	return nil
}

func setAndroidAppLocale(serial, pkg, locale string) {
	_ = runADB(serial, "shell", "cmd", "locale", "set-app-locales", pkg, "--locales", locale)
}

func findGradlew(root string) (bin, dir string, err error) {
	for _, rel := range []string{
		filepath.Join("android", "gradlew"),
		"gradlew",
	} {
		p := filepath.Join(root, rel)
		if _, statErr := os.Stat(p); statErr == nil {
			return p, filepath.Dir(p), nil
		}
	}
	return "", "", fmt.Errorf("gradlew nicht gefunden unter %s", root)
}

func findDebugAPK(androidDir string) string {
	var found string
	_ = filepath.Walk(filepath.Join(androidDir, "app", "build", "outputs", "apk"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".apk") && strings.Contains(path, "debug") && !strings.Contains(path, "androidTest") {
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	return found
}

func androidApplicationID(root string) string {
	re := regexp.MustCompile(`applicationId\s+["']([^"']+)["']`)
	for _, rel := range []string{
		filepath.Join("android", "app", "build.gradle"),
		filepath.Join("app", "build.gradle"),
		filepath.Join("android", "app", "build.gradle.kts"),
		filepath.Join("app", "build.gradle.kts"),
	} {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		m := re.FindSubmatch(raw)
		if len(m) == 2 {
			return string(m[1])
		}
	}
	return "de.doppelt_digital.public_toilets"
}

func pickAndroidSerial() (string, error) {
	if s := strings.TrimSpace(os.Getenv("ANDROID_SERIAL")); s != "" {
		return s, nil
	}
	out, err := exec.Command(adbBin(), "devices").Output()
	if err != nil {
		return "", fmt.Errorf("adb devices: %w", err)
	}
	var emulator, physical string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasSuffix(line, "\tdevice") {
			continue
		}
		id := strings.Fields(line)[0]
		if strings.HasPrefix(id, "emulator-") {
			emulator = id
		} else {
			physical = id
		}
	}
	if emulator != "" {
		return emulator, nil
	}
	if physical != "" {
		return physical, nil
	}
	return "", fmt.Errorf("kein Android-Gerät/Emulator (adb devices)")
}

func adbBin() string {
	for _, root := range []string{
		strings.TrimSpace(os.Getenv("ANDROID_HOME")),
		strings.TrimSpace(os.Getenv("ANDROID_SDK_ROOT")),
	} {
		if root == "" {
			continue
		}
		p := filepath.Join(root, "platform-tools", "adb")
		if fileExecutable(p) {
			return p
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		p := filepath.Join(home, "Library", "Android", "sdk", "platform-tools", "adb")
		if fileExecutable(p) {
			return p
		}
	}
	if p, err := exec.LookPath("adb"); err == nil {
		return p
	}
	return "adb"
}

func runADB(serial string, args ...string) error {
	full := append([]string{"-s", serial}, args...)
	return runLogged(".", adbBin(), full...)
}

func adbOutput(serial string, args ...string) (string, error) {
	full := append([]string{"-s", serial}, args...)
	cmd := exec.Command(adbBin(), full...)
	b, err := cmd.CombinedOutput()
	return string(b), err
}

func setEmulatorGeo(serial string, lon, lat float64) {
	if !strings.HasPrefix(serial, "emulator-") {
		return
	}
	cmd := exec.Command(adbBin(), "-s", serial, "emu", "geo", "fix",
		fmt.Sprintf("%.4f", lon), fmt.Sprintf("%.4f", lat))
	_ = cmd.Run()
}

func warnIfMissingAndroidMapsKey(root string) {
	if strings.TrimSpace(os.Getenv("GOOGLE_MAPS_API_KEY")) != "" || strings.TrimSpace(os.Getenv("MAPS_API_KEY")) != "" {
		return
	}
	for _, rel := range []string{
		filepath.Join("android", "secrets.properties"),
		"secrets.properties",
		filepath.Join("env", "local.custom.env"),
		filepath.Join("env", "shared.custom.env"),
	} {
		raw, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			line = strings.TrimSpace(line)
			if strings.HasPrefix(line, "export ") {
				line = strings.TrimSpace(line[7:])
			}
			for _, key := range []string{"GOOGLE_MAPS_API_KEY=", "MAPS_API_KEY="} {
				if !strings.HasPrefix(line, key) {
					continue
				}
				val := strings.Trim(strings.TrimSpace(line[len(key):]), `"'`)
				if val == "" {
					continue
				}
				_ = os.Setenv("MAPS_API_KEY", val)
				return
			}
		}
	}
	output.Warn("Kein MAPS_API_KEY / GOOGLE_MAPS_API_KEY — Karten-Screenshots können leer bleiben")
}

type androidCaptureSpec struct {
	width   int
	height  int
	density int
	device  string
}

var androidCaptureSizes = []androidCaptureSpec{
	{1080, 2340, 0, androidStoreDeviceName},
	{1200, 1920, 240, androidTablet7DeviceName},
	{1600, 2560, 240, androidTablet10DeviceName},
}

func applyAndroidCaptureSpec(serial string, spec androidCaptureSpec) error {
	if err := runADB(serial, "shell", "wm", "size", fmt.Sprintf("%dx%d", spec.width, spec.height)); err != nil {
		return err
	}
	if spec.density > 0 {
		if err := runADB(serial, "shell", "wm", "density", fmt.Sprintf("%d", spec.density)); err != nil {
			return err
		}
	} else {
		_ = runADB(serial, "shell", "wm", "density", "reset")
	}
	time.Sleep(800 * time.Millisecond)
	dismissAndroidOverlays(serial)
	return nil
}

func captureAndroidLocale(serial, pkg, locDir string, spec androidCaptureSpec, lat, lng float64) error {
	if err := applyAndroidCaptureSpec(serial, spec); err != nil {
		return err
	}
	activity, err := resolveLauncherActivity(serial, pkg)
	if err != nil {
		activity = pkg + "/de.doppeltdigital.publictoilets.MainActivity"
	}
	_ = runADB(serial, "shell", "am", "force-stop", pkg)
	time.Sleep(400 * time.Millisecond)
	setEmulatorGeo(serial, lng, lat)
	if err := runADB(serial, "shell", "am", "start", "-S", "-W", "-n", activity,
		"--ez", "FASTLANE_SNAPSHOT", "true"); err != nil {
		return err
	}
	dismissAndroidOverlays(serial)
	if err := waitForAppFocus(serial, pkg, 20*time.Second); err != nil {
		return err
	}
	time.Sleep(10 * time.Second)
	shots := []struct {
		name string
		tab  int
		wait time.Duration
	}{
		{"01_map", 0, 6 * time.Second},
		{"02_list", 1, 2 * time.Second},
		{"03_settings", 3, 1500 * time.Millisecond},
	}
	for _, s := range shots {
		if s.tab != 0 {
			if err := tapAndroidTab(serial, pkg, s.tab); err != nil {
				output.Warn("tap tab %d: %v", s.tab, err)
			}
		}
		time.Sleep(s.wait)
		if err := waitForAppFocus(serial, pkg, 5*time.Second); err != nil {
			return err
		}
		if err := waitUntilShadeGone(serial, 4*time.Second); err != nil {
			output.Warn("%v", err)
		}
		dest := filepath.Join(locDir, spec.device+"-"+s.name+".png")
		remote := "/sdcard/ap-screenshot.png"
		if err := runADB(serial, "shell", "screencap", "-p", remote); err != nil {
			return err
		}
		if err := runADB(serial, "pull", remote, dest); err != nil {
			return err
		}
		output.Info("geschrieben %s", dest)
	}
	_ = runADB(serial, "shell", "am", "force-stop", pkg)
	return nil
}

func waitForAppFocus(serial, pkg string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	var last string
	nextDismiss := time.Time{}
	for time.Now().Before(deadline) {
		out, err := adbOutput(serial, "shell", "dumpsys window 2>/dev/null | grep mCurrentFocus")
		if err == nil {
			for _, line := range strings.Split(out, "\n") {
				if strings.Contains(line, "mCurrentFocus") {
					last = strings.TrimSpace(line)
					if strings.Contains(line, pkg) {
						if androidShadeVisible(serial) {
							dismissAndroidOverlays(serial)
							break
						}
						return nil
					}
					if (strings.Contains(line, "NotificationShade") || strings.Contains(line, "Keyguard")) &&
						time.Now().After(nextDismiss) {
						dismissAndroidOverlays(serial)
						nextDismiss = time.Now().Add(1200 * time.Millisecond)
					}
				}
			}
		}
		time.Sleep(400 * time.Millisecond)
	}
	return fmt.Errorf("App %s nicht im Vordergrund (%s)", pkg, last)
}

func waitUntilShadeGone(serial string, timeout time.Duration) error {
	deadline := time.Now().Add(timeout)
	for {
		if !androidShadeVisible(serial) {
			_ = runADB(serial, "shell", "cmd", "statusbar", "collapse")
			time.Sleep(200 * time.Millisecond)
			return nil
		}
		dismissAndroidOverlays(serial)
		if time.Now().After(deadline) {
			return fmt.Errorf("NotificationShade noch sichtbar")
		}
		time.Sleep(400 * time.Millisecond)
	}
}

func androidShadeVisible(serial string) bool {
	out, err := adbOutput(serial, "shell", `dumpsys window windows 2>/dev/null | grep -A 45 NotificationShade`)
	if err != nil {
		return false
	}
	return notificationShadeVisibleFromDump(out)
}

func notificationShadeVisibleFromDump(out string) bool {
	inShade := false
	for _, line := range strings.Split(out, "\n") {
		trim := strings.TrimSpace(line)
		if strings.Contains(line, "Window #") && strings.Contains(line, "NotificationShade") {
			inShade = true
			continue
		}
		if inShade && strings.Contains(line, "Window #") && !strings.Contains(line, "NotificationShade") {
			return false
		}
		if !inShade {
			continue
		}
		if strings.Contains(trim, "isVisible=true") {
			return true
		}
		if strings.Contains(trim, "isVisible=false") {
			return false
		}
	}
	return false
}

func dismissAndroidOverlays(serial string) {
	_ = runADB(serial, "shell", "cmd", "statusbar", "collapse")
	_ = runADB(serial, "shell", "wm", "dismiss-keyguard")
	if !androidShadeVisible(serial) {
		return
	}
	_ = runADB(serial, "shell", "input", "keyevent", "KEYCODE_BACK")
	// Close an expanded shade with a mid-screen swipe up. A swipe from the
	// bottom edge is the home gesture and leaves a translucent overlay.
	out, err := adbOutput(serial, "shell", "wm", "size")
	if err != nil {
		return
	}
	w, h, err := parseWMSize(out)
	if err != nil || w <= 0 || h <= 0 {
		return
	}
	_ = runADB(serial, "shell", "input", "swipe",
		fmt.Sprintf("%d", w/2), fmt.Sprintf("%d", h/2),
		fmt.Sprintf("%d", w/2), fmt.Sprintf("%d", h/10),
		"250")
	time.Sleep(300 * time.Millisecond)
}

func tapAndroidTab(serial, pkg string, index int) error {
	tag := map[int]string{1: "tab_list", 3: "tab_settings"}[index]
	if tag != "" {
		if err := tapTestTag(serial, pkg, tag); err == nil {
			return nil
		}
	}
	return tapBottomTab(serial, index, 4)
}

func tapBottomTab(serial string, index, count int) error {
	if count <= 0 {
		count = 4
	}
	out, err := adbOutput(serial, "shell", "wm", "size")
	if err != nil {
		return err
	}
	w, h, err := parseWMSize(out)
	if err != nil {
		return err
	}
	x := w * (index*2 + 1) / (count * 2)
	y := h - h/18
	return runADB(serial, "shell", "input", "tap", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y))
}

func parseWMSize(out string) (int, int, error) {
	var ow, oh, pw, ph int
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Override size:") {
			fmt.Sscanf(line, "Override size: %dx%d", &ow, &oh)
		}
		if strings.HasPrefix(line, "Physical size:") {
			fmt.Sscanf(line, "Physical size: %dx%d", &pw, &ph)
		}
	}
	if ow > 0 && oh > 0 {
		return ow, oh, nil
	}
	if pw > 0 && ph > 0 {
		return pw, ph, nil
	}
	return 0, 0, fmt.Errorf("wm size unlesbar: %q", strings.TrimSpace(out))
}

func resolveLauncherActivity(serial, pkg string) (string, error) {
	out, err := adbOutput(serial, "shell", "cmd", "package", "resolve-activity", "--brief", pkg)
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "/") && !strings.HasPrefix(line, "priority") {
			return line, nil
		}
	}
	return "", fmt.Errorf("Launcher-Activity für %s nicht gefunden", pkg)
}

func tapTestTag(serial, pkg, tag string) error {
	xml, err := adbDumpXML(serial)
	if err != nil {
		return err
	}
	for _, id := range []string{pkg + ":id/" + tag, tag} {
		if bounds := findBoundsForResource(xml, id); bounds != "" {
			x, y, err := boundsCenter(bounds)
			if err != nil {
				return err
			}
			return runADB(serial, "shell", "input", "tap", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y))
		}
	}
	return fmt.Errorf("testTag %s nicht in UI-Hierarchie", tag)
}

func tapByLabel(serial, tab string) error {
	labels := map[string][]string{
		"tab_map":      {"Karte", "Map"},
		"tab_list":     {"Liste", "List"},
		"tab_settings": {"Einstellungen", "Settings"},
	}
	xml, err := adbDumpXML(serial)
	if err != nil {
		return err
	}
	for _, label := range labels[tab] {
		if bounds := findBoundsForContentDesc(xml, label); bounds != "" {
			x, y, err := boundsCenter(bounds)
			if err != nil {
				return err
			}
			return runADB(serial, "shell", "input", "tap", fmt.Sprintf("%d", x), fmt.Sprintf("%d", y))
		}
	}
	return fmt.Errorf("kein Label für %s", tab)
}

func adbDumpXML(serial string) (string, error) {
	_ = runADB(serial, "shell", "uiautomator", "dump", "/sdcard/window_dump.xml")
	return adbOutput(serial, "shell", "cat", "/sdcard/window_dump.xml")
}

func findBoundsForResource(xml, id string) string {
	return attrBoundsNear(xml, `resource-id="`+id+`"`)
}

func findBoundsForContentDesc(xml, label string) string {
	if b := attrBoundsNear(xml, `content-desc="`+label+`"`); b != "" {
		return b
	}
	return attrBoundsNear(xml, `text="`+label+`"`)
}

func attrBoundsNear(xml, needle string) string {
	idx := strings.Index(xml, needle)
	if idx < 0 {
		return ""
	}
	start := idx
	for start > 0 && xml[start] != '<' {
		start--
	}
	end := strings.Index(xml[idx:], ">")
	if end < 0 {
		return ""
	}
	window := xml[start : idx+end]
	b := strings.Index(window, `bounds="`)
	if b < 0 {
		return ""
	}
	rest := window[b+8:]
	closeQuote := strings.Index(rest, `"`)
	if closeQuote < 0 {
		return ""
	}
	return rest[:closeQuote]
}

func boundsCenter(bounds string) (int, int, error) {
	var x1, y1, x2, y2 int
	n, err := fmt.Sscanf(bounds, "[%d,%d][%d,%d]", &x1, &y1, &x2, &y2)
	if err != nil || n != 4 {
		return 0, 0, fmt.Errorf("bounds %q", bounds)
	}
	return (x1 + x2) / 2, (y1 + y2) / 2, nil
}
