// Package backendcheck validates NestJS-style backend project layout.
// Used by `mp backend check` (replaces dd-tools backend check).
package backendcheck

import (
	"fmt"
	"os"
	"path/filepath"
)

type Issue struct {
	Path    string
	Message string
}

func ResolveRoot(cwd string) (string, error) {
	for _, key := range []string{"CI_PROJECT_DIR", "PROJECT_ROOT"} {
		if v := os.Getenv(key); v != "" {
			return filepath.Clean(v), nil
		}
	}
	if cwd == "" {
		var err error
		cwd, err = os.Getwd()
		if err != nil {
			return "", err
		}
	}
	return filepath.Clean(cwd), nil
}

func Check(root string) []Issue {
	var issues []Issue
	pkg := filepath.Join(root, "package.json")
	if _, err := os.Stat(pkg); err != nil {
		issues = append(issues, Issue{Path: "package.json", Message: "Datei fehlt"})
	}
	mainTS := filepath.Join(root, "src", "main.ts")
	if _, err := os.Stat(mainTS); err != nil {
		issues = append(issues, Issue{Path: "src/main.ts", Message: "Datei fehlt"})
	}
	return issues
}

func ReportIssues(issues []Issue) {
	for _, issue := range issues {
		fmt.Fprintf(os.Stderr, "  - %s: %s\n", issue.Path, issue.Message)
	}
}
