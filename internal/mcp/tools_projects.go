package mcp

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
	"github.com/MainPath-AI/mainpath-cli/internal/projectexport"
	"github.com/MainPath-AI/mainpath-cli/internal/projectimport"
	"github.com/MainPath-AI/mainpath-cli/internal/projectspec"
	"github.com/MainPath-AI/mainpath-cli/internal/provisioning"
)

type projectCreateInput struct {
	Name                       string                              `json:"name"`
	Slug                       string                              `json:"slug,omitempty"`
	Description                string                              `json:"description,omitempty"`
	HostingMode                string                              `json:"hostingMode,omitempty" jsonschema:"one of: none, customer, managed"`
	GitHostingMode             string                              `json:"gitHostingMode,omitempty" jsonschema:"one of: platform (recommended), github, gitlab"`
	GitCredentialID            string                              `json:"gitCredentialId,omitempty"`
	GitNamespace               string                              `json:"gitNamespace,omitempty"`
	DockerRegistryCredentialID string                              `json:"dockerRegistryCredentialId,omitempty"`
	GitopsGit                  *apapi.ProjectGitopsGit             `json:"gitopsGit,omitempty"`
	K6Git                      *apapi.ProjectGitopsGit             `json:"k6Git,omitempty"`
	GitlabGroupID              string                              `json:"gitlabGroupId,omitempty"`
	SSHCredentialID            string                              `json:"sshCredentialId,omitempty"`
	DevSSHCredentialID         string                              `json:"devSshCredentialId,omitempty"`
	DynamicSSHCredentialID     string                              `json:"dynamicSshCredentialId,omitempty"`
	SMTPCredentialID           string                              `json:"smtpCredentialId,omitempty"`
	AppStoreCredentialID       string                              `json:"appStoreCredentialId,omitempty"`
	PlayStoreCredentialID      string                              `json:"playStoreCredentialId,omitempty"`
	SentryURL                  string                              `json:"sentryUrl,omitempty"`
	PhpmyadminURL              string                              `json:"phpmyadminUrl,omitempty"`
	UseCustomNonProdDomain     *bool                               `json:"useCustomNonProdDomain,omitempty"`
	NonProdBaseDomain          string                              `json:"nonProdBaseDomain,omitempty"`
	DeploymentMode             string                              `json:"deploymentMode,omitempty" jsonschema:"one of: standard, whitelabel"`
	Repositories               []apapi.ProjectRepository           `json:"repositories,omitempty"`
	Memberships                []apapi.ProjectMembershipAssignment `json:"memberships,omitempty"`
}

type projectUpdateInput struct {
	ProjectID                  string                              `json:"projectId"`
	Name                       string                              `json:"name,omitempty"`
	Description                string                              `json:"description,omitempty"`
	HostingMode                string                              `json:"hostingMode,omitempty" jsonschema:"one of: none, customer, managed"`
	GitHostingMode             string                              `json:"gitHostingMode,omitempty" jsonschema:"one of: platform (recommended), github, gitlab"`
	GitCredentialID            string                              `json:"gitCredentialId,omitempty"`
	GitNamespace               string                              `json:"gitNamespace,omitempty"`
	DockerRegistryCredentialID string                              `json:"dockerRegistryCredentialId,omitempty"`
	GitopsGit                  *apapi.ProjectGitopsGit             `json:"gitopsGit,omitempty"`
	K6Git                      *apapi.ProjectGitopsGit             `json:"k6Git,omitempty"`
	GitlabGroupID              string                              `json:"gitlabGroupId,omitempty"`
	SSHCredentialID            string                              `json:"sshCredentialId,omitempty"`
	DevSSHCredentialID         string                              `json:"devSshCredentialId,omitempty"`
	DynamicSSHCredentialID     string                              `json:"dynamicSshCredentialId,omitempty"`
	SMTPCredentialID           string                              `json:"smtpCredentialId,omitempty"`
	AppStoreCredentialID       string                              `json:"appStoreCredentialId,omitempty"`
	PlayStoreCredentialID      string                              `json:"playStoreCredentialId,omitempty"`
	SentryURL                  string                              `json:"sentryUrl,omitempty"`
	PhpmyadminURL              string                              `json:"phpmyadminUrl,omitempty"`
	UseCustomNonProdDomain     *bool                               `json:"useCustomNonProdDomain,omitempty"`
	NonProdBaseDomain          string                              `json:"nonProdBaseDomain,omitempty"`
	DeploymentMode             string                              `json:"deploymentMode,omitempty" jsonschema:"one of: standard, whitelabel"`
	Repositories               []apapi.ProjectRepository           `json:"repositories,omitempty"`
	Memberships                []apapi.ProjectMembershipAssignment `json:"memberships,omitempty"`
}

