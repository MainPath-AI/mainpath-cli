package projectexport

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/projectclone"
)

type Options struct {
	RecipientEmail   string
	Language         string
	Message          string
	Encrypted        bool
	NotifyOnDownload bool
	IncludeCode      bool
	IncludeSecrets   bool
	IncludeLoadTests bool
	WorkspaceRoot    string
	GitToken         string
	OutPath          string
	Progress         func(string)
}

type Result struct {
	ProjectID    string   `json:"projectId"`
	ProjectName  string   `json:"projectName"`
	Filename     string   `json:"filename"`
	SentTo       string   `json:"sentTo"`
	ExpiresAt    string   `json:"expiresAt"`
	Encrypted    bool     `json:"encrypted"`
	Bytes        int      `json:"bytes"`
	OutPath      string   `json:"outPath,omitempty"`
	Repositories []string `json:"repositories,omitempty"`
	Warnings     []string `json:"warnings,omitempty"`
}

func ExportEmail(client *apapi.Client, project *apapi.Project, opts Options) (*Result, error) {
	if client == nil || project == nil {
		return nil, fmt.Errorf("project is required")
	}
	to := strings.TrimSpace(opts.RecipientEmail)
	if to == "" {
		return nil, fmt.Errorf("--to is required")
	}
	progress := opts.Progress
	if progress == nil {
		progress = func(string) {}
	}

	result := &Result{
		ProjectID:   project.ID,
		ProjectName: project.Name,
		Filename:    ZipFilename(project.Slug),
		Encrypted:   opts.Encrypted,
	}

	progress("Lade Organisation und Clone-URLs")
	org, err := client.GetOrganization(project.OrganizationID)
	if err != nil {
		result.Warnings = append(result.Warnings, fmt.Sprintf("organisation: %v", err))
		org = &apapi.Organization{ID: project.OrganizationID, Slug: project.OrganizationSlug, Name: project.OrganizationName}
	}
	clonePayload, err := client.GetProjectCloneRepositories(project.ID)
	if err != nil {
		return nil, fmt.Errorf("clone repositories: %w", err)
	}

	entries := []ZipEntry{}
	if opts.IncludeSecrets {
		secretEntries, warnings := collectSecrets(client, project, org, progress)
		entries = append(entries, secretEntries...)
		result.Warnings = append(result.Warnings, warnings...)
	}

	if schema, err := client.GetProjectDatabaseSchema(project.ID); err == nil && len(schema) > 0 && string(schema) != "{}" {
		entries = append(entries, ZipEntry{Path: schemaZipEntry, Bytes: prettyJSON(schema)})
	}

	alertEntries, alertWarnings := collectMonitoringAlerts(client, project, org, progress)
	entries = append(entries, alertEntries...)
	result.Warnings = append(result.Warnings, alertWarnings...)

	if opts.IncludeLoadTests {
		loadEntries, warnings := collectLoadTests(client, project.ID, progress)
		entries = append(entries, loadEntries...)
		result.Warnings = append(result.Warnings, warnings...)
	}

	if opts.IncludeCode {
		tokens := collectGitTokens(client, project, org, opts.GitToken)
		workspaceRoot := strings.TrimSpace(opts.WorkspaceRoot)
		if workspaceRoot == "" {
			if root, err := projectclone.DefaultWorkspaceRoot(); err == nil {
				workspaceRoot = root
			}
		}
		for _, repo := range clonePayload.Repositories {
			if !repo.IsValid() {
				continue
			}
			data, source, err := downloadCodeArchive(client, project, repo, workspaceRoot, tokens, progress)
			if err != nil {
				result.Warnings = append(result.Warnings, fmt.Sprintf("code %s: %v", repo.Name, err))
				continue
			}
			if len(data) == 0 {
				continue
			}
			entries = append(entries, ZipEntry{Path: CodeArchivePath(repo.Name), Bytes: data})
			result.Repositories = append(result.Repositories, repo.Name+" ("+source+")")
		}
		if data, err := client.DownloadProjectRepositoryArchive(project.ID, "e2e-tests"); err == nil && len(data) > 0 {
			entries = append(entries, ZipEntry{Path: CodeArchivePath("e2e-tests"), Bytes: data})
			result.Repositories = append(result.Repositories, "e2e-tests (api)")
		}
	}

	readme := buildReadme(project, org, result, opts)
	entries = append(entries, ZipEntry{Path: readmeZipEntry, Bytes: []byte(readme)})
	if meta, err := json.MarshalIndent(projectMetadata(project, org, clonePayload), "", "  "); err == nil {
		entries = append(entries, ZipEntry{Path: projectJSONZipEntry, Bytes: append(meta, '\n')})
	}

	progress("Packe ZIP")
	zipBytes, err := EncodeZip(entries)
	if err != nil {
		return nil, err
	}
	result.Bytes = len(zipBytes)

	if out := strings.TrimSpace(opts.OutPath); out != "" {
		if err := os.WriteFile(out, zipBytes, 0o600); err != nil {
			return nil, fmt.Errorf("write --out: %w", err)
		}
		result.OutPath = out
	}

	progress("Sende E-Mail")
	language := strings.TrimSpace(opts.Language)
	if language == "" {
		language = "de"
	}
	delivery, err := client.UploadProjectExportZip(
		project.ID,
		zipBytes,
		result.Filename,
		to,
		language,
		opts.Message,
		opts.NotifyOnDownload,
		opts.Encrypted,
	)
	if err != nil {
		return result, err
	}
	result.SentTo = delivery.SentTo
	result.ExpiresAt = delivery.ExpiresAt
	if delivery.Filename != "" {
		result.Filename = delivery.Filename
	}
	return result, nil
}

