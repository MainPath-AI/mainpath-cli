package apapi

type Workspace struct {
	ID                   string   `json:"id"`
	Slug                 string   `json:"slug"`
	Name                 string   `json:"name"`
	RandomHostname       *string  `json:"randomHostname"`
	Flavor               string   `json:"flavor"`
	Location             string   `json:"location,omitempty"`
	Scope                string   `json:"scope"`
	Description          *string  `json:"description"`
	ProjectID            string   `json:"projectId"`
	ProjectSlug          string   `json:"projectSlug"`
	ProjectName          string   `json:"projectName"`
	ProjectIDs           []string `json:"projectIds"`
	UserID               string   `json:"userId"`
	AssigneeName         string   `json:"assigneeName"`
	AssigneeEmail        string   `json:"assigneeEmail"`
	AssigneeUsername     string   `json:"assigneeUsername"`
	AccessHostname       *string  `json:"accessHostname"`
	WorkspaceStartURL    *string  `json:"workspaceStartUrl"`
	RemoteDevelopmentURL *string  `json:"remoteDevelopmentUrl"`
	DesktopPort          *int     `json:"desktopPort"`
	VMStarted            bool     `json:"vmStarted"`
	AgentHealthy         bool     `json:"agentHealthy"`
	CreatedAt            string   `json:"createdAt"`
	OrganizationID       string   `json:"organizationId,omitempty"`
	OrganizationName     string   `json:"organizationName,omitempty"`
	OrganizationSlug     string   `json:"organizationSlug,omitempty"`
}

type WorkspaceConnection struct {
	WorkspaceID          string  `json:"workspaceId"`
	Slug                 string  `json:"slug"`
	Name                 string  `json:"name"`
	Flavor               string  `json:"flavor"`
	Scope                string  `json:"scope"`
	Protocol             string  `json:"protocol"`
	Hostname             *string `json:"hostname"`
	Port                 int     `json:"port"`
	Ready                bool    `json:"ready"`
	ClientHint           string  `json:"clientHint"`
	RDPUsername          *string `json:"rdpUsername"`
	RDPPassword          *string `json:"rdpPassword"`
	RDPURL               *string `json:"rdpUrl"`
	CodeServerURL        *string `json:"codeServerUrl"`
	WorkspaceStartURL    *string `json:"workspaceStartUrl"`
	RemoteDevelopmentURL *string `json:"remoteDevelopmentUrl"`
	AgentHealthy         *bool   `json:"agentHealthy"`
}

type ProjectCredentialRef struct {
	ID   string `json:"id"`
	Name string `json:"name,omitempty"`
	Slug string `json:"slug,omitempty"`
	Type string `json:"type,omitempty"`
}

type ProjectMember struct {
	UserID      string `json:"userId"`
	AccessLevel string `json:"accessLevel"`
}

