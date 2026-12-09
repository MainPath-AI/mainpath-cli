package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

const RunLocalFile = ".application-platform/run-local.json"

type RunLocal struct {
	Version     int    `json:"version"`
	ProjectID   string `json:"projectId"`
	RepoID      string `json:"repoId"`
	DisplayName string `json:"displayName"`
	Category    string `json:"category"`
	TechStack   string `json:"techStack"`
	Ports       Ports  `json:"ports"`
	Whitelabel  struct {
		Enabled    bool `json:"enabled"`
		PerVariant bool `json:"perVariant"`
	} `json:"whitelabel"`
	Mobile    *MobileConfig   `json:"mobile,omitempty"`
	Backend   *BackendConfig  `json:"backend,omitempty"`
	EnvFiles  []string        `json:"envFiles,omitempty"`
	Precommit PrecommitConfig `json:"precommit"`
	Expo      *ExpoConfig     `json:"expo,omitempty"`
	LocalRun  *LocalRunConfig `json:"localRun,omitempty"`
}

// LocalRunConfig tells the CLI this repository has no dev server.
type LocalRunConfig struct {
	Mode    string `json:"mode"`
	Message string `json:"message"`
}

type Ports struct {
	Web         int `json:"web,omitempty"`
	AppPortBase int `json:"appPortBase,omitempty"`
	Stride      int `json:"stride,omitempty"`
	MobileSlots int `json:"mobileSlots,omitempty"`
	BackendAPI  int `json:"backendApi,omitempty"`
	Homepage    int `json:"homepage,omitempty"`
}

type MobileConfig struct {
	DefaultTarget string   `json:"defaultTarget"`
	Targets       []string `json:"targets"`
	HasIos        bool     `json:"hasIos"`
	HasAndroid    bool     `json:"hasAndroid"`
	HasMacOS      bool     `json:"hasMacos,omitempty"`
	HasWindows    bool     `json:"hasWindows,omitempty"`
	HasLinux      bool     `json:"hasLinux,omitempty"`
	HasWeb        bool     `json:"hasWeb,omitempty"`
}

type BackendConfig struct {
	ProjectName string `json:"projectName"`
	NeedsDocker bool   `json:"needsDocker"`
}

type ExpoConfig struct {
	FirebaseEnabled bool `json:"firebaseEnabled"`
	HasIos          bool `json:"hasIos"`
	HasAndroid      bool `json:"hasAndroid"`
	HasWeb          bool `json:"hasWeb"`
}

type PrecommitConfig struct {
	ProtectedGlobs []string `json:"protectedGlobs"`
}

func LoadRunLocal(repoRoot string) (*RunLocal, error) {
	path := ProjectFile(repoRoot, "run-local.json")
	name, _ := filepath.Rel(repoRoot, path)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("missing .mainpath/run-local.json or %s — re-deploy MainPath project or run terraform apply", RunLocalFile)
		}
		return nil, fmt.Errorf("read %s: %w", name, err)
	}
	var cfg RunLocal
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", name, err)
	}
	if cfg.Version == 0 {
		cfg.Version = 1
	}
	return &cfg, nil
}

// ApplicationPlatformProtectedGlobs protects generated files under both project directories.
// Store metadata, screenshots and variant assets remain editable.
func ApplicationPlatformProtectedGlobs() []string {
	globs := make([]string, 0, 6)
	for _, dir := range []string{MainPathProjectDirectory, LegacyProjectDirectory} {
		globs = append(globs, dir+"/run-local.json", dir+"/README.md", dir+"/**/variant.json")
	}
	return globs
}

func DefaultProtectedGlobs(category, techStack string) []string {
	if category == "gitops" {
		globs := []string{".gitlab-ci.yml"}
		globs = append(globs, ApplicationPlatformProtectedGlobs()...)
		return append(globs, ".sops.yaml")
	}
	globs := []string{".gitlab-ci.yml"}
	globs = append(globs, ApplicationPlatformProtectedGlobs()...)
	globs = append(globs,
		"env/*.generated.env",
		"env/local.generated.env",
		"env/shared.generated.env",
		"env/dev.generated.env",
		"env/prod.generated.env",
	)
	if category == "apps" && (techStack == "react-native-expo" || techStack == "flutter") {
		globs = append(globs,
			"GoogleService-Info.plist",
			"google-services.json",
			"assets/firebase/**",
		)
	}
	if category == "backend" || category == "apps" || category == "homepages" {
		// dev-scripts may still exist for whitelabel helpers
	}
	return globs
}

// RewriteLegacyApplicationPlatformGlob replaces the old blanket
// ".application-platform/**" glob from generated run-local.json files so
// existing repos pick up the narrower protection without a Terraform apply.
func RewriteLegacyApplicationPlatformGlob(globs []string) []string {
	out := make([]string, 0, len(globs)+2)
	replaced := false
	for _, glob := range globs {
		if glob == LegacyProjectDirectory+"/**" || glob == MainPathProjectDirectory+"/**" {
			if !replaced {
				out = append(out, ApplicationPlatformProtectedGlobs()...)
				replaced = true
			}
			continue
		}
		out = append(out, glob)
	}
	return out
}

func isApplicationPlatformProtectedGlob(glob string) bool {
	for _, dir := range []string{MainPathProjectDirectory, LegacyProjectDirectory} {
		switch glob {
		case dir + "/**", dir + "/run-local.json", dir + "/README.md", dir + "/**/variant.json":
			return true
		}
	}
	return false
}

// WithoutApplicationPlatformGlob removes platform-managed paths that homepage
// repositories are expected to edit via GitCMS.
func WithoutApplicationPlatformGlob(globs []string) []string {
	filtered := make([]string, 0, len(globs))
	for _, glob := range globs {
		if isApplicationPlatformProtectedGlob(glob) {
			continue
		}
		filtered = append(filtered, glob)
	}
	return filtered
}