func collectSecrets(client *apapi.Client, project *apapi.Project, org *apapi.Organization, progress func(string)) ([]ZipEntry, []string) {
	progress("Lade Secrets")
	var warnings []string
	credentials := linkedCredentials(project, org)
	secretValues := map[string]map[string]string{}
	for _, credential := range credentials {
		cfg, err := client.GetCredentialConfiguration(project.OrganizationID, credential.ID)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("credential %s: %v", credential.Slug, err))
			continue
		}
		secretValues[credential.ID] = cfg
	}
	entries := BuildSecretEntries(credentials, secretValues)

	gitopsEntries, gitopsWarnings := collectGitopsSecrets(client, project.ID)
	entries = append(entries, gitopsEntries...)
	warnings = append(warnings, gitopsWarnings...)

	if backup, err := client.GetProjectExportSecrets(project.ID); err == nil && backup != nil {
		files := []struct{ Path, Value string }{}
		if backup.BackupBasicAuthPassword != nil && strings.TrimSpace(*backup.BackupBasicAuthPassword) != "" {
			files = append(files, struct{ Path, Value string }{backupPasswordPath, *backup.BackupBasicAuthPassword})
			if backup.BackupBasicAuthUser != nil {
				files = append(files, struct{ Path, Value string }{backupUserPath, *backup.BackupBasicAuthUser})
			}
		}
		entries = append(entries, BuildTextSecretEntries(files)...)
	}

	keystoreEntries, keystoreWarnings := collectAndroidKeystores(client, project, credentials)
	entries = append(entries, keystoreEntries...)
	warnings = append(warnings, keystoreWarnings...)
	return entries, warnings
}

func collectMonitoringAlerts(client *apapi.Client, project *apapi.Project, org *apapi.Organization, progress func(string)) ([]ZipEntry, []string) {
	progress("Lade Monitoring-Alarme")
	if org == nil || strings.TrimSpace(org.ID) == "" {
		return BuildMonitoringAlertEntries(nil), nil
	}
	alerts, err := client.ListMonitoringAlerts(org.ID)
	if err != nil {
		return BuildMonitoringAlertEntries(nil), []string{fmt.Sprintf("monitoring alerts: %v", err)}
	}
	serverNames := projectServerCredentialNames(project, org)
	filtered := make([]MonitoringAlertExport, 0, len(alerts))
	for _, alert := range alerts {
		name, ok := serverNames[strings.TrimSpace(alert.CredentialID)]
		if !ok {
			continue
		}
		filtered = append(filtered, MonitoringAlertExport{
			ID:             alert.ID,
			CredentialID:   alert.CredentialID,
			BeszelSystemID: deref(alert.BeszelSystemID),
			AlertName:      alert.AlertName,
			Severity:       alert.Severity,
			Status:         alert.Status,
			Message:        deref(alert.Message),
			TriggeredAt:    alert.TriggeredAt,
			ResolvedAt:     deref(alert.ResolvedAt),
			ServerName:     name,
		})
	}
	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].TriggeredAt > filtered[j].TriggeredAt
	})
	if len(filtered) > alertsExportLimit {
		filtered = filtered[:alertsExportLimit]
	}
	return BuildMonitoringAlertEntries(filtered), nil
}