type ProjectRepository struct {
	ID                               string   `json:"id,omitempty"`
	Type                             string   `json:"type"`
	TechStack                        string   `json:"techStack"`
	Name                             string   `json:"name"`
	RepositoryName                   string   `json:"repositoryName,omitempty"`
	ConfigurationID                  string   `json:"configurationId,omitempty"`
	GitlabPath                       string   `json:"gitlabPath,omitempty"`
	IOSBundleID                      string   `json:"iosBundleId,omitempty"`
	AndroidBundleID                  string   `json:"androidBundleId,omitempty"`
	MacosBundleID                    string   `json:"macosBundleId,omitempty"`
	WebProdDomain                    string   `json:"webProdDomain,omitempty"`
	WebURL                           string   `json:"webUrl,omitempty"`
	WebEnabled                       *bool    `json:"webEnabled,omitempty"`
	IOSEnabled                       *bool    `json:"iosEnabled,omitempty"`
	MacosEnabled                     *bool    `json:"macosEnabled,omitempty"`
	AndroidEnabled                   *bool    `json:"androidEnabled,omitempty"`
	WindowsEnabled                   *bool    `json:"windowsEnabled,omitempty"`
	LinuxEnabled                     *bool    `json:"linuxEnabled,omitempty"`
	RedirectDomains                  []string `json:"redirectDomains,omitempty"`
	BackendURL                       string   `json:"backendUrl,omitempty"`
	BackendAdditionalDomains         []string `json:"backendAdditionalDomains,omitempty"`
	HasDatabase                      *bool    `json:"hasDatabase,omitempty"`
	SMTPEnabled                      *bool    `json:"smtpEnabled,omitempty"`
	WhitelabelComponent              *bool    `json:"whitelabelComponent,omitempty"`
	ReadAccessScope                  string   `json:"readAccessScope,omitempty"`
	PublicS3Release                  *bool    `json:"publicS3Release,omitempty"`
	MacosPublicS3Release             *bool    `json:"macosPublicS3Release,omitempty"`
	MacosSignWithDeveloperID         *bool    `json:"macosSignWithDeveloperId,omitempty"`
	MacosPublishToAppStore           *bool    `json:"macosPublishToAppStore,omitempty"`
	WindowsPublicS3Release           *bool    `json:"windowsPublicS3Release,omitempty"`
	LinuxPublicS3Release             *bool    `json:"linuxPublicS3Release,omitempty"`
	DesktopDownloadHomepageIds       []string `json:"desktopDownloadHomepageIds,omitempty"`
	AppStoreCredentialID             string   `json:"appStoreCredentialId,omitempty"`
	MacosAppStoreCredentialID        string   `json:"macosAppStoreCredentialId,omitempty"`
	PlayStoreCredentialID            string   `json:"playStoreCredentialId,omitempty"`
	MicrosoftStoreCredentialID       string   `json:"microsoftStoreCredentialId,omitempty"`
	AzureArtifactSigningCredentialID string   `json:"azureArtifactSigningCredentialId,omitempty"`
	MicrosoftStoreProductID          string   `json:"microsoftStoreProductId,omitempty"`
	FirebaseEnabled                  *bool    `json:"firebaseEnabled,omitempty"`
	GoogleFirebaseCredentialID       string   `json:"googleFirebaseCredentialId,omitempty"`
	FirebaseProjectID                string   `json:"firebaseProjectId,omitempty"`
	GCPProjectID                     string   `json:"gcpProjectId,omitempty"`
	FirebaseFolderID                 string   `json:"firebaseFolderId,omitempty"`
	FirebaseBillingAccountID         string   `json:"firebaseBillingAccountId,omitempty"`
	SentryEnabled                    *bool    `json:"sentryEnabled,omitempty"`
	SentryCredentialID               string   `json:"sentryCredentialId,omitempty"`
	SentryProjectSlug                string   `json:"sentryProjectSlug,omitempty"`
	SentryUseExistingProject         *bool    `json:"sentryUseExistingProject,omitempty"`
	AndroidKeystoreSource            string   `json:"androidKeystoreSource,omitempty"`
	AndroidKeystoreAlias             string   `json:"androidKeystoreAlias,omitempty"`
	AndroidKeystoreSha1              string   `json:"androidKeystoreSha1,omitempty"`
	AndroidKeystoreSha256            string   `json:"androidKeystoreSha256,omitempty"`
	GitImportMode                    string   `json:"gitImportMode,omitempty"`
	GitHostingMode                   string   `json:"gitHostingMode,omitempty"`
	GitCredentialID                  string   `json:"gitCredentialId,omitempty"`
	GitNamespace                     string   `json:"gitNamespace,omitempty"`
	ExternalRepositoryFullName       string   `json:"externalRepositoryFullName,omitempty"`
	ExternalHTMLURL                  string   `json:"externalHtmlUrl,omitempty"`
	ExternalCloneURL                 string   `json:"externalCloneUrl,omitempty"`
}

type ProjectGitopsGit struct {
	GitHostingMode             string  `json:"gitHostingMode,omitempty"`
	GitCredentialID            *string `json:"gitCredentialId,omitempty"`
	GitNamespace               *string `json:"gitNamespace,omitempty"`
	GitImportMode              string  `json:"gitImportMode,omitempty"`
	ExternalRepositoryFullName string  `json:"externalRepositoryFullName,omitempty"`
	ExternalHTMLURL            string  `json:"externalHtmlUrl,omitempty"`
	ExternalCloneURL           string  `json:"externalCloneUrl,omitempty"`
}

type SentryProjectSummary struct {
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	Platform string `json:"platform,omitempty"`
}

