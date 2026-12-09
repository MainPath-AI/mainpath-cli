package apapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/auth"
)

func TestAnnounceLocalRunSendsEveryPreviewURL(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/my/projects/project-1/local-run" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		var body struct {
			PreviewURL  string   `json:"previewUrl"`
			PreviewURLs []string `json:"previewUrls"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body.PreviewURL != "https://bright-river.trymainpath.com" {
			t.Fatalf("previewUrl = %q", body.PreviewURL)
		}
		want := []string{
			"https://bright-river.trymainpath.com",
			"http://localhost:3040/",
		}
		if !reflect.DeepEqual(body.PreviewURLs, want) {
			t.Fatalf("previewUrls = %#v, want %#v", body.PreviewURLs, want)
		}
	}))
	t.Cleanup(server.Close)

	client := NewClient(&auth.StoredCredentials{
		BackendURL:  server.URL,
		AccessToken: "test-token",
	})
	err := client.AnnounceLocalRun(
		"project-1",
		"https://bright-river.trymainpath.com",
		[]string{
			" https://bright-river.trymainpath.com ",
			"http://localhost:3040/",
			"http://localhost:3040/",
		},
	)
	if err != nil {
		t.Fatalf("AnnounceLocalRun: %v", err)
	}
}
