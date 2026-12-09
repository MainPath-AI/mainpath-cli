package projectexport

import (
	"strings"
	"testing"
)

func TestBuildMonitoringAlertEntries(t *testing.T) {
	entries := BuildMonitoringAlertEntries([]MonitoringAlertExport{{
		ID:           "a2",
		CredentialID: "srv-app",
		AlertName:    "Disk",
		Severity:     "critical",
		Status:       "triggered",
		Message:      "Disk 92%",
		TriggeredAt:  "2026-10-08T10:00:00Z",
		ServerName:   "App",
	}})
	if len(entries) != 2 {
		t.Fatalf("entries = %d", len(entries))
	}
	if entries[0].Path != alertsJSONZipEntry {
		t.Fatalf("json path = %q", entries[0].Path)
	}
	if !strings.Contains(string(entries[0].Bytes), `"alertName": "Disk"`) {
		t.Fatalf("json body = %s", entries[0].Bytes)
	}
	if !strings.Contains(string(entries[1].Bytes), "## Disk") {
		t.Fatalf("markdown = %s", entries[1].Bytes)
	}
}

func TestZipFilename(t *testing.T) {
	if got := ZipFilename("My Project!"); got != "project-export-my-project.zip" {
		t.Fatalf("ZipFilename = %q", got)
	}
}

func TestSecretDirectory(t *testing.T) {
	if got := SecretDirectory("doppelt-digital-applications", "abc", "ssh", ""); got != "secrets/ssh/doppelt-digital-applications" {
		t.Fatalf("ssh directory = %q", got)
	}
	if got := SecretDirectory("sample-app", "abc", "app_store", ""); got != "secrets/app-store/sample-app" {
		t.Fatalf("app store directory = %q", got)
	}
	got := SecretDirectories([]CredentialRef{
		{ID: "a", Slug: "prod", Name: "A", Type: "ssh"},
		{ID: "b", Slug: "prod", Name: "B", Type: "ssh"},
	})
	if got["a"] != "secrets/ssh/prod" {
		t.Fatalf("first slug = %q", got["a"])
	}
	if got["b"] != "secrets/ssh/prod-b" {
		t.Fatalf("colliding slug = %q", got["b"])
	}
}

func TestSecretFileForField(t *testing.T) {
	if SecretFileForField("appStoreConnectDeveloperTeamId", "TEAM123").Path != "team-id.txt" {
		t.Fatal("team id filename")
	}
	key := SecretFileForField("appStoreConnectKeyValue", "-----BEGIN PRIVATE KEY-----\nabc\n-----END PRIVATE KEY-----")
	if key.Path != "key.p8" {
		t.Fatalf("key filename = %q", key.Path)
	}
	play := SecretFileForField("playStoreCredentialsJson", `{"type":"service_account","client_email":"a@b.com"}`)
	if play.Path != "service-account.json" {
		t.Fatalf("play filename = %q", play.Path)
	}
	if !strings.Contains(string(play.Bytes), `"type": "service_account"`) {
		t.Fatalf("play json body = %s", play.Bytes)
	}
}

func TestBackendSecretPaths(t *testing.T) {
	if got := BackendEnvSecretPath("prod", "JWT_SECRET"); got != "secrets/backend/env/prod/JWT_SECRET.txt" {
		t.Fatalf("env path = %q", got)
	}
	if got := BackendDatabasePasswordPath("dev"); got != "secrets/backend/database/dev/password.txt" {
		t.Fatalf("db path = %q", got)
	}
}