type Project struct {
	ID                       string                `json:"id"`
	Name                     string                `json:"name"`
	Slug                     string                `json:"slug"`
	Description              *string               `json:"description"`
	IconURL                  *string               `json:"iconUrl"`
	GitlabGroupID            *string               `json:"gitlabGroupId"`
	GitlabGroupPath          string                `json:"gitlabGroupPath"`
	HostingMode              string                `json:"hostingMode"`
	GitHostingMode           string                `json:"gitHostingMode"`
	GitCredentialID          *string               `json:"gitCredentialId"`
	GitNamespace             *string               `json:"gitNamespace"`
	GitopsGit                *ProjectGitopsGit     `json:"gitopsGit,omitempty"`
	K6Git                    *ProjectGitopsGit     `json:"k6Git,omitempty"`
	AccessLevel              string                `json:"accessLevel,omitempty"`
	CreatedAt                string                `json:"createdAt"`
	OrganizationID           string                `json:"organizationId,omitempty"`
	OrganizationName         string                `json:"organizationName,omitempty"`
	OrganizationSlug         string                `json:"organizationSlug,omitempty"`
	DeploymentMode           string                `json:"deploymentMode,omitempty"`
	WhitelabelVariantSchema  map[string]any        `json:"whitelabelVariantSchema,omitempty"`
	WhitelabelVariants       []map[string]any      `json:"whitelabelVariants,omitempty"`
	Repositories             []ProjectRepository   `json:"repositories,omitempty"`
	ProjectMembers           []ProjectMember       `json:"projectMembers,omitempty"`
	SentryURL                *string               `json:"sentryUrl"`
	PhpmyadminURL            *string               `json:"phpmyadminUrl"`
	UseCustomNonProdDomain   *bool                 `json:"useCustomNonProdDomain,omitempty"`
	NonProdBaseDomain        *string               `json:"nonProdBaseDomain"`
	SSHCredential            *ProjectCredentialRef `json:"sshCredential,omitempty"`
	DevSSHCredential         *ProjectCredentialRef `json:"devSshCredential,omitempty"`
	DynamicSSHCredential     *ProjectCredentialRef `json:"dynamicSshCredential,omitempty"`
	SMTPCredential           *ProjectCredentialRef `json:"smtpCredential,omitempty"`
	DeferTerraformUserAccess *bool                 `json:"deferTerraformUserAccess,omitempty"`
}

// ProjectEntity is the create/update project payload subset.
type ProjectEntity = Project

type Computer struct {
	ID                 string  `json:"id"`
	OrganizationID     string  `json:"organizationId"`
	UserID             string  `json:"userId"`
	DeviceID           string  `json:"deviceId"`
	RandomHostname     string  `json:"randomHostname"`
	DisplayName        string  `json:"displayName"`
	PublicHostname     string  `json:"publicHostname"`
	OverviewURL        string  `json:"overviewUrl"`
	TailscaleIP        *string `json:"tailscaleIp"`
	RemoteDevEnabled   bool    `json:"remoteDevEnabled"`
	PlatformAppVersion *string `json:"platformAppVersion"`
	OperatingSystem    *string `json:"operatingSystem"`
	AgentHealthy       bool    `json:"agentHealthy"`
	AgentLastSeenAt    *string `json:"agentLastSeenAt"`
	AssigneeName       string  `json:"assigneeName"`
	AssigneeEmail      string  `json:"assigneeEmail"`
	AssigneeUsername   string  `json:"assigneeUsername"`
	CanAccess          bool    `json:"canAccess"`
	CreatedAt          string  `json:"createdAt"`
}

// GitlabSync is internal API metadata for provisioning polls. Do not expose to users.
type GitlabSync struct {
	Branch         string   `json:"branch"`
	CommitID       string   `json:"commitId"`
	PipelineID     *FlexInt `json:"pipelineId"`
	PipelineWebURL *string  `json:"pipelineWebUrl"`
	PipelineName   *string  `json:"pipelineName"`
	ProjectRef     *string  `json:"projectRef"`
	FilePath       *string  `json:"filePath"`
	FilePaths      []string `json:"filePaths"`
}

type PipelineStatus struct {
	ID         FlexInt `json:"id"`
	Status     string  `json:"status"`
	Ref        string  `json:"ref"`
	SHA        string  `json:"sha"`
	WebURL     string  `json:"webUrl"`
	CreatedAt  string  `json:"createdAt"`
	UpdatedAt  string  `json:"updatedAt"`
	FinishedAt string  `json:"finishedAt"`
}

type PendingProvision struct {
	ID                       string  `json:"id"`
	UserID                   string  `json:"userId"`
	OrganizationID           *string `json:"organizationId"`
	Subject                  string  `json:"subject"`
	EntityID                 string  `json:"entityId"`
	EntityLabel              string  `json:"entityLabel"`
	UIAnchorID               string  `json:"uiAnchorId"`
	CredentialID             *string `json:"credentialId"`
	WorkspaceID              *string `json:"workspaceId"`
	ServerCredentialDeletion bool    `json:"serverCredentialDeletion"`
	PipelineID               FlexInt `json:"pipelineId"`
	PipelineWebURL           *string `json:"pipelineWebUrl"`
	ProjectRef               string  `json:"projectRef"`
	PipelineName             string  `json:"pipelineName"`
	Branch                   string  `json:"branch"`
	CommitID                 string  `json:"commitId"`
	IsEdit                   bool    `json:"isEdit"`
	IsDeletion               bool    `json:"isDeletion"`
	StartedAt                string  `json:"startedAt"`
}

