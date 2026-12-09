package apapi

import (
	"fmt"
	"strings"
)

// ComingSoonWorkspaceFlavor rejects flavors that users cannot create yet.
func ComingSoonWorkspaceFlavor(flavor string) error {
	switch strings.ToLower(strings.TrimSpace(flavor)) {
	case "", "ubuntu":
		return nil
	case "macos":
		return fmt.Errorf("macOS workspaces are coming soon")
	case "windows":
		return fmt.Errorf("Windows workspaces are coming soon")
	default:
		return fmt.Errorf("unsupported workspace flavor %q", flavor)
	}
}

// NormalizeWorkspaceLocation maps a CLI/MCP location to the API values.
// Empty means the caller omits the field and the API keeps its default.
func NormalizeWorkspaceLocation(location string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(location)) {
	case "":
		return "", nil
	case "cologne":
		return "cologne", nil
	case "ovh":
		return "ovh", nil
	default:
		return "", fmt.Errorf("unsupported workspace location %q (use cologne or ovh)", location)
	}
}
