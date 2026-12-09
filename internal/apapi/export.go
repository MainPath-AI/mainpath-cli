package apapi

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"
)

type ProjectExportSecrets struct {
	BackupAccessMode        string  `json:"backupAccessMode"`
	BackupBasicAuthUser     *string `json:"backupBasicAuthUser"`
	BackupBasicAuthPassword *string `json:"backupBasicAuthPassword"`
}

type ProjectExportZipDelivery struct {
	SentTo    string `json:"sentTo"`
	Filename  string `json:"filename"`
	ExpiresAt string `json:"expiresAt"`
}

type MonitoringAlert struct {
	ID             string  `json:"id"`
	CredentialID   string  `json:"credentialId"`
	BeszelSystemID *string `json:"beszelSystemId,omitempty"`
	AlertName      string  `json:"alertName"`
	Severity       string  `json:"severity"`
	Status         string  `json:"status"`
	Message        *string `json:"message,omitempty"`
	TriggeredAt    string  `json:"triggeredAt"`
	ResolvedAt     *string `json:"resolvedAt,omitempty"`
}

func (c *Client) ListMonitoringAlerts(organizationID string) ([]MonitoringAlert, error) {
	var out struct {
		Alerts []MonitoringAlert `json:"alerts"`
	}
	path := fmt.Sprintf("/my/organizations/%s/monitoring-alerts", url.PathEscape(organizationID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out.Alerts, nil
}

type GitopsConfigEnvironment struct {
	ID            string `json:"id"`
	Label         string `json:"label"`
	HasCustomYaml bool   `json:"hasCustomYaml"`
}

type GitopsCustomYaml struct {
	Environment            string                    `json:"environment"`
	AdditionalEnvVariables map[string]string         `json:"additionalEnvVariables"`
	SystemConfiguration    GitopsSystemConfiguration `json:"systemConfiguration"`
	RawYaml                string                    `json:"rawYaml,omitempty"`
	LastCommitShortID      string                    `json:"lastCommitShortId,omitempty"`
	LastCommitWebURL       string                    `json:"lastCommitWebUrl,omitempty"`
}

type GitopsSystemConfiguration struct {
	General                map[string]string `json:"general"`
	MySQL                  map[string]string `json:"mysql"`
	SMTP                   map[string]string `json:"smtp"`
	AdditionalEnvVariables map[string]string `json:"additionalEnvVariables"`
}

type AndroidKeystoreDownload struct {
	Filename         string  `json:"filename"`
	KeystoreBase64   string  `json:"keystoreBase64"`
	KeystorePassword string  `json:"keystorePassword"`
	KeyAlias         string  `json:"keyAlias"`
	KeyPassword      string  `json:"keyPassword,omitempty"`
	SHA1             *string `json:"sha1"`
	SHA256           *string `json:"sha256"`
}

func (c *Client) GetCredentialConfiguration(organizationID, credentialID string) (map[string]string, error) {
	var out struct {
		Configuration map[string]any `json:"configuration"`
	}
	path := fmt.Sprintf(
		"/my/organizations/%s/credentials/%s/configuration",
		url.PathEscape(organizationID),
		url.PathEscape(credentialID),
	)
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	result := map[string]string{}
	for key, value := range out.Configuration {
		text := stringifyExportValue(value)
		if strings.TrimSpace(key) == "" || strings.TrimSpace(text) == "" {
			continue
		}
		result[key] = text
	}
	return result, nil
}

func (c *Client) GetProjectExportSecrets(projectID string) (*ProjectExportSecrets, error) {
	var out ProjectExportSecrets
	path := fmt.Sprintf("/my/projects/%s/export-secrets", url.PathEscape(projectID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) GetProjectDatabaseSchema(projectID string) (json.RawMessage, error) {
	var out json.RawMessage
	path := fmt.Sprintf("/my/projects/%s/database-schema", url.PathEscape(projectID))
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func (c *Client) ListProjectGitopsEnvironments(projectID string) ([]GitopsConfigEnvironment, error) {
	var raw json.RawMessage
	path := fmt.Sprintf("/my/projects/%s/gitops-config/environments", url.PathEscape(projectID))
	if err := c.do("GET", path, nil, &raw); err != nil {
		return nil, err
	}
	var list []GitopsConfigEnvironment
	if err := json.Unmarshal(raw, &list); err == nil {
		return list, nil
	}
	var wrapped struct {
		Environments []GitopsConfigEnvironment `json:"environments"`
	}
	if err := json.Unmarshal(raw, &wrapped); err != nil {
		return nil, err
	}
	return wrapped.Environments, nil
}

func (c *Client) GetProjectGitopsCustomYaml(projectID, environment string) (*GitopsCustomYaml, error) {
	var out GitopsCustomYaml
	path := fmt.Sprintf(
		"/my/projects/%s/gitops-config/%s/custom-yaml",
		url.PathEscape(projectID),
		url.PathEscape(environment),
	)
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) DownloadProjectRepositoryArchive(projectID, repositoryName string) ([]byte, error) {
	path := fmt.Sprintf(
		"/my/projects/%s/repositories/%s/archive",
		url.PathEscape(projectID),
		url.PathEscape(repositoryName),
	)
	return c.doRaw("GET", path)
}

func (c *Client) DownloadAndroidKeystore(projectID, frontendConfigurationID, variantID string) (*AndroidKeystoreDownload, error) {
	query := url.Values{}
	query.Set("frontendConfigurationId", frontendConfigurationID)
	if strings.TrimSpace(variantID) != "" {
		query.Set("variantId", variantID)
	}
	path := fmt.Sprintf("/my/projects/%s/android-keystores?%s", url.PathEscape(projectID), query.Encode())
	var out AndroidKeystoreDownload
	if err := c.do("GET", path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) UploadProjectExportZip(projectID string, zip []byte, filename string, recipientEmail, language, message string, notifyOnDownload, encrypted bool) (*ProjectExportZipDelivery, error) {
	fields := map[string]string{
		"notifyOnDownload": strconv.FormatBool(notifyOnDownload),
		"encrypted":        strconv.FormatBool(encrypted),
	}
	if strings.TrimSpace(recipientEmail) != "" {
		fields["recipientEmail"] = strings.TrimSpace(recipientEmail)
	}
	if strings.TrimSpace(language) != "" {
		fields["language"] = strings.TrimSpace(language)
	}
	if strings.TrimSpace(message) != "" {
		fields["message"] = strings.TrimSpace(message)
	}
	path := fmt.Sprintf("/my/projects/%s/export-zip", url.PathEscape(projectID))
	var out ProjectExportZipDelivery
	if err := c.doMultipart(path, fields, "file", filename, zip, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func stringifyExportValue(value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case json.Number:
		return typed.String()
	default:
		encoded, err := json.Marshal(typed)
		if err != nil {
			return fmt.Sprint(typed)
		}
		return string(encoded)
	}
}
