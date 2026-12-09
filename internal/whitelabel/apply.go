package whitelabel

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

type ApplyLocalOptions struct {
	Root      string
	VariantID string
	TechStack string
	Workdir   string
}

func ApplyLocal(opts ApplyLocalOptions) error {
	if opts.Root == "" || opts.VariantID == "" {
		return fmt.Errorf("root and variant id are required")
	}
	workdir := opts.Workdir
	if workdir == "" {
		workdir = opts.Root
	}
	variantDir, err := ResolveVariantDir(opts.Root, opts.VariantID)
	if err != nil {
		return err
	}
	if err := CopyAppIcon(CopyAppIconOptions{
		Workdir:    workdir,
		VariantDir: variantDir,
		TechStack:  opts.TechStack,
	}); err != nil {
		return err
	}
	if _, err := SeedIcons(SeedIconsOptions{Workdir: workdir, VariantDir: variantDir}); err != nil {
		return err
	}
	return nil
}

func ResolveVariantDir(root, variantID string) (string, error) {
	for _, candidate := range []string{root, filepath.Join(root, "..", "local-configuration")} {
		for _, manifest := range config.ProjectFileCandidates(candidate, "variants", variantID, "variant.json") {
			if _, err := os.Stat(manifest); err == nil {
				return filepath.Dir(manifest), nil
			}
		}
	}
	return "", fmt.Errorf("variant directory not found for %s", variantID)
}

type CopyAppIconOptions struct {
	Workdir    string
	VariantDir string
	TechStack  string
}

func CopyAppIcon(opts CopyAppIconOptions) error {
	src := filepath.Join(opts.VariantDir, "app-icon.png")
	info, err := os.Stat(src)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if info.IsDir() {
		return nil
	}
	dests := appIconDestinations(opts.Workdir, opts.TechStack)
	for _, dest := range dests {
		if err := copyFile(src, dest); err != nil {
			return err
		}
	}
	return copyIntoAppIconSets(opts.Workdir, src)
}

func appIconDestinations(workdir, tech string) []string {
	switch tech {
	case "flutter", "react-native-expo":
		return []string{
			filepath.Join(workdir, "assets", "app-icon.png"),
			filepath.Join(workdir, "assets", "icon.png"),
		}
	case "nextjs", "astro":
		return []string{
			filepath.Join(workdir, "public", "app-icon.png"),
			filepath.Join(workdir, "public", "favicon.png"),
		}
	case "hugo":
		return []string{
			filepath.Join(workdir, "assets", "img", "app-icon.png"),
			filepath.Join(workdir, "static", "app-icon.png"),
		}
	case "native-android":
		return []string{
			filepath.Join(workdir, "android", "fastlane", "metadata", "app_icon.png"),
			filepath.Join(workdir, "android", "app", "src", "main", "assets", "app-icon.png"),
		}
	case "native-ios":
		return []string{
			filepath.Join(workdir, "ios", "fastlane", "metadata", "app_icon.png"),
		}
	case "nestjs", "fastapi", "laravel":
		return []string{filepath.Join(workdir, "public", "app-icon.png")}
	default:
		return nil
	}
}

func copyIntoAppIconSets(root, src string) error {
	return filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() || d.Name() != "AppIcon.appiconset" {
			return nil
		}
		dest := filepath.Join(path, "icon.png")
		if _, err := os.Stat(filepath.Join(path, "AppIcon.png")); err == nil {
			if _, err := os.Stat(filepath.Join(path, "icon.png")); err != nil {
				dest = filepath.Join(path, "AppIcon.png")
			}
		}
		return copyFile(src, dest)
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

func DetectNativeConfigPath(workdir string) string {
	var found string
	_ = filepath.WalkDir(workdir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		switch strings.ToLower(d.Name()) {
		case "opnvconfig.json", "cityconfig.json":
			// Filenames used by existing native apps; schema is inferred from them.
			found = path
			return filepath.SkipAll
		}
		return nil
	})
	return found
}