type projectDeleteInput struct {
	ProjectID string `json:"projectId"`
	Confirm   bool   `json:"confirm"`
}

type demoJSONInput struct {
	Minimal bool `json:"minimal,omitempty"`
}

type projectCloneInput struct {
	ProjectRef    string `json:"projectRef"`
	WorkspaceRoot string `json:"workspaceRoot,omitempty"`
	FlatLayout    bool   `json:"flatLayout,omitempty"`
	GitToken      string `json:"gitToken,omitempty"`
	SkipSetup     bool   `json:"skipSetup,omitempty"`
}

type projectImportAndroidKeystoreInput struct {
	ProjectID               string `json:"projectId"`
	FrontendConfigurationID string `json:"frontendConfigurationId"`
	VariantID               string `json:"variantId,omitempty"`
	KeystoreFile            string `json:"keystoreFile,omitempty"`
	KeystoreBase64          string `json:"keystoreBase64,omitempty"`
	KeystorePassword        string `json:"keystorePassword,omitempty"`
	KeystorePasswordFile    string `json:"keystorePasswordFile,omitempty"`
	KeyPassword             string `json:"keyPassword,omitempty"`
	KeyAlias                string `json:"keyAlias,omitempty"`
}

func registerProjectTools(server *mcp.Server) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_list",
		Description: "List all projects visible to the current user.",
	}, handleProjectsList)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_get",
		Description: "Get full project details including repositories, members, and credential refs.",
	}, handleProjectsGet)

	mcp.AddTool(server, &mcp.Tool{
		Name: "platform_projects_create",
		Description: "Create a project with full composition. repositories[].type: app|homepage|backend|package. " +
			"techStack by type — app: flutter|react-native-expo|nextjs|native-ios (Swift, iOS+macOS)|native-android|native-macos (legacy)|native-windows; homepage: hugo|astro; backend: nestjs|fastapi|laravel; " +
			"package: dart-package|docker-image|npm|go|kotlin|pypi|terraform-module|terraform-provider|vscode-plugin|qcow2-image|generic-repo. " +
			"gitHostingMode on a repository (platform, github, gitlab) chooses where that component lives; gitopsGit does the same for GitOps. " +
			"Project-level gitHostingMode is only a fallback for older clients. For github/gitlab set gitCredentialId plus gitNamespace on that repository. " +
			"GitHub hosting also requires dockerRegistryCredentialId (Docker Hub under Connections → Docker registries). External GitLab uses that GitLab's container registry and CI. " +
			"repositories[].gitImportMode create|import and externalRepositoryFullName when importing existing repos. " +
			"Memberships default to the current user as maintainer. Returns project + provisioning status.",
	}, handleProjectsCreate)

	mcp.AddTool(server, &mcp.Tool{
		Name: "platform_projects_update",
		Description: "Update a project (full composition supported). Per-repository gitHostingMode: platform|github|gitlab with gitCredentialId/gitNamespace; gitopsGit for GitOps. " +
			"GitHub hosting requires dockerRegistryCredentialId (Docker Hub). External GitLab uses that GitLab's registry and CI. " +
			"For Sentry on app/homepage/backend: set sentryEnabled, sentryCredentialId; omit sentryProjectSlug (sentryUseExistingProject=false) to auto-create, set sentryUseExistingProject=true plus sentryProjectSlug to attach an existing Sentry project, or set a new slug with sentryUseExistingProject=false to create that slug via tenant IaC. Returns project + provisioning status.",
	}, handleProjectsUpdate)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_delete",
		Description: "Delete a project. Requires confirm=true.",
	}, handleProjectsDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_demo_json",
		Description: "Return a demo project create JSON (all stacks by default, or minimal=true).",
	}, handleProjectsDemoJSON)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_import_android_keystore",
		Description: "Import an existing Android upload keystore (JKS) for an app or whitelabel variant. Triggers IaC refresh so CI uses the Play Console upload key.",
	}, handleProjectsImportAndroidKeystore)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_clone",
		Description: "Clone or update all Git repositories for a project into the local workspace.",
	}, handleProjectsClone)

	mcp.AddTool(server, &mcp.Tool{
		Name: "platform_projects_import_local",
		Description: "One-click import of an existing local source tree into a new MainPath project. " +
			"Detects supported stacks (app: flutter|react-native-expo|nextjs|native-ios|native-android|native-macos|native-windows; homepage: hugo|astro; " +
			"backend: nestjs|fastapi|laravel; package when clearly recognizable), creates the project, waits until setup is ready, " +
			"clones into the workspace, overlays local files (never .git or generated .gitlab-ci.yml / env/*.generated.env), " +
			"then auto-commits and pushes each repo. Requires `mp login` and a platform API token. " +
			"Repeat with identical options to resume; optional resumeId validates the saved import. Errors include phase, resumeId and known project/commit IDs. Optional repositories[] maps local subpaths onto created repos (path, name, repositoryName, type, techStack).",
	}, handleProjectsImportLocal)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_load_tests_list",
		Description: "List k6 load-test scenarios and recent runs for a project.",
	}, handleProjectsLoadTestsList)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_load_tests_start",
		Description: "Start a k6 load or smoke test. environment: dev|prod|dynamic. profile: smoke|load. Production load tests require confirmProd=true.",
	}, handleProjectsLoadTestsStart)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_load_tests_get",
		Description: "Get one k6 load-test run. Set includeReport=true to include HTML/summary.",
	}, handleProjectsLoadTestsGet)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "platform_projects_load_tests_delete",
		Description: "Delete a k6 load-test run and its GitLab pipeline jobs. Requires confirm=true.",
	}, handleProjectsLoadTestsDelete)

	mcp.AddTool(server, &mcp.Tool{
		Name: "platform_projects_export_email",
		Description: "Build a Windows-compatible (unencrypted) project export ZIP and email a download link. " +
			"Includes secrets, repository archives (clone URLs / gitlab.com preferred) and load-test reports. " +
			"AES-encrypted ZIPs exist only in the web UI. encrypted must be false.",
	}, handleProjectsExportEmail)
}

