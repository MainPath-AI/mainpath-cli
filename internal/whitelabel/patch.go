package whitelabel

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

func PatchIOSBundleIDs(workdir, bundleID string) error {
	if strings.TrimSpace(bundleID) == "" {
		return nil
	}
	return walkIOSPbxproj(workdir, func(_ string, lines []string) []string {
		indentRe := regexp.MustCompile(`^(\s*)`)
		for i, line := range lines {
			if !strings.Contains(line, "PRODUCT_BUNDLE_IDENTIFIER") {
				continue
			}
			indent := indentRe.FindString(line)
			lower := strings.ToLower(line)
			id := bundleID
			switch {
			case strings.Contains(lower, "uitest"):
				id = bundleID + ".uitests"
			case strings.Contains(lower, "test") && (strings.Contains(line, ".uitests") || strings.Contains(line, "UITest")):
				id = bundleID + ".uitests"
			case strings.Contains(line, ".tests"):
				id = bundleID + ".tests"
			}
			lines[i] = fmt.Sprintf("%sPRODUCT_BUNDLE_IDENTIFIER = \"%s\";\n", indent, id)
		}
		return lines
	})
}

func PatchIOSDisplayName(workdir, displayName string) error {
	if strings.TrimSpace(displayName) == "" {
		return nil
	}
	escaped := strings.ReplaceAll(displayName, `"`, `\"`)
	return walkIOSPbxproj(workdir, func(_ string, lines []string) []string {
		indentRe := regexp.MustCompile(`^(\s*)`)
		for i, line := range lines {
			if !strings.Contains(line, "INFOPLIST_KEY_CFBundleDisplayName") {
				continue
			}
			indent := indentRe.FindString(line)
			lines[i] = fmt.Sprintf("%sINFOPLIST_KEY_CFBundleDisplayName = \"%s\";\n", indent, escaped)
		}
		return lines
	})
}

func walkIOSPbxproj(workdir string, patch func(path string, lines []string) []string) error {
	root := filepath.Join(workdir, "ios")
	if _, err := os.Stat(root); err != nil {
		if os.IsNotExist(err) {
			root = workdir
		} else {
			return err
		}
	}
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".pbxproj") {
			return err
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := patch(path, strings.SplitAfter(string(raw), "\n"))
		return os.WriteFile(path, []byte(strings.Join(lines, "")), 0o644)
	})
}

func PatchAndroidIdentifiers(workdir, bundleID, displayName string) error {
	androidRoots := []string{filepath.Join(workdir, "android"), workdir}
	if bundleID != "" {
		appID := regexp.MustCompile(`applicationId\s+["'][^"']+["']`)
		for _, androidRoot := range androidRoots {
			gradlePath := filepath.Join(androidRoot, "app", "build.gradle")
			if raw, err := os.ReadFile(gradlePath); err == nil {
				text := appID.ReplaceAllString(string(raw), fmt.Sprintf("applicationId \"%s\"", bundleID))
				if err := os.WriteFile(gradlePath, []byte(text), 0o644); err != nil {
					return err
				}
			}
		}
	}
	if displayName == "" {
		return nil
	}
	escaped := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;").Replace(displayName)
	re := regexp.MustCompile(`<string name="app_name">.*?</string>`)
	for _, androidRoot := range androidRoots {
		stringsPath := filepath.Join(androidRoot, "app", "src", "main", "res", "values", "strings.xml")
		raw, err := os.ReadFile(stringsPath)
		if err != nil || !re.Match(raw) {
			continue
		}
		return os.WriteFile(stringsPath, []byte(re.ReplaceAllString(string(raw), `<string name="app_name">`+escaped+`</string>`)), 0o644)
	}
	return nil
}

func WriteBundleEnv(workdir, iosBundle, androidBundle, displayName string) error {
	body := fmt.Sprintf("export IOS_APP_IDENTIFIER=%q\nexport ANDROID_APP_IDENTIFIER=%q\nexport APP_DISPLAY_NAME=%q\n", iosBundle, androidBundle, displayName)
	return os.WriteFile(filepath.Join(workdir, "whitelabel-bundle-ids.env"), []byte(body), 0o644)
}
