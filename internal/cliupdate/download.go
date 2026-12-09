package cliupdate

import (
	"fmt"
	"os"
	"strings"
)

const latestReleaseSegment = "/latest/"

func artifactFilename(platformKey string) (string, error) {
	switch platformKey {
	case "darwin_arm64":
		return "ap-darwin-arm64", nil
	case "darwin_amd64":
		return "ap-darwin-amd64", nil
	case "linux_amd64":
		return "ap-linux-amd64", nil
	case "linux_arm64":
		return "ap-linux-arm64", nil
	case "windows_amd64":
		return "ap-windows-amd64.exe", nil
	default:
		return "", fmt.Errorf("unsupported platform key %s", platformKey)
	}
}

func DownloadURL(manifest *Manifest) (string, error) {
	key, err := PlatformKey()
	if err != nil {
		return "", err
	}

	label := strings.TrimSpace(manifest.Label())
	if label == "" {
		return "", fmt.Errorf("manifest missing version label")
	}

	if base := strings.TrimSpace(os.Getenv("AP_CLI_RELEASE_BASE_URL")); base != "" {
		filename, err := artifactFilename(key)
		if err != nil {
			return "", err
		}
		return strings.TrimSuffix(base, "/") + "/" + label + "/" + filename, nil
	}

	raw := strings.TrimSpace(manifest.Downloads[key])
	if raw == "" {
		return "", fmt.Errorf("no download URL for platform %s", key)
	}

	return versionedDownloadURL(raw, label), nil
}

func versionedDownloadURL(rawURL, label string) string {
	if strings.Contains(rawURL, "/"+label+"/") {
		return rawURL
	}
	if idx := strings.Index(rawURL, latestReleaseSegment); idx >= 0 {
		return rawURL[:idx+1] + label + "/" + rawURL[idx+len(latestReleaseSegment):]
	}
	return rawURL
}