func handleProjectsList(_ context.Context, _ *mcp.CallToolRequest, _ emptyInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	projects, err := client.ListProjects()
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(projects)
}

func handleProjectsGet(_ context.Context, _ *mcp.CallToolRequest, in projectIDOnly) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.GetProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(project)
}

func handleProjectsCreate(_ context.Context, _ *mcp.CallToolRequest, in projectCreateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.ProjectCreateRequest{
		Name:         in.Name,
		Repositories: in.Repositories,
		Memberships:  in.Memberships,
	}
	setOptStr(&req.Slug, in.Slug)
	setOptStr(&req.Description, in.Description)
	setOptStr(&req.HostingMode, in.HostingMode)
	setOptStr(&req.GitHostingMode, in.GitHostingMode)
	setOptStr(&req.GitCredentialID, in.GitCredentialID)
	setOptStr(&req.GitNamespace, in.GitNamespace)
	setOptStr(&req.DockerRegistryCredentialID, in.DockerRegistryCredentialID)
	req.GitopsGit = in.GitopsGit
	req.K6Git = in.K6Git
	setOptStr(&req.GitlabGroupID, in.GitlabGroupID)
	setOptStr(&req.SSHCredentialID, in.SSHCredentialID)
	setOptStr(&req.DevSSHCredentialID, in.DevSSHCredentialID)
	setOptStr(&req.DynamicSSHCredentialID, in.DynamicSSHCredentialID)
	setOptStr(&req.SMTPCredentialID, in.SMTPCredentialID)
	setOptStr(&req.AppStoreCredentialID, in.AppStoreCredentialID)
	setOptStr(&req.PlayStoreCredentialID, in.PlayStoreCredentialID)
	setOptStr(&req.SentryURL, in.SentryURL)
	setOptStr(&req.PhpmyadminURL, in.PhpmyadminURL)
	setOptStr(&req.NonProdBaseDomain, in.NonProdBaseDomain)
	setOptStr(&req.DeploymentMode, in.DeploymentMode)
	req.UseCustomNonProdDomain = in.UseCustomNonProdDomain
	req.Memberships, err = ensureMemberships(client, req.Memberships)
	if err != nil {
		return toolError(err)
	}
	result, err := client.CreateProject(req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectProject, result.Project.ID, result.Project.Name, provisioning.PhaseCreating, result.Sync)
	return toolSuccess(map[string]any{"project": result.Project, "provisioning": status})
}

