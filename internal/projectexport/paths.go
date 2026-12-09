package projectexport

import (
	"bytes"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

const (
	readmeZipEntry         = "project-export.md"
	schemaZipEntry         = "database-schema.json"
	projectJSONZipEntry    = "project.json"
	alertsJSONZipEntry     = "monitoring/alerts.json"
	alertsMarkdownZipEntry = "monitoring/alerts.md"
	alertsExportLimit      = 50
	secretsDirectory       = "secrets"
	codeDirectory          = "code"
	backupPasswordPath     = "secrets/backups/password.txt"
	backupUserPath         = "secrets/backups/user.txt"
)

type ZipEntry struct {
	Path  string
	Bytes []byte
}

type MonitoringAlertExport struct {
	ID             string `json:"id"`
	CredentialID   string `json:"credentialId"`
	BeszelSystemID string `json:"beszelSystemId,omitempty"`
	AlertName      string `json:"alertName"`
	Severity       string `json:"severity"`
	Status         string `json:"status"`
	Message        string `json:"message,omitempty"`
	TriggeredAt    string `json:"triggeredAt"`
	ResolvedAt     string `json:"resolvedAt,omitempty"`
	ServerName     string `json:"serverName,omitempty"`
}

func BuildMonitoringAlertEntries(alerts []MonitoringAlertExport) []ZipEntry {
	if alerts == nil {
		alerts = []MonitoringAlertExport{}
	}
	encoded, err := json.MarshalIndent(alerts, "", "  ")
	if err != nil {
		encoded = []byte("[]\n")
	} else {
		encoded = append(encoded, '\n')
	}
	var md strings.Builder
	md.WriteString("# Beszel alerts\n\n")
	if len(alerts) == 0 {
		md.WriteString("No alerts for the project servers.\n\n")
	} else {
		for _, alert := range alerts {
			title := strings.TrimSpace(alert.AlertName)
			if title == "" {
				title = alert.Status
			}
			fmt.Fprintf(&md, "## %s\n\n", title)
			if strings.TrimSpace(alert.ServerName) != "" {
				fmt.Fprintf(&md, "- Server: %s\n", strings.TrimSpace(alert.ServerName))
			}
			fmt.Fprintf(&md, "- Status: %s\n", alert.Status)
			if strings.TrimSpace(alert.Severity) != "" {
				fmt.Fprintf(&md, "- Severity: %s\n", strings.TrimSpace(alert.Severity))
			}
			if strings.TrimSpace(alert.TriggeredAt) != "" {
				fmt.Fprintf(&md, "- Triggered: %s\n", strings.TrimSpace(alert.TriggeredAt))
			}
			if strings.TrimSpace(alert.ResolvedAt) != "" {
				fmt.Fprintf(&md, "- Resolved: %s\n", strings.TrimSpace(alert.ResolvedAt))
			}
			if strings.TrimSpace(alert.Message) != "" {
				fmt.Fprintf(&md, "\n%s\n", strings.TrimSpace(alert.Message))
			}
			md.WriteByte('\n')
		}
	}
	return []ZipEntry{
		{Path: alertsJSONZipEntry, Bytes: encoded},
		{Path: alertsMarkdownZipEntry, Bytes: []byte(md.String())},
	}
}

type CredentialRef struct {
	ID   string
	Slug string
	Name string
	Type string
}

func ZipFilename(slug string) string {
	safe := safeZipToken(slug)
	if safe == "" {
		safe = "project"
	}
	return "project-export-" + safe + ".zip"
}

func CodeArchivePath(repositoryName string) string {
	safe := safeZipToken(repositoryName)
	if safe == "" {
		safe = "repository"
	}
	return codeDirectory + "/" + safe + ".zip"
}

func BackendEnvSecretPath(environment, variableName string) string {
	env := safeZipToken(environment)
	if env == "" {
		env = "default"
	}
	return secretsDirectory + "/backend/env/" + env + "/" + safeEnvFileName(variableName) + ".txt"
}

func BackendDatabasePasswordPath(environment string) string {
	env := safeZipToken(environment)
	if env == "" {
		env = "default"
	}
	return secretsDirectory + "/backend/database/" + env + "/password.txt"
}

func SecretTypeFolder(typ string) string {
	switch strings.TrimSpace(typ) {
	case "ssh", "server", "hetzner_server", "managed_hetzner_server", "hostinger_server":
		return "ssh"
	case "app_store":
		return "app-store"
	case "play_store":
		return "play-store"
	case "android_keystore":
		return "android-keystore"
	case "microsoft_store":
		return "microsoft-store"
	case "azure_artifact_signing":
		return "azure-artifact-signing"
	case "google_firebase", "firebase":
		return "google-firebase"
	case "hetzner_cloud":
		return "hetzner-cloud"
	case "webspace":
		return "webspace"
	default:
		safe := safeZipToken(strings.ReplaceAll(typ, "_", "-"))
		if safe == "" {
			return "credential"
		}
		return safe
	}
}

func SecretDirectory(slug, id, typ, name string) string {
	folder := SecretTypeFolder(typ)
	stem := secretFileStem(slug, name, id)
	return secretsDirectory + "/" + folder + "/" + stem
}

func SecretDirectories(credentials []CredentialRef) map[string]string {
	used := map[string]struct{}{}
	result := map[string]string{}
	for _, credential := range credentials {
		directory := SecretDirectory(credential.Slug, credential.ID, credential.Type, credential.Name)
		if _, exists := used[directory]; exists {
			folder := SecretTypeFolder(credential.Type)
			stem := secretFileStem(credential.Slug, credential.Name, credential.ID)
			suffix := safeZipToken(credential.ID)
			if suffix == "" || strings.HasSuffix(stem, "-"+suffix) {
				directory = secretsDirectory + "/" + folder + "/" + stem + "-" + strconv.Itoa(len(used)+1)
			} else {
				directory = secretsDirectory + "/" + folder + "/" + stem + "-" + suffix
			}
		}
		used[directory] = struct{}{}
		key := strings.TrimSpace(credential.ID)
		if key == "" {
			key = directory
		}
		result[key] = directory
	}
	return result
}

func SecretFileForField(key, value string) *ZipEntry {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}
	fileName := secretFileNameForKey(key, trimmed)
	return &ZipEntry{
		Path:  fileName,
		Bytes: []byte(secretFileBody(fileName, trimmed)),
	}
}

