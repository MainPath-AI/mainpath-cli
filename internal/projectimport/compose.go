package projectimport

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
	"github.com/MainPath-AI/mainpath-cli/internal/stackdetect"
)

const (
	maxNameLen = 32
	maxSlugLen = 32
)

type Mapping struct {
	Path           string `json:"path"`
	Name           string `json:"name,omitempty"`
	RepositoryName string `json:"repositoryName,omitempty"`
	Type           string `json:"type,omitempty"`
	TechStack      string `json:"techStack,omitempty"`
}

type PlannedRepo struct {
	stackdetect.Repo
	RepositoryName string
	Create         apapi.ProjectRepository
}

func boolPtr(v bool) *bool { return &v }

func strPtr(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func Slugify(value string, max int) string {
	value = strings.ToLower(strings.TrimSpace(value))
	replacer := strings.NewReplacer("ä", "ae", "ö", "oe", "ü", "ue", "ß", "ss")
	value = replacer.Replace(value)
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			lastDash = false
		default:
			if !lastDash && b.Len() > 0 {
				b.WriteByte('-')
				lastDash = true
			}
		}
	}
	out := strings.Trim(b.String(), "-")
	if max > 0 && len(out) > max {
		out = strings.Trim(out[:max], "-")
	}
	if out == "" {
		return "project"
	}
	return out
}

func ResolveRepos(root string, mappings []Mapping) ([]stackdetect.Repo, error) {
	root, err := canonicalPath(root)
	if err != nil {
		return nil, err
	}
	if len(mappings) == 0 {
		return stackdetect.Detect(root)
	}
	var repos []stackdetect.Repo
	for i, mapping := range mappings {
		rel := strings.TrimSpace(mapping.Path)
		dir := root
		if rel != "" && rel != "." {
			dir = filepath.Join(root, filepath.FromSlash(rel))
		}
		resolved, err := canonicalPath(dir)
		if err != nil || !inside(root, resolved) {
			return nil, fmt.Errorf("repository mapping %q must be inside the source directory", mapping.Path)
		}
		dir = resolved
		if _, err := os.Stat(dir); err != nil {
			return nil, fmt.Errorf("repository mapping path %q: %w", mapping.Path, err)
		}
		repo, ok := stackdetect.DetectOne(dir, root)
		if mapping.Type != "" || mapping.TechStack != "" {
			if mapping.Type != "" {
				repo.Type = mapping.Type
			}
			if mapping.TechStack != "" {
				repo.TechStack = mapping.TechStack
			}
			repo.Path = dir
			if repo.RelPath == "" {
				repo.RelPath = relPathOrDot(root, dir)
			}
			ok = stackdetect.IsAllowed(repo.Type, repo.TechStack)
		}
		if !ok {
			label := rel
			if label == "" {
				label = dir
			}
			return nil, stackdetect.UnsupportedError([]string{label})
		}
		if strings.TrimSpace(mapping.Name) != "" {
			repo.Name = truncateName(strings.TrimSpace(mapping.Name))
		}
		if repo.Name == "" {
			repo.Name = truncateName(fmt.Sprintf("Component %d", i+1))
		}
		repos = append(repos, repo)
	}
	return repos, nil
}

