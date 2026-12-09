package bootstrap

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

const (
	hugoReleaseDownloadBase = "https://github.com/gohugoio/hugo/releases/download"
	hugoZipLimit            = 80 << 20
	hugoExeLimit            = 120 << 20
	hugoChecksumLimit       = 1 << 20
)

// MainPath homepages use Hugo extended. A bare .tool-versions entry such as
// "0.151.0" means the same thing on Windows as the previous "hvm use v…/extended".
const hugoDefaultEdition = "extended"

var (
	hugoReleaseBaseURL = hugoReleaseDownloadBase
	hugoVersionRE      = regexp.MustCompile(`^v?(\d+\.\d+\.\d+(?:-[0-9a-z.-]+)?)$`)
	hugoHTTPClient     = &http.Client{Timeout: 3 * time.Minute}
)

// parseHugoToolVersion maps an asdf .tool-versions value onto an hvm tag and edition.
// Accepted forms: 0.151.0, v0.151.0, extended_0.151.0, 0.151.0/standard.
func parseHugoToolVersion(raw string) (tag string, edition string, err error) {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return "", "", fmt.Errorf("empty hugo version")
	}

	edition = hugoDefaultEdition
	version := raw
	switch {
	case strings.HasPrefix(raw, "extended_withdeploy_"):
		edition = "extended_withdeploy"
		version = strings.TrimPrefix(raw, "extended_withdeploy_")
	case strings.HasPrefix(raw, "withdeploy_"):
		edition = "withdeploy"
		version = strings.TrimPrefix(raw, "withdeploy_")
	case strings.HasPrefix(raw, "extended_"):
		edition = "extended"
		version = strings.TrimPrefix(raw, "extended_")
	}
	if slash := strings.IndexByte(version, '/'); slash >= 0 {
		explicit := version[slash+1:]
		version = version[:slash]
		if explicit == "" {
			return "", "", fmt.Errorf("hugo edition is empty")
		}
		edition = explicit
	}
	if !validHugoEdition(edition) {
		return "", "", fmt.Errorf("unknown hugo edition %q", edition)
	}
	match := hugoVersionRE.FindStringSubmatch(version)
	if match == nil {
		return "", "", fmt.Errorf("invalid hugo version %q", raw)
	}
	return "v" + match[1], edition, nil
}

func validHugoEdition(edition string) bool {
	switch edition {
	case "standard", "withdeploy", "extended", "extended_withdeploy":
		return true
	default:
		return false
	}
}

func hugoCacheExecPath(cacheDir, tag, edition, goos string) string {
	name := "hugo"
	if goos == "windows" {
		name = "hugo.exe"
	}
	return filepath.Join(cacheDir, tag, edition, name)
}

func hugoReleaseAssetName(tag, edition, goos, goarch string) (string, error) {
	if goos != "windows" {
		return "", fmt.Errorf("automatic hugo install supports windows, not %s", goos)
	}
	if goarch != "amd64" && goarch != "arm64" {
		return "", fmt.Errorf("automatic hugo install supports windows/amd64 and windows/arm64, not %s", goarch)
	}
	prefix, err := hugoAssetPrefix(edition)
	if err != nil {
		return "", err
	}
	version := strings.TrimPrefix(tag, "v")
	atLeast, err := hugoVersionAtLeast(tag, "v0.103.0")
	if err != nil {
		return "", err
	}
	if !atLeast {
		if goarch != "amd64" {
			return "", fmt.Errorf("hugo %s has no windows/%s build", tag, goarch)
		}
		return prefix + "_" + version + "_Windows-64bit.zip", nil
	}
	return prefix + "_" + version + "_windows-" + goarch + ".zip", nil
}

func hugoAssetPrefix(edition string) (string, error) {
	switch edition {
	case "standard":
		return "hugo", nil
	case "extended":
		return "hugo_extended", nil
	case "withdeploy":
		return "hugo_withdeploy", nil
	case "extended_withdeploy":
		return "hugo_extended_withdeploy", nil
	default:
		return "", fmt.Errorf("unknown hugo edition %q", edition)
	}
}

func hugoChecksumNames(tag, edition string) ([]string, error) {
	prefix, err := hugoAssetPrefix(edition)
	if err != nil {
		return nil, err
	}
	version := strings.TrimPrefix(tag, "v")
	names := []string{"hugo_" + version + "_checksums.txt"}
	if prefix != "hugo" {
		names = append(names, prefix+"_"+version+"_checksums.txt")
	}
	return names, nil
}

func hugoVersionAtLeast(tag, minimum string) (bool, error) {
	left, err := hugoTriple(tag)
	if err != nil {
		return false, err
	}
	right, err := hugoTriple(minimum)
	if err != nil {
		return false, err
	}
	for i := 0; i < 3; i++ {
		if left[i] != right[i] {
			return left[i] > right[i], nil
		}
	}
	return true, nil
}

func hugoTriple(tag string) ([3]int, error) {
	core := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(tag)), "v")
	if cut := strings.IndexAny(core, "-+"); cut >= 0 {
		core = core[:cut]
	}
	parts := strings.Split(core, ".")
	if len(parts) < 3 {
		return [3]int{}, fmt.Errorf("invalid hugo version %q", tag)
	}
	var triple [3]int
	for i := 0; i < 3; i++ {
		n, err := strconv.Atoi(parts[i])
		if err != nil {
			return [3]int{}, fmt.Errorf("invalid hugo version %q", tag)
		}
		triple[i] = n
	}
	return triple, nil
}

