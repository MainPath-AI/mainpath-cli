package runlocal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
	"github.com/MainPath-AI/mainpath-cli/internal/whitelabel"
)

func applyNativeWhitelabel(rctx *repo.Context, variationID string) error {
	tech := rctx.Config.TechStack
	if !IsNativeMobileStack(tech) {
		return nil
	}

	variantDir, err := whitelabel.ResolveVariantDir(rctx.Root, variationID)
	if err != nil {
		return err
	}
	variantJSON := filepath.Join(variantDir, "variant.json")
	variant, err := whitelabel.LoadVariant(variantJSON)
	if err != nil {
		return err
	}

	generatedPath := config.ProjectFile(rctx.Root, "generated", "app.json")
	if err := writeGeneratedAppJSON(generatedPath, variantJSON); err != nil {
		return err
	}
	generatedRel, _ := filepath.Rel(rctx.Root, generatedPath)
	output.Info("Generated %s", generatedRel)

	workdir := nativeWhitelabelWorkdir(rctx.Root, variationID)
	output.Info("Native %s Whitelabel — workdir %s", tech, workdir)
	if err := copyNativeWorkdir(rctx.Root, workdir, tech); err != nil {
		return fmt.Errorf("copy native workdir: %w", err)
	}

	if err := applyGenericNativeVariant(workdir, variantDir, variant, tech); err != nil {
		return err
	}

	rctx.Root = workdir
	merged := variant.Merged()
	if tech == "native-ios" {
		if id := whitelabel.StringField(merged, "ios_bundle_id"); id != "" {
			output.Info("iOS Bundle-ID: %s", id)
		}
	}
	if tech == "native-android" {
		if id := whitelabel.StringField(merged, "android_bundle_id"); id != "" {
			output.Info("Android applicationId: %s", id)
		}
	}
	output.Info("Native Whitelabel-Variation %s angewendet.", variationID)
	return nil
}

func applyGenericNativeVariant(workdir, variantDir string, variant whitelabel.Variant, tech string) error {
	merged := variant.Merged()
	displayName := whitelabel.StringField(merged, "displayName", "display_name")
	if displayName == "" {
		displayName = whitelabel.StringField(variant.SystemProperties, "name")
	}

	generatedPath := config.ProjectFile(workdir, "generated", "app.json")
	if err := writeGeneratedAppJSON(generatedPath, filepath.Join(variantDir, "variant.json")); err != nil {
		return err
	}
	if err := copyGeneratedAppJSONIntoNativeResources(workdir, generatedPath, tech); err != nil {
		return err
	}
	if err := copyVariantAssets(workdir, variantDir, tech); err != nil {
		return err
	}

	switch tech {
	case "native-ios":
		if err := whitelabel.PatchIOSBundleIDs(workdir, whitelabel.StringField(merged, "ios_bundle_id")); err != nil {
			return err
		}
		return whitelabel.PatchIOSDisplayName(workdir, displayName)
	case "native-android":
		if err := whitelabel.PatchAndroidIdentifiers(workdir, whitelabel.StringField(merged, "android_bundle_id"), displayName); err != nil {
			return err
		}
		_, err := whitelabel.SeedIcons(whitelabel.SeedIconsOptions{Workdir: workdir, VariantDir: variantDir})
		return err
	default:
		return nil
	}
}

func writeGeneratedAppJSON(dest, variantJSON string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	return copyFile(variantJSON, dest)
}

func copyGeneratedAppJSONIntoNativeResources(workdir, generatedPath, tech string) error {
	for _, dest := range nativeAppJSONDestinations(workdir, tech) {
		if dest == generatedPath {
			continue
		}
		if err := copyFile(generatedPath, dest); err != nil {
			return err
		}
	}
	return nil
}

func nativeAppJSONDestinations(workdir, tech string) []string {
	dests := []string{config.ProjectFile(workdir, "generated", "app.json")}
	switch tech {
	case "native-android":
		if dir, err := findAndroidGradleDir(workdir); err == nil {
			dests = append(dests, filepath.Join(dir, "app", "src", "main", "assets", "app.json"))
		}
	default:
		if project, err := discoverIOSProject(workdir); err == nil && project.Scheme != "" {
			// Xcode synchronized root groups flatten equally named files to the
			// same bundle path — copy app.json once, next to the app sources.
			dests = append(dests, filepath.Join(project.Dir, project.Scheme, "app.json"))
		}
	}
	return dests
}

func copyVariantAssets(workdir, variantDir, tech string) error {
	src := filepath.Join(variantDir, "assets")
	if !dirExists(src) {
		return nil
	}
	var dests []string
	switch tech {
	case "native-android":
		if dir, err := findAndroidGradleDir(workdir); err == nil {
			dests = append(dests, filepath.Join(dir, "app", "src", "main", "assets"))
		}
	default:
		if project, err := discoverIOSProject(workdir); err == nil && project.Scheme != "" {
			dests = append(dests, filepath.Join(project.Dir, project.Scheme, "assets"))
		}
	}
	for _, dest := range dests {
		if err := copyTree(src, dest, nil); err != nil {
			return err
		}
	}
	return nil
}

func nativeWhitelabelWorkdir(root, variationID string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(os.TempDir(), "ap-native-whitelabel", hex.EncodeToString(sum[:8]), variationID)
}

func copyNativeWorkdir(src, dst, techStack string) error {
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	excludes := nativeCopyExcludes(techStack)
	if rsync, err := exec.LookPath("rsync"); err == nil {
		args := []string{"-a", "--delete"}
		for _, exclude := range excludes {
			args = append(args, "--exclude", exclude)
		}
		args = append(args, filepath.Clean(src)+string(os.PathSeparator), filepath.Clean(dst)+string(os.PathSeparator))
		cmd := exec.Command(rsync, args...)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("rsync: %w (%s)", err, strings.TrimSpace(string(out)))
		}
		return nil
	}
	return copyTree(src, dst, nativeCopySkipFunc(excludes))
}

func nativeCopyExcludes(techStack string) []string {
	excludes := []string{
		".git",
		".git/**",
		".pipeline-lib",
		".pipeline-lib/**",
		"generated-*",
		".application-platform/variants",
		".application-platform/variants/**",
		".mainpath/variants",
		".mainpath/variants/**",
	}
	if techStack == "native-ios" {
		excludes = append(excludes,
			"ios/builds", "ios/builds/**",
			"ios/DerivedData", "ios/DerivedData/**",
			"ios/Pods", "ios/Pods/**",
		)
	}
	if techStack == "native-android" {
		excludes = append(excludes,
			"android/.gradle", "android/.gradle/**",
			"android/build", "android/build/**",
			"android/app/build", "android/app/build/**",
		)
	}
	return excludes
}

func nativeCopySkipFunc(excludes []string) func(rel string, isDir bool) bool {
	return func(rel string, _ bool) bool {
		rel = filepath.ToSlash(rel)
		base := filepath.Base(rel)
		if strings.HasPrefix(base, "generated-") {
			return true
		}
		for _, exclude := range excludes {
			pattern := strings.TrimSuffix(filepath.ToSlash(exclude), "/**")
			if rel == pattern || strings.HasPrefix(rel, pattern+"/") {
				return true
			}
		}
		return false
	}
}

func copyTree(src, dst string, skip func(rel string, isDir bool) bool) error {
	src = filepath.Clean(src)
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return os.MkdirAll(dst, 0o755)
		}
		if skip != nil && skip(rel, d.IsDir()) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if d.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			_ = os.Remove(target)
			return os.Symlink(link, target)
		}
		return copyFile(path, target)
	})
}

func copyFile(src, dst string) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode())
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