func handleProjectsUpdate(_ context.Context, _ *mcp.CallToolRequest, in projectUpdateInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	req := apapi.ProjectUpdateRequest{
		Repositories: in.Repositories,
		Memberships:  in.Memberships,
	}
	setOptStr(&req.Name, in.Name)
	setOptStr(&req.Description, in.Description)
	setOptStr(&req.HostingMode, in.HostingMode)
	setOptStr(&req.GitHostingMode, in.GitHostingMode)
	setOptStr(&req.GitCredentialID, in.GitCredentialID)
	setOptStr(&req.GitNamespace, in.GitNamespace)
	setOptStr(&req.DockerRegistryCredentialID, in.DockerRegistryCredentialID)
	req.GitopsGit = in.GitopsGit
	req.K6Git = in.K6Git
	setOptStr(&req.GitlabGroupID, in.GitlabGroupID)
	setOptStr(&req.SSHCredentialID, in.SSHCredentialID)
	setOptStr(&req.DevSSHCredentialID, in.DevSSHCredentialID)
	setOptStr(&req.DynamicSSHCredentialID, in.DynamicSSHCredentialID)
	setOptStr(&req.SMTPCredentialID, in.SMTPCredentialID)
	setOptStr(&req.AppStoreCredentialID, in.AppStoreCredentialID)
	setOptStr(&req.PlayStoreCredentialID, in.PlayStoreCredentialID)
	setOptStr(&req.SentryURL, in.SentryURL)
	setOptStr(&req.PhpmyadminURL, in.PhpmyadminURL)
	setOptStr(&req.NonProdBaseDomain, in.NonProdBaseDomain)
	setOptStr(&req.DeploymentMode, in.DeploymentMode)
	req.UseCustomNonProdDomain = in.UseCustomNonProdDomain
	result, err := client.UpdateProject(in.ProjectID, req)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectProject, result.Project.ID, result.Project.Name, provisioning.PhaseUpdating, result.Sync)
	return toolSuccess(map[string]any{"project": result.Project, "provisioning": status})
}

func handleProjectsDelete(_ context.Context, _ *mcp.CallToolRequest, in projectDeleteInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "delete project"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	sync, err := client.DeleteProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	status := provisioning.StatusFromSync(provisioning.SubjectProject, in.ProjectID, "", provisioning.PhaseDeleting, sync)
	return toolSuccess(map[string]any{"deleted": true, "projectId": in.ProjectID, "provisioning": status})
}

func handleProjectsDemoJSON(_ context.Context, _ *mcp.CallToolRequest, in demoJSONInput) (*mcp.CallToolResult, any, error) {
	return toolSuccess(projectspec.DemoCreateRequest(in.Minimal))
}

func handleProjectsClone(_ context.Context, _ *mcp.CallToolRequest, in projectCloneInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectRef)
	if err != nil {
		return toolError(err)
	}
	result, err := projectclone.CloneProject(client, project, projectclone.Options{
		WorkspaceRoot: in.WorkspaceRoot,
		FlatLayout:    in.FlatLayout,
		GitToken:      in.GitToken,
		SkipSetup:     in.SkipSetup,
	})
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(result)
}

