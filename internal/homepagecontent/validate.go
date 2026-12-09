package homepagecontent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
)

type Issue struct {
	Path    string
	Message string
}

var stagedValidationGlobs = []string{
	".pages.yml",
	".application-platform/asset-metadata.json",
	".mainpath/asset-metadata.json",
	"data/**",
	"content/**",
}

func HasConfig(repoRoot string) bool {
	_, err := os.Stat(filepath.Join(repoRoot, ConfigPath))
	return err == nil
}

func Validate(repoRoot string) []Issue {
	if !HasConfig(repoRoot) {
		return []Issue{{
			Path:    ConfigPath,
			Message: "keine Homepage-Content-Konfiguration gefunden",
		}}
	}
	return ValidatePagesYml(repoRoot)
}

func ShouldValidateStaged(staged []string) bool {
	for _, file := range staged {
		for _, glob := range stagedValidationGlobs {
			matched, _ := doublestar.Match(glob, file)
			if matched {
				return true
			}
		}
	}
	return false
}

type assetMetadataEntry struct {
	Title string `json:"title"`
	Alt   string `json:"alt"`
}

func validateAssetsMetadataFile(repoRoot, relPath string) []Issue {
	fullPath := filepath.Join(repoRoot, relPath)
	data, err := os.ReadFile(fullPath)
	if err != nil {
		return []Issue{{Path: relPath, Message: fmt.Sprintf("lesen fehlgeschlagen: %v", err)}}
	}

	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return []Issue{{Path: relPath, Message: "ungültiges JSON"}}
	}

	var issues []Issue
	for assetPath, entryRaw := range raw {
		normalized := normalizeContentPath(assetPath)
		if normalized == "" {
			issues = append(issues, Issue{Path: relPath, Message: "ungültiger Asset-Pfad: " + assetPath})
			continue
		}
		var entry assetMetadataEntry
		if err := json.Unmarshal(entryRaw, &entry); err != nil {
			issues = append(issues, Issue{Path: relPath, Message: normalized + ": ungültiger Metadaten-Eintrag"})
		}
	}
	return issues
}

func normalizeContentPath(path string) string {
	trimmed := strings.TrimSpace(strings.TrimPrefix(path, "/"))
	if trimmed == "" || strings.Contains(trimmed, "..") {
		return ""
	}
	return trimmed
}

func fileExists(repoRoot, relPath string) bool {
	_, err := os.Stat(filepath.Join(repoRoot, relPath))
	return err == nil
}

func ReportIssues(issues []Issue) {
	for _, issue := range issues {
		fmt.Fprintf(os.Stderr, "  - %s: %s\n", issue.Path, issue.Message)
	}
}