func projectServerCredentialNames(project *apapi.Project, org *apapi.Organization) map[string]string {
	names := map[string]string{}
	add := func(ref *apapi.ProjectCredentialRef) {
		if ref == nil || strings.TrimSpace(ref.ID) == "" {
			return
		}
		names[ref.ID] = firstNonEmpty(ref.Name, ref.Slug, ref.ID)
	}
	add(project.SSHCredential)
	add(project.DevSSHCredential)
	add(project.DynamicSSHCredential)
	if org != nil {
		for _, credential := range org.Credentials {
			if !apapi.IsServerCredentialType(credential.Type) {
				continue
			}
			linked := false
			for _, item := range credential.LinkedProjects {
				if item.ID == project.ID || item.Slug == project.Slug || item.Name == project.Name {
					linked = true
					break
				}
			}
			if !linked {
				continue
			}
			if _, exists := names[credential.ID]; !exists {
				names[credential.ID] = firstNonEmpty(credential.Name, credential.Slug, credential.ID)
			}
		}
	}
	return names
}

func collectGitopsSecrets(client *apapi.Client, projectID string) ([]ZipEntry, []string) {
	envs, err := client.ListProjectGitopsEnvironments(projectID)
	if err != nil {
		return nil, []string{fmt.Sprintf("gitops environments: %v", err)}
	}
	files := []struct{ Path, Value string }{}
	var warnings []string
	for _, env := range envs {
		yaml, err := client.GetProjectGitopsCustomYaml(projectID, env.ID)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("gitops %s: %v", env.ID, err))
			continue
		}
		environment := strings.TrimSpace(yaml.Environment)
		if environment == "" {
			environment = env.ID
		}
		vars := map[string]string{}
		for key, value := range yaml.SystemConfiguration.AdditionalEnvVariables {
			vars[key] = value
		}
		for key, value := range yaml.AdditionalEnvVariables {
			vars[key] = value
		}
		for key, value := range vars {
			files = append(files, struct{ Path, Value string }{
				Path:  BackendEnvSecretPath(environment, key),
				Value: value,
			})
		}
		if password := strings.TrimSpace(yaml.SystemConfiguration.MySQL["password"]); password != "" {
			files = append(files, struct{ Path, Value string }{
				Path:  BackendDatabasePasswordPath(environment),
				Value: password,
			})
		}
	}
	return BuildTextSecretEntries(files), warnings
}

func collectAndroidKeystores(client *apapi.Client, project *apapi.Project, credentials []CredentialRef) ([]ZipEntry, []string) {
	directories := SecretDirectories(credentials)
	playCount := map[string]int{}
	for _, repo := range project.Repositories {
		if !hasImportedAndroidKeystore(repo) {
			continue
		}
		playID := strings.TrimSpace(repo.PlayStoreCredentialID)
		if playID != "" {
			playCount[playID]++
		}
	}
	var entries []ZipEntry
	var warnings []string
	for _, repo := range project.Repositories {
		if !hasImportedAndroidKeystore(repo) {
			continue
		}
		configurationID := strings.TrimSpace(repo.ConfigurationID)
		if configurationID == "" {
			continue
		}
		downloaded, err := client.DownloadAndroidKeystore(project.ID, configurationID, "")
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("keystore %s: %v", repo.Name, err))
			continue
		}
		raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(downloaded.KeystoreBase64))
		if err != nil || len(raw) == 0 {
			continue
		}
		playID := strings.TrimSpace(repo.PlayStoreCredentialID)
		directory := directories[playID]
		repoStem := firstNonEmpty(repo.RepositoryName, repo.Name, repo.ConfigurationID, "app")
		if directory == "" {
			directory = SecretDirectory(repoStem, repo.ConfigurationID, "android_keystore", repo.Name)
		}
		prefix := ""
		if playID != "" && playCount[playID] > 1 {
			prefix = repoStem
		}
		sha1, sha256 := "", ""
		if downloaded.SHA1 != nil {
			sha1 = *downloaded.SHA1
		}
		if downloaded.SHA256 != nil {
			sha256 = *downloaded.SHA256
		}
		entries = append(entries, BuildAndroidKeystoreEntries(
			directory,
			raw,
			downloaded.KeystorePassword,
			downloaded.KeyAlias,
			downloaded.KeyPassword,
			sha1,
			sha256,
			prefix,
		)...)
	}
	return entries, warnings
}