type WorkspaceCreateRequest struct {
	ProjectID   *string  `json:"projectId,omitempty"`
	UserID      string   `json:"userId"`
	Flavor      string   `json:"flavor"`
	Location    *string  `json:"location,omitempty"`
	Scope       *string  `json:"scope,omitempty"`
	ProjectIDs  []string `json:"projectIds,omitempty"`
	Description *string  `json:"description,omitempty"`
}

type WorkspaceUpdateRequest struct {
	UserID         *string `json:"userId,omitempty"`
	Name           *string `json:"name,omitempty"`
	Description    *string `json:"description,omitempty"`
	AccessHostname *string `json:"accessHostname,omitempty"`
	DesktopPort    *int    `json:"desktopPort,omitempty"`
	VMStarted      *bool   `json:"vmStarted,omitempty"`
}

type ProjectMembershipAssignment struct {
	UserID      string `json:"userId"`
	AccessLevel string `json:"accessLevel"`
}

type ProjectCreateRequest struct {
	ImportRequestID            string                        `json:"importRequestId,omitempty"`
	Slug                       *string                       `json:"slug,omitempty"`
	Name                       string                        `json:"name"`
	Description                *string                       `json:"description,omitempty"`
	GitlabGroupID              *string                       `json:"gitlabGroupId,omitempty"`
	HostingMode                *string                       `json:"hostingMode,omitempty"`
	GitHostingMode             *string                       `json:"gitHostingMode,omitempty"`
	GitCredentialID            *string                       `json:"gitCredentialId,omitempty"`
	GitNamespace               *string                       `json:"gitNamespace,omitempty"`
	DockerRegistryCredentialID *string                       `json:"dockerRegistryCredentialId,omitempty"`
	GitopsGit                  *ProjectGitopsGit             `json:"gitopsGit,omitempty"`
	K6Git                      *ProjectGitopsGit             `json:"k6Git,omitempty"`
	SSHCredentialID            *string                       `json:"sshCredentialId,omitempty"`
	DevSSHCredentialID         *string                       `json:"devSshCredentialId,omitempty"`
	DynamicSSHCredentialID     *string                       `json:"dynamicSshCredentialId,omitempty"`
	SMTPCredentialID           *string                       `json:"smtpCredentialId,omitempty"`
	AppStoreCredentialID       *string                       `json:"appStoreCredentialId,omitempty"`
	PlayStoreCredentialID      *string                       `json:"playStoreCredentialId,omitempty"`
	SentryURL                  *string                       `json:"sentryUrl,omitempty"`
	PhpmyadminURL              *string                       `json:"phpmyadminUrl,omitempty"`
	UseCustomNonProdDomain     *bool                         `json:"useCustomNonProdDomain,omitempty"`
	NonProdBaseDomain          *string                       `json:"nonProdBaseDomain,omitempty"`
	Repositories               []ProjectRepository           `json:"repositories,omitempty"`
	Memberships                []ProjectMembershipAssignment `json:"memberships,omitempty"`
	DeploymentMode             *string                       `json:"deploymentMode,omitempty"`
	WhitelabelVariantSchema    map[string]any                `json:"whitelabelVariantSchema,omitempty"`
	WhitelabelVariants         []map[string]any              `json:"whitelabelVariants,omitempty"`
}