func handleProjectsImportAndroidKeystore(_ context.Context, _ *mcp.CallToolRequest, in projectImportAndroidKeystoreInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	password := strings.TrimSpace(in.KeystorePassword)
	if password == "" && strings.TrimSpace(in.KeystorePasswordFile) != "" {
		raw, err := os.ReadFile(in.KeystorePasswordFile)
		if err != nil {
			return toolError(fmt.Errorf("keystore password file: %w", err))
		}
		password = strings.TrimSpace(string(raw))
	}
	if password == "" {
		return toolError(fmt.Errorf("keystorePassword or keystorePasswordFile is required"))
	}
	payload := strings.TrimSpace(in.KeystoreBase64)
	if payload == "" {
		if strings.TrimSpace(in.KeystoreFile) == "" {
			return toolError(fmt.Errorf("keystoreFile or keystoreBase64 is required"))
		}
		raw, err := os.ReadFile(in.KeystoreFile)
		if err != nil {
			return toolError(fmt.Errorf("keystore file: %w", err))
		}
		payload = base64.StdEncoding.EncodeToString(raw)
	}
	status, err := client.ImportAndroidKeystore(project.ID, apapi.ImportAndroidKeystoreRequest{
		FrontendConfigurationID: strings.TrimSpace(in.FrontendConfigurationID),
		VariantID:               strings.TrimSpace(in.VariantID),
		KeystoreBase64:          payload,
		KeystorePassword:        password,
		KeyPassword:             strings.TrimSpace(in.KeyPassword),
		KeyAlias:                strings.TrimSpace(in.KeyAlias),
	})
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(status)
}

type projectLoadTestsListInput struct {
	ProjectID string `json:"projectId"`
}

type projectLoadTestsStartInput struct {
	ProjectID   string `json:"projectId"`
	Environment string `json:"environment" jsonschema:"one of: dev, prod, dynamic"`
	Scenario    string `json:"scenario,omitempty"`
	Profile     string `json:"profile,omitempty" jsonschema:"one of: smoke, load"`
	Vus         int    `json:"vus,omitempty"`
	Duration    string `json:"duration,omitempty"`
	DynamicSlug string `json:"dynamicSlug,omitempty"`
	ConfirmProd bool   `json:"confirmProd,omitempty"`
}

type projectLoadTestsGetInput struct {
	ProjectID     string `json:"projectId"`
	RunID         string `json:"runId"`
	IncludeReport bool   `json:"includeReport,omitempty"`
}

func handleProjectsLoadTestsList(_ context.Context, _ *mcp.CallToolRequest, in projectLoadTestsListInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	overview, err := client.ListProjectLoadTests(project.ID)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(overview)
}

func handleProjectsLoadTestsStart(_ context.Context, _ *mcp.CallToolRequest, in projectLoadTestsStartInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	req := apapi.StartK6LoadTestRequest{
		Environment: in.Environment,
		Scenario:    in.Scenario,
		Profile:     in.Profile,
		Duration:    in.Duration,
		DynamicSlug: in.DynamicSlug,
		ConfirmProd: in.ConfirmProd || in.Environment == "prod",
	}
	if in.Vus > 0 {
		req.Vus = &in.Vus
	}
	run, err := client.StartProjectLoadTest(project.ID, req)
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(run)
}

func handleProjectsLoadTestsGet(_ context.Context, _ *mcp.CallToolRequest, in projectLoadTestsGetInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	var run *apapi.K6LoadTestRun
	if in.IncludeReport {
		run, err = client.GetProjectLoadTestReport(project.ID, in.RunID)
	} else {
		run, err = client.GetProjectLoadTest(project.ID, in.RunID)
	}
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(run)
}

type projectLoadTestsDeleteInput struct {
	ProjectID string `json:"projectId"`
	RunID     string `json:"runId"`
	Confirm   bool   `json:"confirm"`
}

func handleProjectsLoadTestsDelete(_ context.Context, _ *mcp.CallToolRequest, in projectLoadTestsDeleteInput) (*mcp.CallToolResult, any, error) {
	if err := requireConfirm(in.Confirm, "delete load test"); err != nil {
		return toolError(err)
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectID)
	if err != nil {
		return toolError(err)
	}
	if err := client.DeleteProjectLoadTest(project.ID, in.RunID); err != nil {
		return toolError(err)
	}
	return toolSuccess(map[string]any{"deleted": true, "id": in.RunID})
}