func collectLoadTests(client *apapi.Client, projectID string, progress func(string)) ([]ZipEntry, []string) {
	progress("Lade Lasttests")
	overview, err := client.ListProjectLoadTests(projectID)
	if err != nil {
		return nil, []string{fmt.Sprintf("load tests: %v", err)}
	}
	var entries []ZipEntry
	var warnings []string
	count := 0
	for _, run := range overview.Runs {
		if !run.HasReport || count >= 10 {
			continue
		}
		detailed, err := client.GetProjectLoadTestReport(projectID, run.ID)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("load test %s: %v", run.ID, err))
			continue
		}
		count++
		folder := fmt.Sprintf("load-tests/%s/%s", firstNonEmpty(run.Environment, "default"), run.ID)
		if detailed.SummaryJSON != nil && strings.TrimSpace(*detailed.SummaryJSON) != "" {
			entries = append(entries, ZipEntry{Path: folder + "/summary.json", Bytes: []byte(*detailed.SummaryJSON)})
		}
		if detailed.ReportHTML != nil && strings.TrimSpace(*detailed.ReportHTML) != "" {
			entries = append(entries, ZipEntry{Path: folder + "/report.html", Bytes: []byte(*detailed.ReportHTML)})
		}
	}
	return entries, warnings
}

func collectGitTokens(client *apapi.Client, project *apapi.Project, org *apapi.Organization, explicit string) hostTokenMap {
	tokens := hostTokenMap{}
	if trimmed := strings.TrimSpace(explicit); trimmed != "" {
		tokens["gitlab.com"] = trimmed
	}
	if token := strings.TrimSpace(os.Getenv("AP_GIT_TOKEN")); token != "" {
		tokens["gitlab.com"] = token
	}
	if credID := strings.TrimSpace(deref(project.GitCredentialID)); credID != "" {
		if cfg, err := client.GetCredentialConfiguration(project.OrganizationID, credID); err == nil {
			if authToken := strings.TrimSpace(cfg["authToken"]); authToken != "" {
				host := "gitlab.com"
				if base := strings.TrimSpace(cfg["baseUrl"]); base != "" {
					if parsedHost := hostOf(base); parsedHost != "" {
						host = parsedHost
					}
				}
				tokens[strings.ToLower(host)] = authToken
			}
		}
	}
	if gl, err := client.GetGitlabPublicConfig(); err == nil && gl != nil {
		if host, err := projectclone.GitlabHost(gl.WebOrigin); err == nil {
			if token, err := projectclone.LoadLocalGitAccessTokenForHost(host); err == nil && token != "" {
				tokens[strings.ToLower(host)] = token
			}
			if _, ok := tokens[strings.ToLower(host)]; !ok {
				if token, err := projectclone.ResolveGitAccessToken(client, gl.WebOrigin, explicit); err == nil {
					tokens[strings.ToLower(host)] = token
				}
			}
		}
	}
	if token, err := projectclone.LoadLocalGitAccessTokenForHost("gitlab.com"); err == nil && token != "" {
		if _, ok := tokens["gitlab.com"]; !ok {
			tokens["gitlab.com"] = token
		}
	}
	_ = org
	return tokens
}

