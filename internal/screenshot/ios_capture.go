package screenshot

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func generateIOS(opts Options) error {
	fastlaneDir, err := findFastlaneDir(opts.Root)
	if err != nil {
		return err
	}
	fastlane, env, err := findFastlane()
	if err != nil {
		return err
	}
	devices, err := selectIOSDevices(opts.Devices)
	if err != nil {
		return err
	}
	proj, err := findXcodeproj(opts.Root)
	if err != nil {
		return err
	}
	// Commander treats repeated ARRAY flags as "last wins". Pass one
	// comma-separated --devices value. Languages default to the Snapfile.
	// Whitelabel raw shots share the store screenshots folder with Frameit
	// output — never let snapshot wipe *_framed.png.
	clearPrevious := "true"
	if opts.Variant != "" || len(opts.Devices) > 0 || len(opts.Languages) > 0 {
		clearPrevious = "false"
	}
	outDir := GoldensScreenshotsDir(opts)
	if opts.Variant != "" {
		if err := clearRawScreenshotTree(outDir); err != nil {
			return err
		}
	}
	args := []string{
		"snapshot",
		"--skip_open_summary", "true",
		"--clear_previous_screenshots", clearPrevious,
		"--stop_after_first_error", "false",
		"--output_directory", outDir,
		"--project", proj,
		"--devices", strings.Join(devices, ","),
	}
	if len(opts.Languages) > 0 {
		args = append(args, "--languages", strings.Join(opts.Languages, ","))
	}
	output.Info("iOS-Screenshots: %s %s", fastlane, strings.Join(args, " "))
	if err := runLoggedEnv(fastlaneDir, env, fastlane, args...); err != nil {
		return fmt.Errorf("fastlane snapshot: %w", err)
	}
	if err := NormalizeGoldensForFrameit(opts); err != nil {
		output.Warn("Frameit-Normalisierung: %v", err)
	}
	if err := requireCapturedShots(GoldensScreenshotsDir(opts), devices, opts.Languages); err != nil {
		return err
	}
	output.OK("Raw-Screenshots: %s", GoldensScreenshotsDir(opts))
	return nil
}

func requireCapturedShots(src string, devices, languages []string) error {
	if len(languages) == 0 {
		languages = []string{"de-DE", "en-US"}
	}
	var missing []string
	for _, lang := range languages {
		dir := ""
		for _, candidate := range []string{
			filepath.Join(src, localeHyphen(lang)),
			filepath.Join(src, localeUnderscore(lang)),
		} {
			if err := requireImages(candidate); err == nil {
				dir = candidate
				break
			}
		}
		if dir == "" {
			missing = append(missing, lang)
			continue
		}
		if err := requireDeviceShots(dir, devices); err != nil {
			missing = append(missing, err.Error())
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("unvollständige Screenshots: %s", strings.Join(missing, "; "))
	}
	return nil
}

func requireDeviceShots(dir string, devices []string) error {
	imgs, err := listImages(dir)
	if err != nil {
		return err
	}
	kinds := []ShotKind{ShotMap, ShotList, ShotSettings}
	var missing []string
	for _, device := range devices {
		needleDevice := strings.ToLower(device)
		for _, kind := range kinds {
			found := false
			for _, img := range imgs {
				base := strings.ToLower(filepath.Base(img))
				if strings.Contains(base, "_framed") {
					continue
				}
				if strings.Contains(base, needleDevice) && strings.Contains(base, string(kind)) {
					found = true
					break
				}
			}
			if !found {
				missing = append(missing, device+"-"+string(kind))
			}
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s", strings.Join(missing, ", "))
	}
	return nil
}

func findFastlaneDir(root string) (string, error) {
	for _, dir := range []string{
		filepath.Join(root, "ios"),
		root,
	} {
		if _, err := os.Stat(filepath.Join(dir, "fastlane", "Snapfile")); err == nil {
			return dir, nil
		}
	}
	for _, dir := range []string{
		filepath.Join(root, "ios", "fastlane"),
		filepath.Join(root, "fastlane"),
	} {
		if _, err := os.Stat(filepath.Join(dir, "Snapfile")); err == nil {
			return dir, nil
		}
	}
	return "", fmt.Errorf("kein Snapfile unter %s gefunden", root)
}

func findXcodeproj(root string) (string, error) {
	var found string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info == nil {
			return nil
		}
		if info.IsDir() && strings.HasSuffix(path, ".xcodeproj") && !strings.Contains(path, "Pods") {
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	if found == "" {
		return "", fmt.Errorf("keine .xcodeproj unter %s gefunden", root)
	}
	return found, nil
}

func findFastlane() (string, []string, error) {
	home, _ := os.UserHomeDir()
	rubyRoot := filepath.Join(home, ".asdf", "installs", "ruby", "3.2.8")
	path := os.Getenv("PATH")
	for _, extra := range []string{
		filepath.Join(rubyRoot, "bin"),
		"/opt/homebrew/bin",
		"/usr/local/bin",
	} {
		if extra != "" {
			path = extra + string(os.PathListSeparator) + path
		}
	}
	env := []string{"PATH=" + path, "ASDF_RUBY_VERSION=3.2.8"}
	if p := filepath.Join(rubyRoot, "bin", "fastlane"); fileExecutable(p) {
		return p, env, nil
	}
	if p, err := exec.LookPath("fastlane"); err == nil {
		return p, env, nil
	}
	for _, c := range []string{
		filepath.Join(home, ".gem", "ruby", "3.2.8", "bin", "fastlane"),
		"/opt/homebrew/bin/fastlane",
		"/usr/local/bin/fastlane",
	} {
		if fileExecutable(c) {
			return c, env, nil
		}
	}
	return "", env, fmt.Errorf("fastlane nicht gefunden — gem install fastlane")
}

func fileExecutable(path string) bool {
	st, err := os.Stat(path)
	return err == nil && !st.IsDir()
}

func selectIOSDevices(requested []string) ([]string, error) {
	if len(requested) > 0 {
		return requested, nil
	}
	available, err := listAvailableSimulators()
	if err != nil {
		return nil, err
	}
	classes := [][]string{
		{"iPhone 17 Pro Max", "iPhone 16 Pro Max", "iPhone 15 Pro Max"},
		{"iPhone 17 Pro", "iPhone 16 Pro", "iPhone 15 Pro"},
		{"iPad Pro 13-inch (M5)", "iPad Pro 13-inch (M4)", "iPad Pro 13-inch (M3)"},
	}
	var picked []string
	for _, prefs := range classes {
		if name := firstAvailable(prefs, available); name != "" {
			picked = append(picked, name)
		}
	}
	if len(picked) == 0 {
		return nil, fmt.Errorf("keine passenden iOS-Simulatoren (iPhone Pro Max / iPhone Pro / iPad 13\")")
	}
	return picked, nil
}

func listAvailableSimulators() (map[string]bool, error) {
	cmd := exec.Command("xcrun", "simctl", "list", "devices", "available", "-j")
	raw, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("xcrun simctl: %w", err)
	}
	var parsed struct {
		Devices map[string][]struct {
			Name string `json:"name"`
		} `json:"devices"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, list := range parsed.Devices {
		for _, d := range list {
			if d.Name != "" {
				out[d.Name] = true
			}
		}
	}
	return out, nil
}

func firstAvailable(prefs []string, available map[string]bool) string {
	for _, name := range prefs {
		if available[name] {
			return name
		}
	}
	return ""
}
