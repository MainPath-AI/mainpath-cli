package apapi

import "testing"

func TestComingSoonWorkspaceFlavor(t *testing.T) {
	if err := ComingSoonWorkspaceFlavor("ubuntu"); err != nil {
		t.Fatalf("ubuntu: %v", err)
	}
	if err := ComingSoonWorkspaceFlavor(""); err != nil {
		t.Fatalf("empty: %v", err)
	}
	if err := ComingSoonWorkspaceFlavor("macos"); err == nil {
		t.Fatal("expected macos to be coming soon")
	}
	if err := ComingSoonWorkspaceFlavor("windows"); err == nil {
		t.Fatal("expected windows to be coming soon")
	}
}

func TestNormalizeWorkspaceLocation(t *testing.T) {
	cologne, err := NormalizeWorkspaceLocation("cologne")
	if err != nil || cologne != "cologne" {
		t.Fatalf("cologne: %q %v", cologne, err)
	}
	ovh, err := NormalizeWorkspaceLocation("ovh")
	if err != nil || ovh != "ovh" {
		t.Fatalf("ovh: %q %v", ovh, err)
	}
	if got, err := NormalizeWorkspaceLocation("  "); err != nil || got != "" {
		t.Fatalf("empty: %q %v", got, err)
	}
	if _, err := NormalizeWorkspaceLocation("limburg"); err == nil {
		t.Fatal("expected unknown location to fail")
	}
}
