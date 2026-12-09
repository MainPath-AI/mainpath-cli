package homepagecontent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type pagesYmlDocument struct {
	Settings   pagesYmlSettings             `yaml:"settings"`
	Media      []pagesYmlMedia              `yaml:"media"`
	Components map[string]pagesYmlComponent `yaml:"components"`
	Content    []pagesYmlContentEntry       `yaml:"content"`
}

type pagesYmlSettings struct {
	Content  pagesYmlContentSettings  `yaml:"content"`
	Commit   pagesYmlCommitSettings   `yaml:"commit"`
	Platform pagesYmlPlatformSettings `yaml:"platform"`
}

type pagesYmlContentSettings struct {
	Merge bool `yaml:"merge"`
}

type pagesYmlCommitSettings struct {
	Identity  string            `yaml:"identity"`
	Templates map[string]string `yaml:"templates"`
}

type pagesYmlPlatformSettings struct {
	Version       int    `yaml:"version"`
	AssetMetadata string `yaml:"assetMetadata"`
}

type pagesYmlMedia struct {
	Name       string   `yaml:"name"`
	Label      string   `yaml:"label"`
	Input      string   `yaml:"input"`
	Output     string   `yaml:"output"`
	Extensions []string `yaml:"extensions"`
}

type pagesYmlComponent struct {
	Type    string          `yaml:"type"`
	Label   string          `yaml:"label,omitempty"`
	Fields  []pagesYmlField `yaml:"fields,omitempty"`
	Options map[string]any  `yaml:"options,omitempty"`
}

type pagesYmlContentEntry struct {
	Name        string                 `yaml:"name"`
	Label       string                 `yaml:"label,omitempty"`
	Description string                 `yaml:"description,omitempty"`
	Type        string                 `yaml:"type"`
	Path        string                 `yaml:"path,omitempty"`
	Format      string                 `yaml:"format,omitempty"`
	List        any                    `yaml:"list,omitempty"`
	Filename    string                 `yaml:"filename,omitempty"`
	Fields      []pagesYmlField        `yaml:"fields,omitempty"`
	Items       []pagesYmlContentEntry `yaml:"items,omitempty"`
	View        map[string]any         `yaml:"view,omitempty"`
	Operations  map[string]bool        `yaml:"operations,omitempty"`
	Options     map[string]any         `yaml:"options,omitempty"`
}

type pagesYmlField struct {
	Name      string          `yaml:"name"`
	Label     any             `yaml:"label,omitempty"`
	Type      string          `yaml:"type,omitempty"`
	Component string          `yaml:"component,omitempty"`
	Required  bool            `yaml:"required,omitempty"`
	List      any             `yaml:"list,omitempty"`
	Fields    []pagesYmlField `yaml:"fields,omitempty"`
	Options   map[string]any  `yaml:"options,omitempty"`
	Pattern   any             `yaml:"pattern,omitempty"`
}

func LoadPagesYml(repoRoot string) (*pagesYmlDocument, error) {
	data, err := os.ReadFile(filepath.Join(repoRoot, ConfigPath))
	if err != nil {
		return nil, fmt.Errorf("lesen von %s fehlgeschlagen: %w", ConfigPath, err)
	}
	var doc pagesYmlDocument
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s ungültig: %w", ConfigPath, err)
	}
	return &doc, nil
}

func ValidatePagesYml(repoRoot string) []Issue {
	doc, err := LoadPagesYml(repoRoot)
	if err != nil {
		return []Issue{{Path: ConfigPath, Message: err.Error()}}
	}

	var issues []Issue
	if doc.Settings.Platform.Version != Version {
		issues = append(issues, Issue{
			Path:    ConfigPath,
			Message: fmt.Sprintf("settings.platform.version muss %d sein", Version),
		})
	}

	mediaNames := make(map[string]struct{})
	for i, entry := range doc.Media {
		prefix := fmt.Sprintf("media[%d]", i)
		if strings.TrimSpace(entry.Name) == "" {
			issues = append(issues, Issue{Path: ConfigPath, Message: prefix + ": name fehlt"})
		} else {
			mediaNames[entry.Name] = struct{}{}
		}
		if normalizeContentPath(entry.Input) == "" {
			issues = append(issues, Issue{Path: ConfigPath, Message: prefix + ": input fehlt oder ungültig"})
		}
	}

	contentNames := make(map[string]struct{})
	issues = append(issues, validateContentEntries(doc, doc.Content, "content", contentNames, mediaNames)...)

	if doc.Settings.Platform.AssetMetadata != "" {
		metaPath := normalizeContentPath(doc.Settings.Platform.AssetMetadata)
		if metaPath == "" {
			issues = append(issues, Issue{Path: ConfigPath, Message: "settings.platform.assetMetadata ungültig"})
		} else if fileExists(repoRoot, metaPath) {
			issues = append(issues, validateAssetsMetadataFile(repoRoot, metaPath)...)
		}
	}

	return issues
}

