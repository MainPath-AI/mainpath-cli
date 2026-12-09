package projectspec

import (
	"encoding/json"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
)

func TestDemoJSONFullContainsAllStacks(t *testing.T) {
	req := DemoCreateRequest(false)
	want := map[string]map[string]bool{
		"homepage": {"hugo": true, "astro": true},
		"backend":  {"nestjs": true},
		"app":      {"flutter": true, "react-native-expo": true, "nextjs": true, "native-ios": true, "native-android": true, "native-macos": true, "native-windows": true},
		"package": {
			"dart-package": true, "docker-image": true, "npm": true, "go": true, "kotlin": true,
			"pypi": true, "terraform-module": true, "terraform-provider": true, "vscode-plugin": true,
			"generic-repo": true,
		},
	}
	got := map[string]map[string]bool{}
	for _, repo := range req.Repositories {
		if got[repo.Type] == nil {
			got[repo.Type] = map[string]bool{}
		}
		got[repo.Type][repo.TechStack] = true
	}
	for typ, stacks := range want {
		for stack := range stacks {
			if !got[typ][stack] {
				t.Fatalf("missing %s/%s", typ, stack)
			}
		}
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var decoded apapi.ProjectCreateRequest
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
}

func TestDemoJSONMinimal(t *testing.T) {
	req := DemoCreateRequest(true)
	if len(req.Repositories) < 4 {
		t.Fatalf("expected minimal repositories, got %d", len(req.Repositories))
	}
}
