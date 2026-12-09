package runlocal

import (
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/MainPath-AI/mainpath-cli/internal/apapi"
	"github.com/MainPath-AI/mainpath-cli/internal/auth"
	"github.com/MainPath-AI/mainpath-cli/internal/output"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

// readyToken is an optional one-time key from `mp run-local --ready-token`.
// It is process-wide because run-local starts one server.
var readyToken string

// AnnounceWhenListening reports to MainPath once the dev server accepts
// connections. The report runs in the background and never fails the run.
func AnnounceWhenListening(rctx *repo.Context, port int, previewURL string) {
	if rctx == nil || rctx.Config == nil || port <= 0 {
		return
	}
	projectID := strings.TrimSpace(rctx.Config.ProjectID)
	if projectID == "" {
		return
	}
	token := strings.TrimSpace(readyToken)
	previewURL = strings.TrimSpace(previewURL)
	go func() {
		if !waitTCP(port, 3*time.Minute) {
			output.Warn("Dev server on port %d did not accept connections, so MainPath was not told it is running", port)
			return
		}
		creds, err := credentialsForAnnounce(token)
		if err != nil {
			output.Warn("Could not report the running app to MainPath: %v", err)
			return
		}
		if creds == nil || strings.TrimSpace(auth.AuthToken(creds)) == "" {
			output.Warn("Could not report the running app to MainPath: not signed in")
			return
		}
		client := apapi.NewClient(creds)
		announcedID := resolveAnnounceProjectID(client, projectID)
		if err := client.AnnounceLocalRun(
			announcedID,
			previewURL,
			localRunPreviewURLs(port, previewURL),
		); err != nil {
			output.Warn("Could not report the running app to MainPath: %v", err)
			return
		}
		output.Info("Told MainPath this project is running")
	}()
}

func localRunPreviewURLs(port int, publicURL string) []string {
	publicURL = strings.TrimSpace(publicURL)
	if publicURL != "" {
		return []string{publicURL}
	}
	if port <= 0 {
		return nil
	}
	return []string{fmt.Sprintf("http://localhost:%d/", port)}
}

type projectResolver interface {
	ResolveProject(ref string) (*apapi.Project, error)
}

// resolveAnnounceProjectID turns the slug stored in run-local.json into the
// project id the API looks up. A slug posted as the id comes back as 404.
func resolveAnnounceProjectID(client projectResolver, ref string) string {
	ref = strings.TrimSpace(ref)
	if client == nil || ref == "" {
		return ref
	}
	resolved, err := client.ResolveProject(ref)
	if err != nil || resolved == nil {
		return ref
	}
	if id := strings.TrimSpace(resolved.ID); id != "" {
		return id
	}
	return ref
}

func credentialsForAnnounce(token string) (*auth.StoredCredentials, error) {
	stored, err := auth.LoadCredentials()
	if err != nil {
		return nil, err
	}
	token = strings.TrimSpace(token)
	if token == "" || (stored != nil && strings.TrimSpace(auth.AuthToken(stored)) != "") {
		return stored, nil
	}
	backend := auth.DefaultBackendURL
	if stored != nil && strings.TrimSpace(stored.BackendURL) != "" {
		backend = stored.BackendURL
	}
	creds := &auth.StoredCredentials{BackendURL: backend, APIKey: token}
	if stored != nil {
		creds.OrganizationID = stored.OrganizationID
		creds.OrganizationSlug = stored.OrganizationSlug
	}
	if err := auth.SaveCredentials(creds); err != nil {
		return creds, nil
	}
	return creds, nil
}

func waitTCP(port int, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	for {
		conn, err := net.DialTimeout("tcp", addr, 400*time.Millisecond)
		if err == nil {
			_ = conn.Close()
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		time.Sleep(500 * time.Millisecond)
	}
}