func BuildSecretEntries(credentials []CredentialRef, secrets map[string]map[string]string) []ZipEntry {
	directories := SecretDirectories(credentials)
	entries := []ZipEntry{}
	usedPaths := map[string]struct{}{}
	for _, credential := range credentials {
		directory := directories[strings.TrimSpace(credential.ID)]
		if directory == "" {
			directory = SecretDirectory(credential.Slug, credential.ID, credential.Type, credential.Name)
		}
		for field, value := range secrets[credential.ID] {
			file := SecretFileForField(field, value)
			if file == nil {
				continue
			}
			path := directory + "/" + file.Path
			if _, exists := usedPaths[path]; exists {
				stem := safeZipToken(field)
				if stem == "" {
					stem = "value"
				}
				path = directory + "/" + stem + "-" + strconv.Itoa(len(usedPaths)) + ".txt"
			}
			usedPaths[path] = struct{}{}
			entries = append(entries, ZipEntry{Path: path, Bytes: file.Bytes})
		}
	}
	return entries
}

func BuildTextSecretEntries(files []struct{ Path, Value string }) []ZipEntry {
	entries := []ZipEntry{}
	for _, file := range files {
		trimmed := strings.TrimSpace(file.Value)
		if strings.TrimSpace(file.Path) == "" || trimmed == "" {
			continue
		}
		entries = append(entries, ZipEntry{
			Path:  file.Path,
			Bytes: []byte(trimmed + "\n"),
		})
	}
	return entries
}

func BuildAndroidKeystoreEntries(directory string, keystore []byte, password, alias, keyPassword, sha1, sha256, fileNamePrefix string) []ZipEntry {
	if len(keystore) == 0 {
		return nil
	}
	prefix := strings.TrimSpace(fileNamePrefix)
	if prefix != "" {
		prefix = safeZipToken(prefix) + "-"
	}
	entries := []ZipEntry{{
		Path:  directory + "/" + prefix + androidKeystoreFileName(keystore),
		Bytes: keystore,
	}}
	addText := func(name, value string) {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" {
			return
		}
		entries = append(entries, ZipEntry{
			Path:  directory + "/" + name,
			Bytes: []byte(trimmed + "\n"),
		})
	}
	addText(prefix+"keystore-password.txt", password)
	addText(prefix+"key-alias.txt", alias)
	if trimmed := strings.TrimSpace(keyPassword); trimmed != "" && trimmed != strings.TrimSpace(password) {
		addText(prefix+"key-password.txt", trimmed)
	}
	addText(prefix+"sha1.txt", sha1)
	addText(prefix+"sha256.txt", sha256)
	return entries
}

func secretFileStem(slug, name, id string) string {
	for _, value := range []string{slug, name, id} {
		if safe := safeZipToken(value); safe != "" {
			return safe
		}
	}
	return "credential"
}