type ProjectUpdateRequest struct {
	Name                       *string                       `json:"name,omitempty"`
	Description                *string                       `json:"description,omitempty"`
	GitlabGroupID              *string                       `json:"gitlabGroupId,omitempty"`
	HostingMode                *string                       `json:"hostingMode,omitempty"`
	GitHostingMode             *string                       `json:"gitHostingMode,omitempty"`
	GitCredentialID            *string                       `json:"gitCredentialId,omitempty"`
	GitNamespace               *string                       `json:"gitNamespace,omitempty"`
	DockerRegistryCredentialID *string                       `json:"dockerRegistryCredentialId,omitempty"`
	GitopsGit                  *ProjectGitopsGit             `json:"gitopsGit,omitempty"`
	K6Git                      *ProjectGitopsGit             `json:"k6Git,omitempty"`
	SSHCredentialID            *string                       `json:"sshCredentialId,omitempty"`
	DevSSHCredentialID         *string                       `json:"devSshCredentialId,omitempty"`
	DynamicSSHCredentialID     *string                       `json:"dynamicSshCredentialId,omitempty"`
	SMTPCredentialID           *string                       `json:"smtpCredentialId,omitempty"`
	AppStoreCredentialID       *string                       `json:"appStoreCredentialId,omitempty"`
	PlayStoreCredentialID      *string                       `json:"playStoreCredentialId,omitempty"`
	SentryURL                  *string                       `json:"sentryUrl,omitempty"`
	PhpmyadminURL              *string                       `json:"phpmyadminUrl,omitempty"`
	UseCustomNonProdDomain     *bool                         `json:"useCustomNonProdDomain,omitempty"`
	NonProdBaseDomain          *string                       `json:"nonProdBaseDomain,omitempty"`
	Repositories               []ProjectRepository           `json:"repositories,omitempty"`
	Memberships                []ProjectMembershipAssignment `json:"memberships,omitempty"`
	DeploymentMode             *string                       `json:"deploymentMode,omitempty"`
	WhitelabelVariantSchema    map[string]any                `json:"whitelabelVariantSchema,omitempty"`
	WhitelabelVariants         []map[string]any              `json:"whitelabelVariants,omitempty"`
}

type ComputerUpdateRequest struct {
	DisplayName      *string `json:"displayName,omitempty"`
	RemoteDevEnabled *bool   `json:"remoteDevEnabled,omitempty"`
}

type OrganizationSummary struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
	Name string `json:"name"`
}

type OrganizationCredentialLinkedProject struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type OrganizationCredential struct {
	ID                   string                                `json:"id"`
	Type                 string                                `json:"type"`
	Slug                 string                                `json:"slug"`
	Name                 string                                `json:"name"`
	Description          *string                               `json:"description"`
	MonitorEnabled       bool                                  `json:"monitorEnabled"`
	FirewallEnabled      bool                                  `json:"firewallEnabled"`
	FirewallAllowedCidrs []string                              `json:"firewallAllowedCidrs"`
	TunnelID             string                                `json:"tunnelId,omitempty"`
	TunnelSlug           string                                `json:"tunnelSlug,omitempty"`
	TunnelName           string                                `json:"tunnelName,omitempty"`
	TunnelType           string                                `json:"tunnelType,omitempty"`
	Configuration        map[string]any                        `json:"configuration,omitempty"`
	LinkedProjects       []OrganizationCredentialLinkedProject `json:"linkedProjects,omitempty"`
}

type OrganizationInvitation struct {
	ID     string `json:"id"`
	Email  string `json:"email"`
	Role   string `json:"role"`
	Status string `json:"status,omitempty"`
}

type OrganizationMember struct {
	ID     string `json:"id"`
	UserID string `json:"userId"`
	Role   string `json:"role"`
	Email  string `json:"email,omitempty"`
	Name   string `json:"name,omitempty"`
}

type Organization struct {
	ID          string                   `json:"id"`
	Slug        string                   `json:"slug"`
	Name        string                   `json:"name"`
	Description *string                  `json:"description"`
	Credentials []OrganizationCredential `json:"credentials,omitempty"`
	Memberships []OrganizationMember     `json:"memberships,omitempty"`
	Invitations []OrganizationInvitation `json:"invitations,omitempty"`
	CreatedAt   string                   `json:"createdAt,omitempty"`
}

type OrganizationCreateRequest struct {
	Name        string  `json:"name"`
	Slug        *string `json:"slug,omitempty"`
	Description *string `json:"description,omitempty"`
}

type OrganizationUpdateRequest struct {
	Name        *string `json:"name,omitempty"`
	Description *string `json:"description,omitempty"`
}

type CredentialCreateRequest struct {
	Type          string            `json:"type"`
	Slug          string            `json:"slug"`
	Name          string            `json:"name"`
	Description   *string           `json:"description,omitempty"`
	Configuration map[string]string `json:"configuration"`
}

type CredentialUpdateRequest struct {
	Name          *string           `json:"name,omitempty"`
	Description   *string           `json:"description,omitempty"`
	Configuration map[string]string `json:"configuration,omitempty"`
}

type InvitationCreateRequest struct {
	Email string  `json:"email"`
	Role  *string `json:"role,omitempty"`
}

type RoleUpdateRequest struct {
	Role string `json:"role"`
}
