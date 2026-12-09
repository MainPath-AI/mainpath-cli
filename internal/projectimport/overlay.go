package projectimport

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

var skipDirNames = map[string]struct{}{
	".git": {}, "node_modules": {}, ".dart_tool": {}, ".next": {}, ".nuxt": {},
	".expo": {}, "dist": {}, "build": {}, "__pycache__": {}, ".gradle": {},
	"deriveddata": {}, "pods": {}, "vendor": {}, ".terraform": {}, "coverage": {},
	"xcuserdata": {},
}

type OverlayStats struct {
	Copied  int `json:"copied"`
	Skipped int `json:"skipped"`
}

// OverlayTree copies src onto dst. It never writes .git or platform-managed
// generated files (.gitlab-ci.yml, env/*.generated.env, run-local.json, …).
// Existing destination files that are protected stay untouched.
func OverlayTree(src, dst string) (OverlayStats, error) {
	var stats OverlayStats
	src = filepath.Clean(src)
	dst = filepath.Clean(dst)
	globs := protectedGlobs()

	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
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
		slash := filepath.ToSlash(rel)
		base := strings.ToLower(filepath.Base(rel))

		if d.IsDir() {
			if _, skip := skipDirNames[base]; skip {
				stats.Skipped++
				return fs.SkipDir
			}
			if IsProtectedRel(slash, true, globs) {
				stats.Skipped++
				return fs.SkipDir
			}
			target := filepath.Join(dst, rel)
			info, err := os.Lstat(target)
			if os.IsNotExist(err) {
				return os.Mkdir(target, 0o755)
			}
			if err != nil {
				return err
			}
			if !info.IsDir() {
				return fmt.Errorf("%s is not a destination directory", slash)
			}
			return nil
		}
		if IsProtectedRel(slash, false, globs) {
			stats.Skipped++
			return nil
		}
		target := filepath.Join(dst, rel)
		if d.Type()&os.ModeSymlink != 0 {
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			_ = os.Remove(target)
			if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
				return err
			}
			if err := os.Symlink(link, target); err != nil {
				return err
			}
			stats.Copied++
			return nil
		}
		if err := copyFile(path, target, dst); err != nil {
			return fmt.Errorf("%s: %w", slash, err)
		}
		stats.Copied++
		return nil
	})
	return stats, err
}

func IsProtectedRel(rel string, isDir bool, globs []string) bool {
	rel = strings.TrimPrefix(filepath.ToSlash(rel), "./")
	if rel == "" || rel == "." {
		return false
	}
	if globs == nil {
		globs = protectedGlobs()
	}
	for _, glob := range globs {
		matched, _ := doublestar.Match(glob, rel)
		if matched {
			return true
		}
		if isDir {
			prefix := strings.TrimSuffix(glob, "/**")
			if prefix != glob && (rel == prefix || strings.HasPrefix(rel, prefix+"/")) {
				return true
			}
		}
	}
	return false
}

func protectedGlobs() []string {
	seen := map[string]struct{}{}
	var out []string
	add := func(globs ...string) {
		for _, glob := range globs {
			if _, ok := seen[glob]; ok {
				continue
			}
			seen[glob] = struct{}{}
			out = append(out, glob)
		}
	}
	add(".git", ".git/**")
	add(config.DefaultProtectedGlobs("apps", "flutter")...)
	add(config.DefaultProtectedGlobs("apps", "react-native-expo")...)
	add(config.DefaultProtectedGlobs("backend", "nestjs")...)
	add(config.DefaultProtectedGlobs("homepages", "hugo")...)
	add(config.DefaultProtectedGlobs("packages", "go")...)
	add(config.DefaultProtectedGlobs("gitops", "gitops")...)
	return out
}

func copyFile(src, dst, root string) error {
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
	// A killed import leaves the destination intact. Put temporary files
	// outside the Git working tree so a retry never stages a partial file.
	tmpDir := filepath.Join(root, ".git")
	if info, statErr := os.Lstat(tmpDir); statErr != nil || !info.IsDir() {
		tmpDir = filepath.Dir(dst)
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("unsupported file: %s", src)
	}
	out, err := os.CreateTemp(tmpDir, ".mainpath-import-copy-")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	if _, err = io.Copy(out, in); err == nil {
		err = out.Chmod(info.Mode().Perm())
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(out.Name(), dst)
}