func Compose(name, slug, description string, repos []stackdetect.Repo) (apapi.ProjectCreateRequest, []PlannedRepo, error) {
	if strings.TrimSpace(name) == "" {
		return apapi.ProjectCreateRequest{}, nil, fmt.Errorf("project name is required")
	}
	name = truncateName(strings.TrimSpace(name))
	if slug == "" {
		slug = Slugify(name, maxSlugLen)
	} else {
		slug = Slugify(slug, maxSlugLen)
	}

	hosting := "none"
	deployment := "standard"
	usedNames := map[string]int{}
	var planned []PlannedRepo
	var createRepos []apapi.ProjectRepository
	backendCount := 0

	for _, repo := range repos {
		if !stackdetect.IsAllowed(repo.Type, repo.TechStack) {
			return apapi.ProjectCreateRequest{}, nil, stackdetect.UnsupportedError([]string{repo.RelPath})
		}
		if repo.Type == stackdetect.TypeBackend {
			backendCount++
			if backendCount > 1 {
				return apapi.ProjectCreateRequest{}, nil, fmt.Errorf("the platform supports one backend repository per project")
			}
		}
		display := truncateName(repo.Name)
		if display == "" {
			display = truncateName(repo.TechStack)
		}
		repoName := repositoryNameFor(repo, usedNames)
		item := apapi.ProjectRepository{
			Type:           repo.Type,
			TechStack:      repo.TechStack,
			Name:           display,
			RepositoryName: repoName,
		}
		applyStackDefaults(&item)
		createRepos = append(createRepos, item)
		planned = append(planned, PlannedRepo{
			Repo:           repo,
			RepositoryName: repoName,
			Create:         item,
		})
	}
	if len(createRepos) == 0 {
		return apapi.ProjectCreateRequest{}, nil, stackdetect.UnsupportedError(nil)
	}

	req := apapi.ProjectCreateRequest{
		Name:           name,
		Slug:           strPtr(slug),
		Description:    strPtr(description),
		HostingMode:    &hosting,
		DeploymentMode: &deployment,
		Repositories:   createRepos,
	}
	return req, planned, nil
}

func CloneRelativePath(planned PlannedRepo) string {
	scope := planned.Create.ReadAccessScope
	if scope == "" && planned.Type == stackdetect.TypePackage {
		scope = "organization"
	}
	return projectclone.LocalRepositoryRelativePath(apapi.ProjectCloneRepository{
		Name:            planned.RepositoryName,
		ComponentType:   planned.Type,
		TechStack:       planned.TechStack,
		ReadAccessScope: scope,
	})
}

func repositoryNameFor(repo stackdetect.Repo, used map[string]int) string {
	if repo.Type == stackdetect.TypeBackend {
		return "backend"
	}
	base := Slugify(filepath.Base(repo.RelPath), maxSlugLen)
	if repo.RelPath == "" || repo.RelPath == "." {
		base = Slugify(repo.TechStack, maxSlugLen)
	}
	if base == "project" {
		base = Slugify(repo.TechStack, maxSlugLen)
	}
	return uniqueSlug(base, used)
}

func uniqueSlug(base string, used map[string]int) string {
	candidate := base
	for i := 2; ; i++ {
		if used[candidate] == 0 {
			used[candidate] = 1
			return candidate
		}
		suffix := fmt.Sprintf("-%d", i)
		keep := maxSlugLen - len(suffix)
		trimmed := base
		if keep > 0 && len(trimmed) > keep {
			trimmed = strings.Trim(trimmed[:keep], "-")
		}
		candidate = trimmed + suffix
	}
}

func applyStackDefaults(item *apapi.ProjectRepository) {
	switch item.Type {
	case stackdetect.TypeApp:
		item.ConfigurationID = item.RepositoryName
		switch item.TechStack {
		case "native-ios":
			item.IOSEnabled = boolPtr(true)
		case "native-android":
			item.AndroidEnabled = boolPtr(true)
		case "native-macos":
			item.MacosEnabled = boolPtr(true)
		case "native-windows":
			item.WindowsEnabled = boolPtr(true)
		case "nextjs":
			item.WebEnabled = boolPtr(true)
		default:
			item.WebEnabled = boolPtr(true)
			item.IOSEnabled = boolPtr(true)
			item.AndroidEnabled = boolPtr(true)
		}
	case stackdetect.TypeHomepage:
		item.ConfigurationID = item.RepositoryName
		item.RedirectDomains = []string{}
	case stackdetect.TypeBackend:
		item.HasDatabase = boolPtr(false)
		item.SMTPEnabled = boolPtr(false)
	case stackdetect.TypePackage:
		item.ReadAccessScope = "organization"
	}
}

func truncateName(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return name
	}
	runes := []rune(name)
	if len(runes) > maxNameLen {
		name = strings.TrimSpace(string(runes[:maxNameLen]))
	}
	return strings.TrimRightFunc(name, unicode.IsSpace)
}

func relPathOrDot(root, dir string) string {
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		return filepath.Base(dir)
	}
	rel = filepath.ToSlash(rel)
	if rel == "" {
		return "."
	}
	return rel
}