// writeHvmCacheSchema creates hvm's schema file when it is missing.
// hvm deletes version directories on startup when this file is absent.
// It must not remove hvm.exe, which the toolbox stores in the same directory.
func writeHvmCacheSchema(cacheDir string) error {
	if strings.TrimSpace(cacheDir) == "" {
		return fmt.Errorf("hvm cache directory is empty")
	}
	if err := os.MkdirAll(cacheDir, 0o755); err != nil {
		return err
	}
	schemaPath := filepath.Join(cacheDir, "schema.json")
	if info, err := os.Stat(schemaPath); err == nil && !info.IsDir() {
		return nil
	}
	return os.WriteFile(schemaPath, []byte("{\"schemaVersion\":1}\n"), 0o644)
}

func installHugoRelease(dest, tag, edition, goos, goarch string) error {
	asset, err := hugoReleaseAssetName(tag, edition, goos, goarch)
	if err != nil {
		return err
	}
	checksumNames, err := hugoChecksumNames(tag, edition)
	if err != nil {
		return err
	}

	zipURL := hugoDownloadURL(tag, asset)
	zipBody, err := downloadLimited(hugoHTTPClient, zipURL, hugoZipLimit)
	if err != nil {
		return err
	}

	var checksumBody []byte
	var lastChecksumErr error
	for _, name := range checksumNames {
		body, getErr := downloadLimited(hugoHTTPClient, hugoDownloadURL(tag, name), hugoChecksumLimit)
		if getErr == nil {
			checksumBody = body
			lastChecksumErr = nil
			break
		}
		lastChecksumErr = getErr
		var statusErr *httpStatusError
		if !errors.As(getErr, &statusErr) || statusErr.Status != http.StatusNotFound {
			return fmt.Errorf("download hugo checksums: %w", getErr)
		}
	}
	if checksumBody == nil {
		return fmt.Errorf("download hugo checksums: %w", lastChecksumErr)
	}
	if err := verifyHugoChecksum(string(checksumBody), asset, zipBody); err != nil {
		return err
	}

	execName := "hugo"
	if goos == "windows" {
		execName = "hugo.exe"
	}
	exe, err := extractHugoBinary(zipBody, execName)
	if err != nil {
		return err
	}
	return writeExecutable(dest, exe)
}

func hugoDownloadURL(tag, name string) string {
	return strings.TrimRight(hugoReleaseBaseURL, "/") + "/" + tag + "/" + name
}

func verifyHugoChecksum(checksums, filename string, data []byte) error {
	sum := sha256.Sum256(data)
	got := hex.EncodeToString(sum[:])
	base := path.Base(filename)
	for _, line := range strings.Split(checksums, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if path.Base(fields[1]) != base {
			continue
		}
		if !strings.EqualFold(fields[0], got) {
			return fmt.Errorf("checksum mismatch for %s", base)
		}
		return nil
	}
	return fmt.Errorf("no checksum for %s", base)
}

func extractHugoBinary(zipBody []byte, execName string) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(zipBody), int64(len(zipBody)))
	if err != nil {
		return nil, fmt.Errorf("open hugo archive: %w", err)
	}
	var nested *zip.File
	for _, file := range reader.File {
		if file.FileInfo().IsDir() {
			continue
		}
		cleaned := path.Clean(strings.ReplaceAll(file.Name, "\\", "/"))
		if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.Contains(cleaned, ":") {
			continue
		}
		if !strings.EqualFold(path.Base(cleaned), execName) {
			continue
		}
		if !strings.Contains(cleaned, "/") {
			return readZipFile(file, hugoExeLimit)
		}
		if nested == nil {
			nested = file
		}
	}
	if nested == nil {
		return nil, fmt.Errorf("%s not found in hugo archive", execName)
	}
	return readZipFile(nested, hugoExeLimit)
}

func readZipFile(file *zip.File, limit int64) ([]byte, error) {
	if file.UncompressedSize64 > uint64(limit) {
		return nil, fmt.Errorf("%s exceeds %d bytes", path.Base(file.Name), limit)
	}
	rc, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	body, err := io.ReadAll(io.LimitReader(rc, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("%s exceeds %d bytes", path.Base(file.Name), limit)
	}
	if len(body) == 0 {
		return nil, fmt.Errorf("%s is empty", path.Base(file.Name))
	}
	return body, nil
}

func writeExecutable(dest string, data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("hugo executable is empty")
	}
	dir := filepath.Dir(dest)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".hugo-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Remove(dest)
	if err := os.Rename(tmpPath, dest); err != nil {
		return err
	}
	cleanup = false
	return nil
}

type httpStatusError struct {
	URL    string
	Status int
}

func (e *httpStatusError) Error() string {
	return fmt.Sprintf("GET %s: HTTP %d", e.URL, e.Status)
}

func downloadLimited(client *http.Client, rawURL string, limit int64) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "mainpath-ap-cli")
	req.Header.Set("Accept", "application/octet-stream")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", rawURL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &httpStatusError{URL: rawURL, Status: resp.StatusCode}
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("GET %s: %w", rawURL, err)
	}
	if int64(len(body)) > limit {
		return nil, fmt.Errorf("GET %s: response exceeds %d bytes", rawURL, limit)
	}
	return body, nil
}
