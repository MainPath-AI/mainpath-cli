package projectimport

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/configdir"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
	"github.com/MainPath-AI/mainpath-cli/internal/stackdetect"
)

type Options struct {
	Path          string
	Name          string
	Slug          string
	Description   string
	Mappings      []Mapping
	WorkspaceRoot string
	FlatLayout    bool
	GitToken      string
	SkipSetup     bool
	SkipCommit    bool
	Interval      time.Duration
	Timeout       time.Duration
	OnProgress    func(string)
	ResumeID      string
}

type OverlayResult struct {
	SourceDigest   string `json:"sourceDigest,omitempty"`
	Phase          string `json:"phase"`
	RemoteIdentity string `json:"remoteIdentity,omitempty"`
	TreeSHA        string `json:"treeSha,omitempty"`
	BaseSHA        string `json:"baseSha,omitempty"`
	CommitSHA      string `json:"commitSha,omitempty"`
	RemoteSHA      string `json:"remoteSha,omitempty"`
	Source         string `json:"source"`
	Destination    string `json:"destination"`
	Copied         int    `json:"copied"`
	Skipped        int    `json:"skipped"`
	CommitError    string `json:"commitError,omitempty"`
}

type Result struct {
	ResumeID     string               `json:"resumeId"`
	Phase        string               `json:"phase"`
	Error        string               `json:"error,omitempty"`
	Detected     []stackdetect.Repo   `json:"detected"`
	Project      apapi.Project        `json:"project"`
	Provisioning provisioning.Status  `json:"provisioning"`
	Clone        *projectclone.Result `json:"clone,omitempty"`
	Overlays     []OverlayResult      `json:"overlays,omitempty"`
}

func safeFailure(stage string, err error) error {
	var apiErr *apapi.APIError
	if errors.As(err, &apiErr) {
		return fmt.Errorf("%s: platform returned HTTP %d", stage, apiErr.StatusCode)
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", stage, err)
	}
	return fmt.Errorf("%s failed; retry the same import after checking access and connectivity", stage)
}

func ImportLocal(ctx context.Context, client *apapi.Client, opts Options) (*Result, error) {
	dir, err := configdir.Dir()
	if err != nil {
		return nil, err
	}
	return importLocal(ctx, client, opts, dir)
}

func importLocal(ctx context.Context, client *apapi.Client, opts Options, configDir string) (*Result, error) {
	if client == nil || client.Credentials() == nil {
		return nil, fmt.Errorf("platform client is required")
	}
	if strings.TrimSpace(opts.Name) == "" || strings.TrimSpace(opts.Path) == "" {
		return nil, fmt.Errorf("source path and project name are required")
	}
	source, err := canonicalPath(opts.Path)
	if err != nil {
		return nil, err
	}
	detected, err := ResolveRepos(source, opts.Mappings)
	if err != nil {
		return nil, err
	}
	req, planned, err := Compose(opts.Name, opts.Slug, opts.Description, detected)
	if err != nil {
		return nil, err
	}
	root := opts.WorkspaceRoot
	if root == "" {
		root, err = projectclone.DefaultWorkspaceRoot()
		if err != nil {
			return nil, err
		}
	}
	root, err = canonicalPath(root)
	if err != nil {
		return nil, err
	}
	creds := client.Credentials()
	if creds.OrganizationID == "" {
		return nil, fmt.Errorf("select an organization with its ID before importing")
	}
	profile, err := auth.GetMe(creds)
	if err != nil || profile.ID == "" {
		return nil, fmt.Errorf("could not verify the signed-in import user")
	}
	req.Memberships = []apapi.ProjectMembershipAssignment{{UserID: profile.ID, AccessLevel: "maintainer"}}
	binding := digest([]string{strings.TrimRight(creds.BackendURL, "/"), profile.ID, creds.OrganizationID, source, *req.Slug})
	plan := digest([]any{req, opts.Mappings, root, opts.FlatLayout, opts.SkipSetup, opts.SkipCommit})
	journal, closeLock, err := openJournal(configDir, binding, plan, opts.ResumeID)
	if err != nil {
		return nil, err
	}
	defer closeLock()
	result := &journal.Result
	result.Detected = detected
	if journal.Plan != plan {
		return result, fmt.Errorf("saved import options differ; repeat with the original repository mappings and destination")
	}
	if result.Phase == "complete" {
		if result.Clone == nil || !hasImportReceipt(result.Clone.ProjectPath, result.ResumeID) {
			return result, fmt.Errorf("the imported workspace has been moved or removed; original project: %s", result.Project.ID)
		}
		return result, nil
	}
	progress := opts.OnProgress
	if progress == nil {
		progress = func(string) {}
	}
	progress("Import " + result.ResumeID + " (" + result.Phase + ")")
	err = runImport(ctx, client, opts, req, planned, root, journal, progress)
	if err != nil {
		result.Error = err.Error()
	}
	return result, err
}