func linkedCredentials(project *apapi.Project, org *apapi.Organization) []CredentialRef {
	byID := map[string]CredentialRef{}
	add := func(id, typ, slug, name string) {
		id = strings.TrimSpace(id)
		if id == "" {
			return
		}
		if _, exists := byID[id]; exists {
			return
		}
		byID[id] = CredentialRef{ID: id, Type: typ, Slug: slug, Name: name}
	}
	addRef := func(ref *apapi.ProjectCredentialRef) {
		if ref == nil {
			return
		}
		add(ref.ID, ref.Type, ref.Slug, ref.Name)
	}
	addRef(project.SSHCredential)
	addRef(project.DevSSHCredential)
	addRef(project.DynamicSSHCredential)
	addRef(project.SMTPCredential)
	add(deref(project.GitCredentialID), "gitlab", "", "GitLab")
	for _, repo := range project.Repositories {
		add(repo.AppStoreCredentialID, "app_store", "", repo.Name+" App Store")
		add(repo.MacosAppStoreCredentialID, "app_store", "", repo.Name+" macOS App Store")
		add(repo.PlayStoreCredentialID, "play_store", "", repo.Name+" Play Store")
		add(repo.MicrosoftStoreCredentialID, "microsoft_store", "", repo.Name+" Microsoft Store")
		add(repo.AzureArtifactSigningCredentialID, "azure_artifact_signing", "", repo.Name+" Azure Signing")
		add(repo.GoogleFirebaseCredentialID, "google_firebase", "", repo.Name+" Firebase")
		add(repo.SentryCredentialID, "sentry", "", repo.Name+" Sentry")
		add(repo.GitCredentialID, "gitlab", repo.GitNamespace, repo.Name+" Git")
	}
	if org != nil {
		for _, credential := range org.Credentials {
			if existing, ok := byID[credential.ID]; ok {
				existing.Type = firstNonEmpty(existing.Type, credential.Type)
				existing.Slug = firstNonEmpty(existing.Slug, credential.Slug)
				existing.Name = firstNonEmpty(existing.Name, credential.Name)
				byID[credential.ID] = existing
				continue
			}
			if credentialLinkedToProject(credential, project) {
				add(credential.ID, credential.Type, credential.Slug, credential.Name)
			}
		}
	}
	out := make([]CredentialRef, 0, len(byID))
	for _, credential := range byID {
		if org != nil {
			for _, row := range org.Credentials {
				if row.ID == credential.ID {
					credential.Type = firstNonEmpty(credential.Type, row.Type)
					credential.Slug = firstNonEmpty(credential.Slug, row.Slug)
					credential.Name = firstNonEmpty(credential.Name, row.Name)
				}
			}
		}
		out = append(out, credential)
	}
	return out
}

func credentialLinkedToProject(credential apapi.OrganizationCredential, project *apapi.Project) bool {
	for _, linked := range credential.LinkedProjects {
		if linked.ID == project.ID || linked.Slug == project.Slug || linked.Name == project.Name {
			return true
		}
	}
	return false
}

func hasImportedAndroidKeystore(repo apapi.ProjectRepository) bool {
	if repo.AndroidEnabled == nil || !*repo.AndroidEnabled {
		return false
	}
	return strings.TrimSpace(repo.AndroidKeystoreSource) == "imported" && strings.TrimSpace(repo.ConfigurationID) != ""
}

func projectMetadata(project *apapi.Project, org *apapi.Organization, clone *apapi.ProjectCloneRepositoriesPayload) map[string]any {
	repos := []map[string]any{}
	for _, repo := range project.Repositories {
		repos = append(repos, map[string]any{
			"name":                 repo.Name,
			"repositoryName":       repo.RepositoryName,
			"type":                 repo.Type,
			"techStack":            repo.TechStack,
			"gitHostingMode":       repo.GitHostingMode,
			"externalHtmlUrl":      repo.ExternalHTMLURL,
			"externalCloneUrl":     repo.ExternalCloneURL,
			"webUrl":               repo.WebURL,
			"backendUrl":           repo.BackendURL,
			"sentryProjectSlug":    repo.SentryProjectSlug,
			"sentryUseExisting":    repo.SentryUseExistingProject,
			"androidKeystoreAlias": repo.AndroidKeystoreAlias,
		})
	}
	cloneRepos := []map[string]any{}
	if clone != nil {
		for _, repo := range clone.Repositories {
			cloneRepos = append(cloneRepos, map[string]any{
				"name":     repo.Name,
				"cloneUrl": repo.CloneURL,
				"source":   repo.Source,
			})
		}
	}
	return map[string]any{
		"exportedAt":        time.Now().UTC().Format(time.RFC3339),
		"id":                project.ID,
		"name":              project.Name,
		"slug":              project.Slug,
		"organization":      map[string]any{"id": project.OrganizationID, "slug": project.OrganizationSlug, "name": project.OrganizationName},
		"hostingMode":       project.HostingMode,
		"gitHostingMode":    project.GitHostingMode,
		"gitNamespace":      project.GitNamespace,
		"gitops":            project.GitopsGit,
		"k6":                project.K6Git,
		"nonProdBaseDomain": project.NonProdBaseDomain,
		"repositories":      repos,
		"cloneRepositories": cloneRepos,
		"generatedBy":       "mp platform projects export-email",
		"organizationName":  orgName(org, project),
	}
}

