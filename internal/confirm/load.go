package confirm

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/config"
)

// Loaded is the cloned project mp confirm was started in.
type Loaded struct {
	ProjectRef string
	RepoRoot   string
	Repos      []Repo
}

type workspaceFile struct {
	Project struct {
		ID string `json:"id"`
	} `json:"project"`
	Categories []struct {
		Repositories []struct {
			RelativePath string `json:"relativePath"`
			TechStack    struct {
				ID string `json:"id"`
			} `json:"techStack"`
		} `json:"repositories"`
	} `json:"categories"`
}

// Load reads every repository of the cloned project, starting at start.
func Load(start string) (*Loaded, error) {
	start = strings.TrimSpace(start)
	if start == "" {
		return nil, fmt.Errorf("run mp confirm inside the cloned project")
	}
	if root, manifest, err := findWorkspace(start); err == nil {
		return loadWorkspace(root, manifest)
	}
	repoRoot, err := findRepo(start)
	if err != nil {
		return nil, fmt.Errorf("run mp confirm inside the cloned project")
	}
	repo, ref := readRepo(repoRoot, "")
	return &Loaded{ProjectRef: ref, RepoRoot: repoRoot, Repos: []Repo{repo}}, nil
}

func loadWorkspace(root string, manifest workspaceFile) (*Loaded, error) {
	loaded := &Loaded{ProjectRef: strings.TrimSpace(manifest.Project.ID)}
	for _, category := range manifest.Categories {
		for _, repository := range category.Repositories {
			rel := strings.TrimSpace(repository.RelativePath)
			if rel == "" || filepath.IsAbs(rel) || strings.Contains(rel, "..") {
				continue
			}
			repoRoot := filepath.Join(root, filepath.FromSlash(rel))
			info, err := os.Stat(repoRoot)
			if err != nil || !info.IsDir() {
				continue
			}
			repo, ref := readRepo(repoRoot, repository.TechStack.ID)
			if loaded.RepoRoot == "" {
				loaded.RepoRoot = repoRoot
			}
			if loaded.ProjectRef == "" && ref != "" {
				loaded.ProjectRef = ref
			}
			loaded.Repos = append(loaded.Repos, repo)
		}
	}
	if len(loaded.Repos) == 0 {
		return nil, fmt.Errorf("no cloned repositories were found under %s; finish mp init before confirming setup", root)
	}
	// Generated manifests list app, backend and package categories. The
	// GitOps checkout is a sibling outside those categories.
	gitops := filepath.Join(root, "gitops-configuration")
	if _, err := os.Stat(filepath.Join(gitops, ".sops.yaml")); err == nil {
		loaded.Repos = append(loaded.Repos, Repo{Root: gitops, NeedsSops: true})
	}
	return loaded, nil
}

func readRepo(repoRoot, techStack string) (Repo, string) {
	repo := Repo{Root: repoRoot, TechStack: strings.TrimSpace(techStack)}
	if _, err := os.Stat(filepath.Join(repoRoot, ".sops.yaml")); err == nil {
		repo.NeedsSops = true
	}
	var ref string
	if cfg, err := config.LoadRunLocal(repoRoot); err == nil && cfg != nil {
		if strings.TrimSpace(cfg.TechStack) != "" {
			repo.TechStack = cfg.TechStack
		}
		if cfg.Category == "gitops" {
			repo.NeedsSops = true
		}
		if cfg.Backend != nil {
			repo.NeedsDocker = cfg.Backend.NeedsDocker
		}
		if cfg.Mobile != nil {
			repo.HasIos = cfg.Mobile.HasIos
			repo.HasAndroid = cfg.Mobile.HasAndroid
		}
		if cfg.Expo != nil && cfg.Expo.HasAndroid {
			repo.HasAndroid = true
		}
		ref = strings.TrimSpace(cfg.ProjectID)
	}
	versions, err := bootstrap.ReadToolVersions(filepath.Join(repoRoot, ".tool-versions"))
	if err == nil {
		for _, version := range versions {
			repo.Versions = append(repo.Versions, Version{Plugin: version.Plugin, Version: version.Version})
		}
	}
	return repo, ref
}

func findWorkspace(start string) (string, workspaceFile, error) {
	dir := start
	for {
		for _, candidate := range []string{filepath.Join(dir, "local-configuration"), dir} {
			data, err := os.ReadFile(config.ProjectFile(candidate, "workspace.json"))
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return "", workspaceFile{}, err
			}
			var manifest workspaceFile
			if err := json.Unmarshal(data, &manifest); err != nil {
				return "", workspaceFile{}, err
			}
			root := candidate
			if filepath.Base(root) == "local-configuration" {
				root = filepath.Dir(root)
			}
			return root, manifest, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", workspaceFile{}, fmt.Errorf("workspace manifest not found")
}

func findRepo(start string) (string, error) {
	dir := start
	for i := 0; i < 8; i++ {
		if _, err := os.Stat(config.ProjectFile(dir, "run-local.json")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("repository not found")
}
