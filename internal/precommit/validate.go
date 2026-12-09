package precommit

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"

	"github.com/MainPath-AI/mainpath-cli/internal/config"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/homepagecontent"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func Check(rctx *repo.Context) (int, error) {
	staged, err := stagedFiles(rctx.Root)
	if err != nil {
		return 2, err
	}

	missingLocks, err := findPackageJSONWithoutLockFile(rctx.Root)
	if err != nil {
		return 2, err
	}
	if len(missingLocks) > 0 {
		reportMissingPackageLockFiles(missingLocks)
		return 1, nil
	}

	if len(staged) == 0 {
		output.OK("No staged changes.")
		return 0, nil
	}

	if err := prepareStagedGitopsSecretsYAML(rctx.Root, staged); err != nil {
		if !errors.Is(err, errSopsRepairNotLoggedIn) {
			output.Error("%v", err)
		}
		return 1, nil
	}

	staged, err = stagedFiles(rctx.Root)
	if err != nil {
		return 2, err
	}

	protected, err := protectedGlobs(rctx)
	if err != nil {
		return 2, err
	}

	blocked := findProtectedFiles(staged, protected)
	blocked = excludeDecryptableGeneratedYAML(rctx.Root, blocked)
	if len(blocked) > 0 {
		reportBlockedFiles(blocked)
		return 1, nil
	}

	if homepagecontent.HasConfig(rctx.Root) && homepagecontent.ShouldValidateStaged(staged) {
		issues := homepagecontent.Validate(rctx.Root)
		if len(issues) > 0 {
			output.Error("Homepage-Content-Validierung fehlgeschlagen:")
			homepagecontent.ReportIssues(issues)
			return 1, nil
		}
	}

	output.OK("Pre-commit check passed (%d staged file(s)).", len(staged))
	return 0, nil
}

func protectedGlobs(rctx *repo.Context) ([]string, error) {
	globs := rctx.Config.Precommit.ProtectedGlobs
	if len(globs) == 0 {
		globs = config.DefaultProtectedGlobs(rctx.Config.Category, rctx.Config.TechStack)
	}
	globs = config.RewriteLegacyApplicationPlatformGlob(globs)
	if homepagecontent.HasConfig(rctx.Root) {
		globs = config.WithoutApplicationPlatformGlob(globs)
	}
	return append(append([]string{}, globs...), defaultGitOpsGlobs()...), nil
}

func findProtectedFiles(staged, globs []string) []string {
	var blocked []string
	for _, file := range staged {
		for _, glob := range globs {
			matched, _ := doublestar.Match(glob, file)
			if matched {
				blocked = append(blocked, file)
				break
			}
		}
	}
	return blocked
}

func reportBlockedFiles(files []string) {
	output.Error("The following files must not be edited:")
	for _, path := range files {
		fmt.Fprintf(os.Stderr, "  - %s\n", path)
	}
}

func findPackageJSONWithoutLockFile(repoRoot string) ([]string, error) {
	packageJSONFiles, err := trackedPackageJSONFiles(repoRoot)
	if err != nil {
		return nil, err
	}

	var missing []string
	for _, pkgFile := range packageJSONFiles {
		dir := filepath.Dir(pkgFile)
		lockFile := "package-lock.json"
		if dir != "." {
			lockFile = filepath.ToSlash(filepath.Join(dir, "package-lock.json"))
		}
		if _, err := os.Stat(filepath.Join(repoRoot, filepath.FromSlash(lockFile))); os.IsNotExist(err) {
			missing = append(missing, filepath.ToSlash(pkgFile))
		}
	}
	return missing, nil
}

func trackedPackageJSONFiles(repoRoot string) ([]string, error) {
	out, err := executil.RunCapture(repoRoot, "git", "ls-files")
	if err != nil {
		return nil, fmt.Errorf("git ls-files: %w", err)
	}

	var files []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "package.json" || strings.HasSuffix(line, "/package.json") {
			files = append(files, line)
		}
	}
	return files, nil
}

func reportMissingPackageLockFiles(packageJSONFiles []string) {
	output.Error("package-lock.json is required when package.json exists (needed for npm ci in CI):")
	for _, path := range packageJSONFiles {
		dir := filepath.Dir(path)
		lockPath := "package-lock.json"
		if dir != "." {
			lockPath = filepath.ToSlash(filepath.Join(dir, "package-lock.json"))
		}
		fmt.Fprintf(os.Stderr, "  - %s (missing %s)\n", path, lockPath)
	}
	fmt.Fprintln(os.Stderr, "Run npm install in the affected directory to generate package-lock.json.")
}

func stagedFiles(repoRoot string) ([]string, error) {
	out, err := executil.RunCapture(repoRoot, "git", "diff", "--cached", "--name-only", "--diff-filter=ACMR")
	if err != nil {
		return nil, fmt.Errorf("git diff --cached: %w", err)
	}
	var files []string
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			files = append(files, filepath.ToSlash(line))
		}
	}
	return files, nil
}

func defaultGitOpsGlobs() []string {
	return []string{
		"gitops-configuration/configurations/*/generated.yaml",
	}
}
