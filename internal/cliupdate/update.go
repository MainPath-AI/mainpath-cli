package cliupdate

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/cliinstall"
	"github.com/MainPath-AI/mainpath-cli/internal/cmdname"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
)

func Check(current CurrentVersion, manifestURL string) (*Manifest, bool, error) {
	if strings.TrimSpace(manifestURL) == "" {
		manifestURL = DefaultManifestURL
	}
	manifest, err := FetchManifest(manifestURL)
	if err != nil {
		return nil, false, err
	}
	available, err := Compare(current, *manifest)
	if err != nil {
		return manifest, false, err
	}
	return manifest, available, nil
}

func UpdateNow(current CurrentVersion, manifestURL string) error {
	if cliinstall.UsesHomebrew() {
		return fmt.Errorf("this installation is managed by Homebrew. Run: brew upgrade mainpath")
	}
	replaced, err := ReplaceIfNewer(current, manifestURL)
	if err != nil {
		return err
	}
	if !replaced {
		output.OK("%s CLI is already up to date (%s).", cmdname.Default(), current.Label())
	}
	return nil
}

// ReplaceIfNewer downloads and installs a newer CLI. It reports false when
// this binary is already the published release.
func ReplaceIfNewer(current CurrentVersion, manifestURL string) (bool, error) {
	manifest, available, err := Check(current, manifestURL)
	if err != nil {
		return false, err
	}
	if !available || manifest == nil {
		return false, nil
	}
	if err := installRelease(manifest); err != nil {
		return false, err
	}
	return true, nil
}

func installRelease(manifest *Manifest) error {
	downloadURL, err := DownloadURL(manifest)
	if err != nil {
		return err
	}
	target, err := os.Executable()
	if err != nil {
		return fmt.Errorf("resolve executable: %w", err)
	}
	target, err = filepath.EvalSymlinks(target)
	if err != nil {
		return fmt.Errorf("resolve executable symlink: %w", err)
	}

	output.Info("Downloading %s CLI %s...", cmdname.Default(), manifest.Label())
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get(downloadURL)
	if err != nil {
		return fmt.Errorf("download update: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download update: HTTP %d", resp.StatusCode)
	}

	tempFile, err := os.CreateTemp(filepath.Dir(target), ".ap-update-*")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tempPath := tempFile.Name()
	defer func() {
		_ = os.Remove(tempPath)
	}()

	if _, err := io.Copy(tempFile, io.LimitReader(resp.Body, 256<<20)); err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("write update: %w", err)
	}
	if err := tempFile.Chmod(0o755); err != nil {
		_ = tempFile.Close()
		return fmt.Errorf("chmod update: %w", err)
	}
	if err := tempFile.Close(); err != nil {
		return fmt.Errorf("close update: %w", err)
	}

	backupPath := target + ".old"
	_ = os.Remove(backupPath)
	if err := os.Rename(target, backupPath); err != nil {
		return fmt.Errorf("backup current binary: %w", err)
	}
	if err := os.Rename(tempPath, target); err != nil {
		_ = os.Rename(backupPath, target)
		return fmt.Errorf("install update: %w", err)
	}
	_ = os.Remove(backupPath)
	output.OK("Updated %s CLI to %s.", cmdname.Default(), manifest.Label())
	return nil
}
