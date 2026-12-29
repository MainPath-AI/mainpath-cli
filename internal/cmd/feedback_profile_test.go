//go:build !windows

package cmd

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/MainPath-AI/mainpath-cli/internal/feedback"
)

func TestFeedbackProfileCommandsSendScopedRequests(t *testing.T) {
	bin := t.TempDir()
	const docker = `#!/bin/sh
case "$*" in
  'container inspect mainpath-feedback-review')
    echo '[{"ID":"review-id","Config":{"Labels":{"ai.mainpath.feedback.instance":"review"}},"State":{"Running":true}}]'
    ;;
  'exec -i review-id node /app/docker/all-in-one/operator.mjs') cat ;;
  *) exit 1 ;;
esac
`
	if err := os.WriteFile(filepath.Join(bin, "docker"), []byte(docker), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	image := []byte{0xff, 0xd8, 0xff}
	avatar := filepath.Join(t.TempDir(), "review avatar.jpg")
	if err := os.WriteFile(avatar, image, 0600); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(image)
	for _, tt := range []struct {
		name string
		args []string
		want map[string]any
	}{
		{
			name: "get with selected project",
			args: []string{"get", "reviewer@example.test", "--project", "selected"},
			want: map[string]any{"action": "get-profile", "email": "reviewer@example.test", "projectId": "selected"},
		},
		{
			name: "update with name avatar and crop",
			args: []string{"update", "reviewer@example.test", "--name", " Robin ", "--avatar", avatar, "--crop", "1,2,24,24", "--project", "selected"},
			want: map[string]any{
				"action": "update-profile", "email": "reviewer@example.test", "name": "Robin", "avatar": encoded,
				"projectId": "selected", "crop": map[string]any{"left": float64(1), "top": float64(2), "width": float64(24), "height": float64(24)},
			},
		},
		{
			name: "avatar without crop or explicit project",
			args: []string{"update", "reviewer@example.test", "--avatar", avatar},
			want: map[string]any{"action": "update-profile", "email": "reviewer@example.test", "avatar": encoded},
		},
		{
			name: "remove avatar",
			args: []string{"update", "reviewer@example.test", "--remove-avatar"},
			want: map[string]any{"action": "update-profile", "email": "reviewer@example.test", "removeAvatar": true},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newFeedbackCmd()
			cmd.SetArgs(append([]string{"users", "--instance", "review"}, tt.args...))
			var output bytes.Buffer
			cmd.SetOut(&output)
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(output.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("operator request = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFeedbackProfileUpdateRejectsInvalidInputs(t *testing.T) {
	avatar := filepath.Join(t.TempDir(), "large.jpg")
	if err := os.WriteFile(avatar, make([]byte, feedback.MaxAvatarBytes+1), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", t.TempDir())
	for _, tt := range []struct {
		name string
		args []string
		want string
	}{
		{name: "no update", want: "provide a new name or avatar"},
		{name: "empty name", args: []string{"--name", " "}, want: "display name cannot be empty"},
		{name: "crop alone", args: []string{"--name", "Robin", "--crop", "0,0,24,24"}, want: "crop requires an avatar"},
		{name: "malformed crop", args: []string{"--crop", "0,0,24.5,24"}, want: "whole pixels"},
		{name: "oversized file", args: []string{"--avatar", avatar}, want: "avatar exceeds 2 MiB"},
		{name: "conflicting options", args: []string{"--avatar", "missing.jpg", "--remove-avatar"}, want: "cannot be combined"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			cmd := newFeedbackCmd()
			cmd.SetArgs(append([]string{"users", "update", "reviewer@example.test", "--instance", "review"}, tt.args...))
			cmd.SetOut(io.Discard)
			cmd.SetErr(io.Discard)
			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}