func secretFileNameForKey(key, value string) string {
	switch strings.TrimSpace(key) {
	case "appStoreConnectKeyId":
		return "key-id.txt"
	case "appStoreConnectKeyIssuerId":
		return "issuer-id.txt"
	case "appStoreConnectKeyValue":
		return "key.p8"
	case "appStoreConnectDeveloperTeamId":
		return "team-id.txt"
	case "appStoreConnectTeamName":
		return "team-name.txt"
	case "playStoreCredentialsJson", "serviceAccountKey":
		return "service-account.json"
	case "microsoftStoreTenantId", "azureSigningTenantId":
		return "tenant-id.txt"
	case "microsoftStoreClientId", "azureSigningClientId":
		return "client-id.txt"
	case "microsoftStoreClientSecret", "azureSigningClientSecret":
		return "client-secret.txt"
	case "microsoftStoreSellerId":
		return "seller-id.txt"
	case "azureSigningEndpoint":
		return "endpoint.txt"
	case "azureSigningAccountName":
		return "account-name.txt"
	case "azureSigningCertificateProfileName":
		return "certificate-profile-name.txt"
	case "azureSigningSubscriptionId":
		return "subscription-id.txt"
	case "sshPrivateKey", "privateKey":
		return sshPrivateKeyFileName(value)
	case "sshPassword", "password":
		return "password.txt"
	case "sshUser", "username":
		return "ssh-user.txt"
	case "sshHost", "host":
		return "host.txt"
	case "sshPort", "port":
		return "port.txt"
	case "user":
		return "user.txt"
	case "senderName":
		return "sender-name.txt"
	case "fromAddress":
		return "from-address.txt"
	case "apiToken":
		return "api-token.txt"
	case "hostMode":
		return "host-mode.txt"
	case "baseUrl":
		return "base-url.txt"
	case "organizationSlug":
		return "organization-slug.txt"
	case "authToken":
		return "auth-token.txt"
	case "firebaseProjectId":
		return "firebase-project-id.txt"
	case "gcpProjectId":
		return "gcp-project-id.txt"
	default:
		stem := safeZipToken(camelToKebab(key))
		if stem == "" {
			stem = "value"
		}
		if looksLikeJSON(value) {
			return stem + ".json"
		}
		if looksLikePEM(value) {
			return stem + ".pem"
		}
		return stem + ".txt"
	}
}

func secretFileBody(fileName, value string) string {
	trimmed := strings.TrimRight(value, " \t")
	if strings.HasSuffix(fileName, ".json") {
		return normalizeJSONBody(trimmed)
	}
	if strings.HasSuffix(fileName, ".p8") || strings.HasSuffix(fileName, ".pem") || strings.HasPrefix(fileName, "id_") {
		if strings.HasSuffix(trimmed, "\n") {
			return trimmed
		}
		return trimmed + "\n"
	}
	return strings.TrimSpace(trimmed) + "\n"
}

func normalizeJSONBody(value string) string {
	var parsed any
	if err := json.Unmarshal([]byte(value), &parsed); err != nil {
		if strings.HasSuffix(value, "\n") {
			return value
		}
		return value + "\n"
	}
	encoded, err := json.MarshalIndent(parsed, "", "  ")
	if err != nil {
		return value + "\n"
	}
	return string(encoded) + "\n"
}

func sshPrivateKeyFileName(value string) string {
	lower := strings.ToLower(value)
	if strings.Contains(lower, "ed25519") {
		return "id_ed25519"
	}
	if strings.Contains(lower, "ecdsa") || strings.Contains(lower, "begin ec private key") {
		return "id_ecdsa"
	}
	if strings.Contains(lower, "begin rsa private key") || strings.Contains(lower, "ssh-rsa") {
		return "id_rsa"
	}
	return "id_ed25519"
}

func androidKeystoreFileName(bytes []byte) string {
	if isJavaKeystore(bytes) {
		return "upload-keystore.jks"
	}
	if isPKCS12(bytes) {
		return "key.p12"
	}
	return "upload-keystore.jks"
}

func isJavaKeystore(data []byte) bool {
	return len(data) >= 4 && data[0] == 0xFE && data[1] == 0xED && data[2] == 0xFE && data[3] == 0xED
}

func isPKCS12(data []byte) bool {
	return len(data) > 0 && data[0] == 0x30
}

func looksLikeJSON(value string) bool {
	trimmed := strings.TrimSpace(value)
	return (strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}")) ||
		(strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]"))
}

func looksLikePEM(value string) bool {
	return strings.Contains(value, "-----BEGIN ") && strings.Contains(value, "-----END ")
}

var unsafeZipChars = regexp.MustCompile(`[^a-z0-9._-]+`)
var multiDash = regexp.MustCompile(`-+`)

func safeZipToken(value string) string {
	safe := strings.ToLower(strings.TrimSpace(value))
	safe = unsafeZipChars.ReplaceAllString(safe, "-")
	safe = multiDash.ReplaceAllString(safe, "-")
	return strings.Trim(safe, "-")
}

func safeEnvFileName(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return "VAR"
	}
	var b strings.Builder
	for _, r := range trimmed {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	if b.Len() == 0 {
		return "VAR"
	}
	return b.String()
}

func camelToKebab(value string) string {
	var b bytes.Buffer
	for _, r := range value {
		if unicode.IsUpper(r) {
			b.WriteByte('-')
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}
