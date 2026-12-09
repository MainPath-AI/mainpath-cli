package confirm

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/androidsdk"
	"github.com/MainPath-AI/mainpath-cli/internal/bootstrap"
	"github.com/MainPath-AI/mainpath-cli/internal/executil"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/tools"
)

// ReportedTool is one row sent to MainPath.
type ReportedTool struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
}

// Report is the progress snapshot stored for the setup step.
type Report struct {
	Ready bool           `json:"ready"`
	Tools []ReportedTool `json:"tools"`
}

// Options wires mp confirm. Nil hooks use the real installer and PATH.
type Options struct {
	StartDir      string
	Project       string
	HostOS        string
	LookPath      func(string) bool
	Installed     func(plugin, version string) bool
	Install       func(Tool) error
	Verify        func(Tool) error
	EnsureAsdf    func() error
	EnsureAndroid func() error
	Resolve       func(ref string) (string, error)
	Report        func(projectID string, report Report) error
}

// Run installs only the tools this project needs and reports each step.
func Run(opts Options) error {
	if opts.HostOS == "" {
		opts.HostOS = runtime.GOOS
	}
	if opts.LookPath == nil {
		opts.LookPath = executil.CommandExists
	}
	if opts.Installed == nil {
		opts.Installed = bootstrap.ToolVersionInstalled
	}
	if opts.Report == nil {
		return fmt.Errorf("setup report is not configured")
	}
	loaded, err := Load(opts.StartDir)
	if err != nil {
		return err
	}
	if opts.Install == nil {
		opts.Install = func(tool Tool) error {
			return bootstrap.InstallToolVersion(tool.RepoRoot, bootstrap.ToolVersion{Plugin: tool.Plugin, Version: tool.Version})
		}
	}
	if opts.Verify == nil {
		opts.Verify = verifyTool
	}
	if opts.EnsureAsdf == nil {
		opts.EnsureAsdf = EnsureAsdf
	}
	if opts.EnsureAndroid == nil {
		opts.EnsureAndroid = androidsdk.Ensure
	}

	plan := Plan(loaded.Repos, opts.HostOS)
	rows := make([]ReportedTool, len(plan))
	for i, tool := range plan {
		rows[i] = ReportedTool{ID: tool.ID, Name: tool.Name, Status: StatusPending}
	}

	ref := strings.TrimSpace(opts.Project)
	if ref == "" {
		ref = strings.TrimSpace(loaded.ProjectRef)
	}
	var projectID string
	var resolveErr error
	if ref == "" {
		resolveErr = fmt.Errorf("project was not found in this workspace")
	} else if opts.Resolve == nil {
		resolveErr = fmt.Errorf("project resolve is not configured")
	} else {
		projectID, resolveErr = opts.Resolve(ref)
		if resolveErr == nil && strings.TrimSpace(projectID) == "" {
			resolveErr = fmt.Errorf("project %q has no id", ref)
		}
	}

	var reportErr error
	warned := false
	publish := func(ready bool) {
		if resolveErr != nil || strings.TrimSpace(projectID) == "" {
			return
		}
		snapshot := Report{Ready: ready, Tools: append([]ReportedTool(nil), rows...)}
		if err := opts.Report(projectID, snapshot); err != nil {
			reportErr = err
			if !warned {
				output.Warn("Could not report setup tools: %v", err)
				warned = true
			}
			return
		}
		reportErr = nil
		warned = false
	}

	publish(false)
	asdfOK := true
	for _, tool := range plan {
		if tool.ID == "asdf" {
			asdfOK = false
		}
	}
	for i, tool := range plan {
		rows[i].Status = StatusInstalling
		publish(false)
		err := installTool(opts, tool, asdfOK)
		if err == nil {
			err = opts.Verify(tool)
		}
		if tool.ID == "asdf" {
			asdfOK = err == nil
		}
		if err != nil {
			rows[i].Status = StatusMissing
			output.Info("%s: %v", tool.Name, err)
		} else {
			rows[i].Status = StatusInstalled
			output.Info("%s: installed", tool.Name)
		}
		publish(false)
	}

	ready := true
	var missing []string
	for _, row := range rows {
		if row.Status != StatusInstalled {
			ready = false
			missing = append(missing, row.Name)
		}
	}
	publish(ready)
	if resolveErr != nil {
		return resolveErr
	}
	if reportErr != nil {
		return fmt.Errorf("could not report setup tools to MainPath: %w", reportErr)
	}
	if !ready {
		return fmt.Errorf("missing tools: %s", strings.Join(missing, ", "))
	}
	output.OK("Project tools are ready.")
	return nil
}

func installTool(opts Options, tool Tool, asdfOK bool) error {
	switch {
	case tool.ID == "asdf":
		if err := opts.EnsureAsdf(); err != nil {
			return err
		}
		if !opts.LookPath("asdf") {
			return fmt.Errorf("asdf is not installed")
		}
		return nil
	case tool.Plugin != "":
		if !asdfOK && opts.HostOS != "windows" {
			return fmt.Errorf("asdf is not installed")
		}
		if opts.Installed(tool.Plugin, tool.Version) {
			return nil
		}
		return opts.Install(tool)
	case tool.ID == "sops":
		return tools.InstallSopsIfMissing()
	case tool.ID == "adb":
		if err := opts.EnsureAndroid(); err != nil {
			return err
		}
		if opts.LookPath("adb") {
			return nil
		}
		if _, err := androidsdk.ResolveAdb(); err == nil {
			return nil
		}
		return fmt.Errorf("adb is not installed")
	default:
		command := tool.Command
		if command == "" {
			command = tool.ID
		}
		if opts.LookPath(command) {
			return nil
		}
		return fmt.Errorf("%s is not installed", command)
	}
}