func buildReadme(project *apapi.Project, org *apapi.Organization, result *Result, opts Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# Projekt-Export: %s\n\n", project.Name)
	fmt.Fprintf(&b, "Erstellt am %s mit `mp platform projects export-email`.\n\n", time.Now().Format("2006-01-02 15:04 MST"))
	fmt.Fprintf(&b, "- Organisation: %s\n", orgName(org, project))
	fmt.Fprintf(&b, "- Git-Hosting: %s\n", firstNonEmpty(project.GitHostingMode, "platform"))
	if project.GitopsGit != nil && strings.TrimSpace(project.GitopsGit.ExternalHTMLURL) != "" {
		fmt.Fprintf(&b, "- GitOps: %s\n", project.GitopsGit.ExternalHTMLURL)
	}
	if project.K6Git != nil && strings.TrimSpace(project.K6Git.ExternalHTMLURL) != "" {
		fmt.Fprintf(&b, "- k6-tests: %s\n", project.K6Git.ExternalHTMLURL)
	}
	fmt.Fprintf(&b, "- ZIP-Verschlüsselung: %v (Windows-Explorer-kompatibel, kein AES)\n", opts.Encrypted)
	fmt.Fprintf(&b, "\n## Inhalt\n\n")
	fmt.Fprintf(&b, "- `project.json` — Metadaten ohne Secret-Werte\n")
	fmt.Fprintf(&b, "- `secrets/` — Klartext-Zugänge, Keystores, GitOps-Env, Backup-Basic-Auth\n")
	fmt.Fprintf(&b, "- `code/` — Repository-Archive (bevorzugt Clone-URL / gitlab.com, sonst lokale Kopie, sonst Plattform-API)\n")
	fmt.Fprintf(&b, "- `load-tests/` — k6-Reports, sofern vorhanden\n")
	fmt.Fprintf(&b, "- `monitoring/alerts.json` und `monitoring/alerts.md` — letzte Beszel-Alarme der Projektserver\n")
	fmt.Fprintf(&b, "- `database-schema.json` — sofern ein Backend-Schema lesbar ist\n")
	fmt.Fprintf(&b, "\nDas ausführliche PDF der Web-Oberfläche ist in diesem CLI-Export nicht enthalten.\n")
	if len(result.Repositories) > 0 {
		fmt.Fprintf(&b, "\n## Code-Archive\n\n")
		for _, name := range result.Repositories {
			fmt.Fprintf(&b, "- %s\n", name)
		}
	}
	if len(result.Warnings) > 0 {
		fmt.Fprintf(&b, "\n## Hinweise\n\n")
		for _, warning := range result.Warnings {
			fmt.Fprintf(&b, "- %s\n", warning)
		}
	}
	return b.String()
}

func prettyJSON(raw json.RawMessage) []byte {
	var parsed any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return append(append([]byte{}, raw...), '\n')
	}
	encoded, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return append(append([]byte{}, raw...), '\n')
	}
	return append(encoded, '\n')
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func orgName(org *apapi.Organization, project *apapi.Project) string {
	if org != nil && strings.TrimSpace(org.Name) != "" {
		return org.Name
	}
	return project.OrganizationName
}
