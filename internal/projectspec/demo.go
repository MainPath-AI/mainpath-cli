package projectspec

import (
	"encoding/json"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

func boolPtr(v bool) *bool { return &v }

// DemoCreateRequest returns a create-project payload showcase.
// minimal=true yields a small starter project; otherwise all tech stacks are included.
func DemoCreateRequest(minimal bool) apapi.ProjectCreateRequest {
	hosting := "none"
	deployment := "standard"
	gitHosting := "platform"
	if minimal {
		return apapi.ProjectCreateRequest{
			Name:           "Demo Project",
			Slug:           strPtr("demo-project"),
			Description:    strPtr("Minimal demo project for MainPath CLI/MCP"),
			HostingMode:    &hosting,
			GitHostingMode: &gitHosting,
			DeploymentMode: &deployment,
			Memberships:    []apapi.ProjectMembershipAssignment{},
			Repositories: []apapi.ProjectRepository{
				{Type: "homepage", TechStack: "hugo", Name: "Marketing", WebURL: "https://example.com", RedirectDomains: []string{}},
				{Type: "backend", TechStack: "nestjs", Name: "API", BackendURL: "api.example.com", HasDatabase: boolPtr(true), SMTPEnabled: boolPtr(false)},
				{
					Type: "app", TechStack: "flutter", Name: "Mobile App", ConfigurationID: "mobile",
					WebEnabled: boolPtr(true), IOSEnabled: boolPtr(true), AndroidEnabled: boolPtr(true),
				},
				{Type: "package", TechStack: "dart-package", Name: "shared", ReadAccessScope: "organization"},
			},
		}
	}

	return apapi.ProjectCreateRequest{
		Name:           "Demo Full Stack",
		Slug:           strPtr("demo-full-stack"),
		Description:    strPtr("Showcase project covering supported apps, homepages, backend, and packages"),
		HostingMode:    &hosting,
		GitHostingMode: &gitHosting,
		DeploymentMode: &deployment,
		Memberships:    []apapi.ProjectMembershipAssignment{},
		Repositories: []apapi.ProjectRepository{
			{Type: "homepage", TechStack: "hugo", Name: "Marketing Hugo", WebURL: "https://example.com", RedirectDomains: []string{"www.example.com"}},
			{Type: "homepage", TechStack: "astro", Name: "Marketing Astro", WebURL: "https://astro.example.com", RedirectDomains: []string{}},
			{Type: "backend", TechStack: "nestjs", Name: "API", BackendURL: "api.example.com", HasDatabase: boolPtr(true), SMTPEnabled: boolPtr(false), BackendAdditionalDomains: []string{}},
			{
				Type: "app", TechStack: "flutter", Name: "Flutter App", ConfigurationID: "flutter",
				WebEnabled: boolPtr(true), IOSEnabled: boolPtr(true), AndroidEnabled: boolPtr(true),
				MacosEnabled: boolPtr(true), WindowsEnabled: boolPtr(false), LinuxEnabled: boolPtr(false),
			},
			{
				Type: "app", TechStack: "react-native-expo", Name: "Expo App", ConfigurationID: "expo",
				WebEnabled: boolPtr(true), IOSEnabled: boolPtr(true), AndroidEnabled: boolPtr(true),
			},
			{
				Type: "app", TechStack: "nextjs", Name: "Next.js App", ConfigurationID: "web",
				WebEnabled: boolPtr(true), WebProdDomain: "app.example.com",
			},
			{
				Type: "app", TechStack: "native-ios", Name: "Swift App", ConfigurationID: "swift-app",
				IOSEnabled: boolPtr(true), MacosEnabled: boolPtr(true),
			},
			{
				Type: "app", TechStack: "native-android", Name: "Native Android App", ConfigurationID: "native-android",
				AndroidEnabled: boolPtr(true),
			},
			{
				Type: "app", TechStack: "native-macos", Name: "Native macOS App", ConfigurationID: "native-macos",
				MacosEnabled: boolPtr(true),
			},
			{
				Type: "app", TechStack: "native-windows", Name: "Native Windows App", ConfigurationID: "native-windows",
				WindowsEnabled: boolPtr(true),
			},
			{Type: "package", TechStack: "dart-package", Name: "dart-shared", ReadAccessScope: "organization"},
			{Type: "package", TechStack: "docker-image", Name: "runtime-image", ReadAccessScope: "organization"},
			{Type: "package", TechStack: "npm", Name: "ui-kit", ReadAccessScope: "organization"},
			{Type: "package", TechStack: "go", Name: "go-lib", ReadAccessScope: "organization", PublicS3Release: boolPtr(false)},
			{Type: "package", TechStack: "kotlin", Name: "kotlin-lib", ReadAccessScope: "organization", PublicS3Release: boolPtr(true)},
			{Type: "package", TechStack: "pypi", Name: "py-lib", ReadAccessScope: "organization"},
			{Type: "package", TechStack: "terraform-module", Name: "tf-module", ReadAccessScope: "organization"},
			{Type: "package", TechStack: "terraform-provider", Name: "tf-provider", ReadAccessScope: "organization"},
			{Type: "package", TechStack: "vscode-plugin", Name: "vscode-ext", ReadAccessScope: "organization", PublicS3Release: boolPtr(true)},
			{Type: "package", TechStack: "generic-repo", Name: "notes", ReadAccessScope: "project"},
		},
	}
}

func DemoJSON(minimal bool) ([]byte, error) {
	return json.MarshalIndent(DemoCreateRequest(minimal), "", "  ")
}

func strPtr(s string) *string { return &s }