func validateContentEntries(
	doc *pagesYmlDocument,
	entries []pagesYmlContentEntry,
	prefix string,
	seen map[string]struct{},
	mediaNames map[string]struct{},
) []Issue {
	var issues []Issue
	for i, entry := range entries {
		entryPrefix := fmt.Sprintf("%s[%d]", prefix, i)
		name := strings.TrimSpace(entry.Name)
		if name == "" {
			issues = append(issues, Issue{Path: ConfigPath, Message: entryPrefix + ": name fehlt"})
			continue
		}
		if _, exists := seen[name]; exists {
			issues = append(issues, Issue{Path: ConfigPath, Message: entryPrefix + ": doppelter name " + name})
		} else {
			seen[name] = struct{}{}
		}

		switch entry.Type {
		case "group":
			if len(entry.Items) == 0 {
				issues = append(issues, Issue{Path: ConfigPath, Message: entryPrefix + ": items darf nicht leer sein"})
			}
			issues = append(issues, validateContentEntries(doc, entry.Items, entryPrefix+".items", seen, mediaNames)...)
		case "file":
			issues = append(issues, validateFileEntry(doc, entryPrefix, entry, mediaNames)...)
		case "collection":
			issues = append(issues, validateCollectionEntry(entryPrefix, entry)...)
		default:
			issues = append(issues, Issue{Path: ConfigPath, Message: entryPrefix + ": type ungültig"})
		}
	}
	return issues
}

func validateFileEntry(doc *pagesYmlDocument, prefix string, entry pagesYmlContentEntry, mediaNames map[string]struct{}) []Issue {
	var issues []Issue
	if normalizeContentPath(entry.Path) == "" {
		issues = append(issues, Issue{Path: ConfigPath, Message: prefix + ": path fehlt oder ungültig"})
	}
	if entry.List == true || entry.List == "true" {
		if len(entry.Fields) == 0 {
			issues = append(issues, Issue{Path: ConfigPath, Message: prefix + ": fields fehlt bei list: true"})
		}
	}
	issues = append(issues, validateFields(doc, prefix+".fields", entry.Fields, mediaNames)...)
	return issues
}

func validateCollectionEntry(prefix string, entry pagesYmlContentEntry) []Issue {
	var issues []Issue
	if normalizeContentPath(entry.Path) == "" {
		issues = append(issues, Issue{Path: ConfigPath, Message: prefix + ": path fehlt oder ungültig"})
	}
	if len(entry.Fields) == 0 {
		issues = append(issues, Issue{Path: ConfigPath, Message: prefix + ": fields fehlt"})
	}
	return issues
}

func validateFields(doc *pagesYmlDocument, prefix string, fields []pagesYmlField, mediaNames map[string]struct{}) []Issue {
	var issues []Issue
	for i, field := range fields {
		fieldPrefix := fmt.Sprintf("%s[%d]", prefix, i)
		name := strings.TrimSpace(field.Name)
		if name == "" {
			issues = append(issues, Issue{Path: ConfigPath, Message: fieldPrefix + ": name fehlt"})
			continue
		}
		if field.Component != "" {
			if _, ok := doc.Components[field.Component]; !ok {
				issues = append(issues, Issue{Path: ConfigPath, Message: fieldPrefix + ": unbekannte component " + field.Component})
			}
			continue
		}
		if field.Type == "" {
			issues = append(issues, Issue{Path: ConfigPath, Message: fieldPrefix + ": type fehlt"})
			continue
		}
		if field.Type == "object" {
			issues = append(issues, validateFields(doc, fieldPrefix+".fields", field.Fields, mediaNames)...)
		}
		if field.Type == "image" || field.Type == "file" {
			if platform, ok := field.Options["platform"].(map[string]any); ok {
				if mediaName, ok := platform["assetFolder"].(string); ok && mediaName != "" {
					if _, exists := mediaNames[mediaName]; !exists {
						issues = append(issues, Issue{Path: ConfigPath, Message: fieldPrefix + ": unbekannte media-Quelle " + mediaName})
					}
				}
			}
		}
	}
	return issues
}
