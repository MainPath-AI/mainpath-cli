package projectclone

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

var errGitlabHostMissing = fmt.Errorf("gitlab web origin is missing")

func LocalRepositoryRelativePath(repo apapi.ProjectCloneRepository) string {
	repoName := safePathSegment(repo.Name)
	if repoName == "" {
		return repo.Name
	}
	if !isPackageCloneRepository(repo) {
		return repoName
	}
	return filepath.ToSlash(filepath.Join(
		"packages",
		localPackageScope(repo),
		localPackageCategory(repo),
		repoName,
	))
}

func isPackageCloneRepository(repo apapi.ProjectCloneRepository) bool {
	if repo.ComponentType == "package" {
		return true
	}
	return strings.Contains(repo.GitlabPath, "/packages/")
}

func localPackageScope(repo apapi.ProjectCloneRepository) string {
	switch strings.ToLower(strings.TrimSpace(repo.ReadAccessScope)) {
	case "public", "open-source":
		return packageLocalScopeOpenSource
	case "system", "internal-share":
		return packageLocalScopeInternalShare
	case "organization", "organisation":
		return packageLocalScopeOrganization
	case "project":
		return packageLocalScopeProject
	}

	segments := gitlabPathSegments(repo.GitlabPath)
	if len(segments) > 0 {
		root := strings.ToLower(segments[0])
		if strings.HasPrefix(root, "open-source") {
			return packageLocalScopeOpenSource
		}
		if strings.HasPrefix(root, "internal-share") {
			return packageLocalScopeInternalShare
		}
	}
	return packageLocalScopeProject
}

func localPackageCategory(repo apapi.ProjectCloneRepository) string {
	if techStack := strings.TrimSpace(repo.TechStack); techStack != "" {
		if category, ok := packageTechStackCategoryPaths[techStack]; ok {
			return category
		}
		return safePathSegment(techStack)
	}

	segments := gitlabPathSegments(repo.GitlabPath)
	for i, segment := range segments {
		if segment == "packages" && i+1 < len(segments) {
			return safePathSegment(segments[i+1])
		}
	}
	return "misc"
}

func gitlabPathSegments(path string) []string {
	path = strings.TrimSpace(path)
	if path == "" {
		return nil
	}
	parts := strings.Split(strings.ReplaceAll(path, "\\", "/"), "/")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

func safePathSegment(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "\\", "-")
	value = strings.ReplaceAll(value, "/", "-")
	return value
}