// Check the server before sending a mutation. Older servers ignore unknown
// request fields and cannot safely recover an ambiguous creation response.
func createOrResumeProject(client *apapi.Client, req apapi.ProjectCreateRequest, j *journal) (*apapi.ProjectMutationResult, error) {
	req.ImportRequestID = j.Result.ResumeID
	request, err := client.GetProjectImportRequest(req.ImportRequestID)
	if err != nil {
		var apiErr *apapi.APIError
		if errors.As(err, &apiErr) && apiErr.StatusCode == 404 {
			return nil, fmt.Errorf("the backend does not provide resumable imports for this organization; no creation request was sent")
		}
		return nil, safeFailure("checking the saved import", err)
	}
	knownID := j.Result.Project.ID
	if knownID != "" && knownID != request.ProjectID {
		return nil, fmt.Errorf("the server no longer confirms the saved import project")
	}
	switch request.Status {
	case "ready":
		if request.ProjectID == "" {
			return nil, fmt.Errorf("the server did not identify the project for the completed request")
		}
		p, err := client.GetProject(request.ProjectID)
		if err != nil {
			return nil, safeFailure("loading the existing import project", err)
		}
		return &apapi.ProjectMutationResult{Project: *p}, nil
	case "pending":
		if request.ProjectID != "" && knownID == "" {
			j.Result.Project.ID = request.ProjectID
			if err := j.save(); err != nil {
				return nil, err
			}
		}
	case "notStarted":
		if request.ProjectID != "" {
			return nil, fmt.Errorf("unexpected project for an unstarted import request")
		}
	default:
		return nil, fmt.Errorf("the server returned an unknown import state; no creation request was sent")
	}
	created, err := client.CreateProject(req)
	if err != nil {
		return nil, safeFailure("project creation", err)
	}
	if request.ProjectID != "" && request.ProjectID != created.Project.ID {
		return nil, fmt.Errorf("the server returned another project for the same import request")
	}
	return created, nil
}

