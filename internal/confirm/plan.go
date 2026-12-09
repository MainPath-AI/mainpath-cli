package confirm

import (
	"regexp"
	"strings"
)

const (
	StatusPending    = "pending"
	StatusInstalling = "installing"
	StatusInstalled  = "installed"
	StatusMissing    = "missing"
)

var pluginName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`)

var prettyNames = map[string]string{
	"nodejs":     "Node.js",
	"node":       "Node.js",
	"golang":     "Go",
	"go":         "Go",
	"python":     "Python",
	"python3":    "Python",
	"php":        "PHP",
	"ruby":       "Ruby",
	"java":       "Java",
	"flutter":    "Flutter",
	"hugo":       "Hugo",
	"dotnet":     ".NET",
	"git":        "Git",
	"docker":     "Docker",
	"asdf":       "asdf",
	"adb":        "Android SDK",
	"xcodebuild": "Xcode",
	"xcrun":      "Xcode",
}

// Repo is one repository in the cloned project.
type Repo struct {
	Root        string
	NeedsSops   bool
	Versions    []Version
	TechStack   string
	NeedsDocker bool
	HasIos      bool
	HasAndroid  bool
}

// Version is one line from .tool-versions.
type Version struct {
	Plugin  string
	Version string
}

// Tool is one installable or required command.
type Tool struct {
	RepoRoot string
	ID       string
	Name     string
	Plugin   string
	Version  string
	Command  string
}

// Plan returns only the tools this project needs on hostOS.
// Version pins come from .tool-versions. Docker, mobile SDKs and a stack
// runtime are added only when that repository actually uses them.
func Plan(repos []Repo, hostOS string) []Tool {
	var versioned []Tool
	var extras []Tool
	seen := map[string]struct{}{}
	covered := map[string]struct{}{}
	addVersion := func(tool Tool) {
		if _, ok := seen[tool.ID]; ok {
			return
		}
		seen[tool.ID] = struct{}{}
		versioned = append(versioned, tool)
	}
	for _, repo := range repos {
		for _, tv := range repo.Versions {
			plugin := strings.TrimSpace(tv.Plugin)
			version := strings.TrimSpace(tv.Version)
			if !pluginName.MatchString(plugin) || version == "" {
				continue
			}
			covered[plugin] = struct{}{}
			if command := commandForPlugin(plugin); command != "" {
				covered[command] = struct{}{}
			}
			addVersion(Tool{
				RepoRoot: repo.Root,
				ID:       plugin + "@" + version,
				Name:     displayName(plugin) + " " + version,
				Plugin:   plugin,
				Version:  version,
			})
		}
		extras = append(extras, stackExtras(repo, hostOS)...)
	}

	out := []Tool{{ID: "git", Name: "Git", Command: "git"}}
	seen["git"] = struct{}{}
	if len(versioned) > 0 && hostOS != "windows" {
		out = append(out, Tool{ID: "asdf", Name: "asdf", Command: "asdf"})
		seen["asdf"] = struct{}{}
	}
	out = append(out, versioned...)
	for _, extra := range extras {
		if _, ok := seen[extra.ID]; ok {
			continue
		}
		if _, ok := covered[extra.ID]; ok {
			continue
		}
		if extra.Command != "" {
			if _, ok := covered[extra.Command]; ok {
				continue
			}
		}
		seen[extra.ID] = struct{}{}
		out = append(out, extra)
	}
	return out
}

func stackExtras(repo Repo, hostOS string) []Tool {
	var tools []Tool
	add := func(id, command, name string) {
		tools = append(tools, Tool{ID: id, Name: name, Command: command})
	}
	switch repo.TechStack {
	case "flutter":
		add("flutter", "flutter", "Flutter")
	case "react-native-expo", "nextjs", "nestjs":
		add("node", "node", "Node.js")
	case "fastapi":
		add("python3", "python3", "Python")
	case "laravel":
		add("php", "php", "PHP")
	case "hugo":
		add("hugo", "hugo", "Hugo")
	case "native-android":
		add("java", "java", "Java")
		add("adb", "adb", "Android SDK")
	case "native-ios", "native-macos":
		if hostOS == "darwin" {
			add("xcodebuild", "xcodebuild", "Xcode")
		}
	case "native-windows":
		if hostOS == "windows" {
			add("dotnet", "dotnet", ".NET")
		}
	}
	if repo.HasAndroid && repo.TechStack != "native-android" {
		add("adb", "adb", "Android SDK")
	}
	if repo.HasIos && hostOS == "darwin" && repo.TechStack != "native-ios" && repo.TechStack != "native-macos" {
		add("xcrun", "xcrun", "Xcode")
	}
	if repo.NeedsSops {
		add("sops", "sops", "SOPS")
	}
	if repo.NeedsDocker {
		add("docker", "docker", "Docker")
	}
	return tools
}

func commandForPlugin(plugin string) string {
	switch plugin {
	case "nodejs":
		return "node"
	case "golang":
		return "go"
	case "python":
		return "python3"
	default:
		return plugin
	}
}

func displayName(plugin string) string {
	if name, ok := prettyNames[plugin]; ok {
		return name
	}
	if plugin == "" {
		return plugin
	}
	return strings.ToUpper(plugin[:1]) + plugin[1:]
}
