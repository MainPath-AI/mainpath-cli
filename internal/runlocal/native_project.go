package runlocal

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type iosProject struct {
	Dir       string
	Workspace string
	Project   string
	Scheme    string
}

type androidProject struct {
	Dir            string
	GradleModule   string
	ApplicationID  string
	Namespace      string
	LaunchActivity string
}

var (
	applicationIDPattern    = regexp.MustCompile(`(?m)applicationId\s*[= ]+\s*["']([^"']+)["']`)
	namespacePattern        = regexp.MustCompile(`(?m)namespace\s*[= ]+\s*['"]([^'"]+)['"]`)
	manifestActivityPattern = regexp.MustCompile(`(?s)<activity[^>]*android:name="([^"]+)"[^>]*>.*?<action android:name="android\.intent\.action\.MAIN".*?<category android:name="android\.intent\.category\.LAUNCHER"`)
)

func discoverIOSProject(repoRoot string) (iosProject, error) {
	workspace, project, dir, err := findXcodeProject(repoRoot)
	if err != nil {
		return iosProject{}, err
	}
	scheme := ""
	if workspace != "" {
		scheme = strings.TrimSuffix(filepath.Base(workspace), ".xcworkspace")
	} else {
		scheme = strings.TrimSuffix(filepath.Base(project), ".xcodeproj")
	}
	if scheme == "" {
		return iosProject{}, fmt.Errorf("could not determine Xcode scheme")
	}
	return iosProject{
		Dir:       dir,
		Workspace: workspace,
		Project:   project,
		Scheme:    scheme,
	}, nil
}

func findXcodeProject(repoRoot string) (workspace, project, dir string, err error) {
	searchRoots := []string{filepath.Join(repoRoot, "ios"), repoRoot}
	var workspaces, projects []string

	for _, root := range searchRoots {
		if _, statErr := os.Stat(root); statErr != nil {
			continue
		}
		_ = filepath.WalkDir(root, func(path string, d os.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			name := d.Name()
			if !strings.HasSuffix(name, ".xcworkspace") && !strings.HasSuffix(name, ".xcodeproj") {
				return nil
			}
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return nil
			}
			if strings.Count(rel, string(os.PathSeparator)) > 1 {
				return nil
			}
			if strings.HasSuffix(name, ".xcworkspace") && strings.Contains(path, ".xcodeproj"+string(os.PathSeparator)) {
				return nil
			}
			switch {
			case strings.HasSuffix(name, ".xcworkspace"):
				workspaces = append(workspaces, path)
			case strings.HasSuffix(name, ".xcodeproj"):
				projects = append(projects, path)
			}
			return nil
		})
	}

	if len(workspaces) > 0 {
		path := workspaces[0]
		return path, "", filepath.Dir(path), nil
	}
	if len(projects) > 0 {
		path := projects[0]
		return "", path, filepath.Dir(path), nil
	}
	return "", "", "", fmt.Errorf("no Xcode project found (expected ios/*.xcodeproj or ios/*.xcworkspace)")
}

func discoverAndroidProject(repoRoot string) (androidProject, error) {
	dir, err := findAndroidGradleDir(repoRoot)
	if err != nil {
		return androidProject{}, err
	}
	appID, err := readAndroidApplicationID(dir)
	if err != nil {
		return androidProject{}, err
	}
	activity, err := readAndroidLaunchActivity(dir)
	if err != nil {
		return androidProject{}, err
	}
	return androidProject{
		Dir:            dir,
		GradleModule:   ":app",
		ApplicationID:  appID,
		Namespace:      readAndroidNamespace(dir),
		LaunchActivity: activity,
	}, nil
}

func findAndroidGradleDir(repoRoot string) (string, error) {
	candidates := []string{
		filepath.Join(repoRoot, "android"),
		filepath.Join(repoRoot, "android", "android"),
		repoRoot,
	}
	for _, dir := range candidates {
		gradlew := gradleWrapperPath(dir)
		if _, err := os.Stat(gradlew); err == nil {
			return dir, nil
		}
	}
	return "", fmt.Errorf("no Gradle project found (expected android/gradlew)")
}

func gradleWrapperPath(dir string) string {
	name := "gradlew"
	if os.Getenv("OS") == "Windows_NT" {
		name = "gradlew.bat"
	}
	return filepath.Join(dir, name)
}

func readAndroidApplicationID(androidDir string) (string, error) {
	buildFiles := []string{
		filepath.Join(androidDir, "app", "build.gradle"),
		filepath.Join(androidDir, "app", "build.gradle.kts"),
	}
	for _, path := range buildFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		content := string(data)
		if m := applicationIDPattern.FindStringSubmatch(content); len(m) == 2 {
			return m[1], nil
		}
		if m := namespacePattern.FindStringSubmatch(content); len(m) == 2 {
			return m[1], nil
		}
	}
	return "", fmt.Errorf("could not read applicationId from app/build.gradle")
}

func readAndroidNamespace(androidDir string) string {
	buildFiles := []string{
		filepath.Join(androidDir, "app", "build.gradle"),
		filepath.Join(androidDir, "app", "build.gradle.kts"),
	}
	for _, path := range buildFiles {
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		if m := namespacePattern.FindStringSubmatch(string(data)); len(m) == 2 {
			return m[1]
		}
	}
	return ""
}

func readAndroidLaunchActivity(androidDir string) (string, error) {
	manifestPath := filepath.Join(androidDir, "app", "src", "main", "AndroidManifest.xml")
	data, err := os.ReadFile(manifestPath)
	if err != nil {
		return "", fmt.Errorf("read AndroidManifest.xml: %w", err)
	}
	content := string(data)
	if m := manifestActivityPattern.FindStringSubmatch(content); len(m) == 2 {
		return strings.TrimSpace(m[1]), nil
	}
	return "", fmt.Errorf("could not find launcher activity in AndroidManifest.xml")
}

func iosBuildProductSubdir(target string) string {
	if target == "ios-device" {
		return "Debug-iphoneos"
	}
	return "Debug-iphonesimulator"
}

func IsNativeMobileStack(techStack string) bool {
	switch techStack {
	case "native-ios", "native-android":
		return true
	default:
		return false
	}
}

func IsNativeAppStack(techStack string) bool {
	switch techStack {
	case "native-ios", "native-android", "native-macos", "native-windows":
		return true
	default:
		return false
	}
}

func nativeDefaultTarget(techStack string) string {
	switch techStack {
	case "native-ios":
		return "ios-simulator"
	case "native-android":
		return "android-emulator"
	case "native-macos":
		return "macos"
	case "native-windows":
		return "windows"
	default:
		return ""
	}
}

func nativeAllowedTargets(techStack string) []string {
	switch techStack {
	case "native-ios":
		return []string{"ios-simulator", "ios-device"}
	case "native-android":
		return []string{"android-emulator", "android-device"}
	case "native-macos":
		return []string{"macos"}
	case "native-windows":
		return []string{"windows"}
	default:
		return nil
	}
}