func runImport(ctx context.Context, client *apapi.Client, opts Options, req apapi.ProjectCreateRequest, planned []PlannedRepo, root string, j *journal, progress func(string)) error {
	result := &j.Result
	if err := ctx.Err(); err != nil {
		return err
	}
	if result.Phase == "create" {
		created, err := createOrResumeProject(client, req, j)
		if err != nil {
			return err
		}
		p := created.Project
		if p.ID == "" || p.Slug == "" || p.OrganizationID != "" && p.OrganizationID != client.Credentials().OrganizationID {
			return fmt.Errorf("the platform did not confirm the expected project identity")
		}
		result.Project = apapi.Project{ID: p.ID, Slug: p.Slug, Name: p.Name, OrganizationID: client.Credentials().OrganizationID, OrganizationSlug: p.OrganizationSlug, AccessLevel: "maintainer"}
		result.Provisioning = provisioning.StatusFromSync(provisioning.SubjectProject, p.ID, p.Name, provisioning.PhaseCreating, created.Sync)
		if err := j.advance("provision"); err != nil {
			return err
		}
	}
	if result.Phase == "provision" {
		interval, timeout := opts.Interval, opts.Timeout
		if interval <= 0 {
			interval = provisioning.DefaultInterval
		}
		if timeout <= 0 {
			timeout = provisioning.DefaultTimeout
		}
		st, err := provisioning.Watch(ctx, func(ctx context.Context) (provisioning.Status, error) {
			return provisioning.ResolveStatus(ctx, client, provisioning.SubjectProject, result.Project.ID)
		}, provisioning.WatchOptions{Interval: interval, Timeout: timeout, OnUpdate: func(st provisioning.Status) {
			if st.Message != "" {
				progress(st.Message)
			}
		}})
		result.Provisioning = st
		if err != nil {
			return safeFailure("provisioning ("+string(st.State)+")", err)
		}
		if err := j.advance("clone"); err != nil {
			return err
		}
	}
	org := result.Project.OrganizationSlug
	if org == "" {
		org = client.Credentials().OrganizationSlug
	}
	if org == "" && !opts.FlatLayout {
		organization, err := client.GetOrganization(client.Credentials().OrganizationID)
		if err != nil {
			return safeFailure("loading the organization workspace", err)
		}
		org = organization.Slug
		if org == "" {
			return fmt.Errorf("missing organization slug for the workspace")
		}
		result.Project.OrganizationSlug = org
	}
	dest := projectclone.WorkspacePath(root, org, result.Project.Slug, opts.FlatLayout)
	if !inside(root, dest) || !filepath.IsLocal(result.Project.Slug) || filepath.Base(result.Project.Slug) != result.Project.Slug {
		return fmt.Errorf("invalid project workspace path")
	}
	scratch := filepath.Join(filepath.Dir(dest), ".mainpath-import-"+result.ResumeID)
	staged := filepath.Join(scratch, result.Project.Slug)
	for _, item := range planned {
		if inside(item.Path, scratch) || inside(scratch, item.Path) || inside(item.Path, dest) || inside(dest, item.Path) {
			return fmt.Errorf("source and destination directories overlap")
		}
	}
	switch result.Phase {
	case "clone", "repositories", "publish":
		if _, err := os.Lstat(dest); err == nil {
			if result.Phase != "publish" || !hasImportReceipt(dest, result.ResumeID) {
				return fmt.Errorf("destination already exists and is not owned by this import: %s", dest)
			}
			if err := j.advance("setup"); err != nil {
				return err
			}
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	if result.Phase == "clone" {
		if err := os.MkdirAll(scratch, 0700); err != nil {
			return err
		}
		clone, err := projectclone.CloneProject(client, &result.Project, projectclone.Options{WorkspaceRoot: scratch, FlatLayout: true, SkipSetup: true, GitToken: opts.GitToken, OnProgress: progress})
		if err != nil {
			return safeFailure("repository clone", err)
		}
		if clone.ProjectPath != staged {
			return fmt.Errorf("clone returned an unexpected staging directory")
		}
		if err := os.WriteFile(filepath.Join(staged, receipt), []byte(result.ResumeID), 0600); err != nil {
			return err
		}
		clone.ProjectPath = dest
		result.Clone = clone
		result.Overlays = make([]OverlayResult, len(planned))
		for i, item := range planned {
			result.Overlays[i] = OverlayResult{Source: item.Path, Destination: filepath.Join(dest, filepath.FromSlash(CloneRelativePath(item))), Phase: "pending"}
		}
		if err := j.advance("repositories"); err != nil {
			return err
		}
	}
	if result.Phase == "repositories" {
		if len(result.Overlays) != len(planned) {
			return fmt.Errorf("saved repository list does not match this import")
		}
		for i, item := range planned {
			if err := ctx.Err(); err != nil {
				return err
			}
			row := &result.Overlays[i]
			if row.Phase == "pushed" || row.Phase == "local" {
				continue
			}
			rel := CloneRelativePath(item)
			progress("Importing " + rel)
			if err := importRepository(ctx, filepath.Join(staged, filepath.FromSlash(rel)), item.Path, j, row, opts.SkipCommit); err != nil {
				row.CommitError = err.Error()
				return fmt.Errorf("%s: %w", rel, err)
			}
		}
		if err := j.advance("publish"); err != nil {
			return err
		}
	}
	if result.Phase == "publish" {
		if err := os.Rename(staged, dest); err != nil {
			return fmt.Errorf("could not publish the completed workspace at %s", dest)
		}
		if err := j.advance("setup"); err != nil {
			return err
		}
	}
	if result.Phase == "setup" {
		if result.Clone == nil || !hasImportReceipt(dest, result.ResumeID) {
			return fmt.Errorf("cannot verify ownership of the destination")
		}
		if !opts.SkipSetup {
			warnings, err := projectclone.SetupProject(dest, result.Clone.Repositories, progress)
			if err != nil {
				return safeFailure("workspace setup", err)
			}
			result.Clone.SetupWarnings = warnings
		}
		if err := j.advance("complete"); err != nil {
			return err
		}
		_ = os.Remove(scratch)
	}
	if result.Phase != "complete" {
		return fmt.Errorf("unrecognized import phase %q", result.Phase)
	}
	return nil
}

const receipt = ".mainpath-import-id"

func hasImportReceipt(dest, id string) bool {
	stamp, err := os.ReadFile(filepath.Join(dest, receipt))
	return err == nil && string(stamp) == id
}
