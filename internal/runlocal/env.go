package runlocal

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

var envNamePattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]*[a-z0-9])?$`)

// ValidateEnvName checks that --env is a non-empty stage slug (not "shared").
func ValidateEnvName(env string) error {
	env = strings.TrimSpace(env)
	if env == "" {
		return fmt.Errorf("env must not be empty")
	}
	if env == "shared" {
		return fmt.Errorf(`env "shared" is not a run stage; use local, dev, prod, or another stage slug`)
	}
	if !envNamePattern.MatchString(env) {
		return fmt.Errorf("invalid env %q (expected lowercase slug like local, dev, prod)", env)
	}
	return nil
}

// ResolveEnvFiles rewrites configured env file paths for the selected stage.
// Shared files stay unchanged; stage-specific prefixes (e.g. local) become env.
// When configured is empty, nil is returned.
func ResolveEnvFiles(env string, configured []string) ([]string, error) {
	if err := ValidateEnvName(env); err != nil {
		return nil, err
	}
	if len(configured) == 0 {
		return nil, nil
	}
	out := make([]string, 0, len(configured))
	for _, file := range configured {
		out = append(out, rewriteEnvFilePath(file, env))
	}
	return out, nil
}

func rewriteEnvFilePath(file, env string) string {
	dir := filepath.ToSlash(filepath.Dir(file))
	base := filepath.Base(file)
	if strings.HasPrefix(base, "shared.") {
		return filepath.ToSlash(file)
	}
	dot := strings.Index(base, ".")
	if dot < 0 {
		return filepath.ToSlash(file)
	}
	newBase := env + base[dot:]
	if dir == "." {
		return newBase
	}
	return dir + "/" + newBase
}