type projectExportEmailInput struct {
	ProjectRef       string `json:"projectRef"`
	RecipientEmail   string `json:"recipientEmail"`
	Encrypted        *bool  `json:"encrypted,omitempty" jsonschema:"must be false; CLI exports are Windows-compatible standard ZIPs"`
	Language         string `json:"language,omitempty"`
	Message          string `json:"message,omitempty"`
	NotifyOnDownload bool   `json:"notifyOnDownload,omitempty"`
	SkipCode         bool   `json:"skipCode,omitempty"`
	SkipSecrets      bool   `json:"skipSecrets,omitempty"`
	SkipLoadTests    bool   `json:"skipLoadTests,omitempty"`
	OutPath          string `json:"outPath,omitempty"`
	GitToken         string `json:"gitToken,omitempty"`
	WorkspaceRoot    string `json:"workspaceRoot,omitempty"`
}

func handleProjectsExportEmail(_ context.Context, _ *mcp.CallToolRequest, in projectExportEmailInput) (*mcp.CallToolResult, any, error) {
	if in.Encrypted != nil && *in.Encrypted {
		return toolError(fmt.Errorf("CLI-Export ist nur unverschlüsselt möglich (encrypted=false)"))
	}
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	project, err := client.ResolveProject(in.ProjectRef)
	if err != nil {
		return toolError(err)
	}
	result, err := projectexport.ExportEmail(client, project, projectexport.Options{
		RecipientEmail:   strings.TrimSpace(in.RecipientEmail),
		Language:         in.Language,
		Message:          in.Message,
		Encrypted:        false,
		NotifyOnDownload: in.NotifyOnDownload,
		IncludeCode:      !in.SkipCode,
		IncludeSecrets:   !in.SkipSecrets,
		IncludeLoadTests: !in.SkipLoadTests,
		WorkspaceRoot:    in.WorkspaceRoot,
		GitToken:         in.GitToken,
		OutPath:          in.OutPath,
	})
	if err != nil {
		return toolError(err)
	}
	return toolSuccess(result)
}

type projectImportLocalInput struct {
	ResumeID            string                  `json:"resumeId,omitempty"`
	Path                string                  `json:"path"`
	Name                string                  `json:"name"`
	Slug                string                  `json:"slug,omitempty"`
	Description         string                  `json:"description,omitempty"`
	Repositories        []projectimport.Mapping `json:"repositories,omitempty"`
	WorkspaceRoot       string                  `json:"workspaceRoot,omitempty"`
	FlatLayout          bool                    `json:"flatLayout,omitempty"`
	GitToken            string                  `json:"gitToken,omitempty"`
	SkipSetup           bool                    `json:"skipSetup,omitempty"`
	SkipCommit          bool                    `json:"skipCommit,omitempty"`
	TimeoutSeconds      int                     `json:"timeoutSeconds,omitempty"`
	PollIntervalSeconds int                     `json:"pollIntervalSeconds,omitempty"`
}

func handleProjectsImportLocal(ctx context.Context, _ *mcp.CallToolRequest, in projectImportLocalInput) (*mcp.CallToolResult, any, error) {
	client, err := requireClient()
	if err != nil {
		return toolError(err)
	}
	opts := projectimport.Options{
		Path:          in.Path,
		ResumeID:      in.ResumeID,
		Name:          in.Name,
		Slug:          in.Slug,
		Description:   in.Description,
		Mappings:      in.Repositories,
		WorkspaceRoot: in.WorkspaceRoot,
		FlatLayout:    in.FlatLayout,
		GitToken:      in.GitToken,
		SkipSetup:     in.SkipSetup,
		SkipCommit:    in.SkipCommit,
	}
	if in.TimeoutSeconds > 0 {
		opts.Timeout = time.Duration(in.TimeoutSeconds) * time.Second
	}
	if in.PollIntervalSeconds > 0 {
		opts.Interval = time.Duration(in.PollIntervalSeconds) * time.Second
	}
	result, err := projectimport.ImportLocal(ctx, client, opts)
	if err != nil {
		if result == nil {
			result = &projectimport.Result{Phase: "validation"}
		}
		result.Error = err.Error()
		reply, _, _ := toolSuccess(result)
		reply.IsError = true
		reply.StructuredContent = result
		return reply, nil, nil
	}
	return toolSuccess(result)
}

func setOptStr(dst **string, value string) {
	if value == "" {
		return
	}
	v := value
	*dst = &v
}
