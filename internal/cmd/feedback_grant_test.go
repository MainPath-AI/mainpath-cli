//go:build !windows

package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestFeedbackGrantSendsReplaceOnlyOnRequest(t *testing.T) {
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
	for _, test := range []struct {
		name    string
		flag    string
		replace bool
	}{
		{name: "default"},
		{name: "explicit false", flag: "--replace=false"},
		{name: "replace", flag: "--replace", replace: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			cmd := newFeedbackCmd()
			args := []string{"users", "grant", "reviewer@example.test", "--instance", "review", "--project", "selected"}
			if test.flag != "" {
				args = append(args, test.flag)
			}
			cmd.SetArgs(args)
			var output bytes.Buffer
			cmd.SetOut(&output)
			if err := cmd.Execute(); err != nil {
				t.Fatal(err)
			}
			var got map[string]any
			if err := json.Unmarshal(output.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"action": "grant", "email": "reviewer@example.test", "projectId": "selected"}
			if test.replace {
				want["replace"] = true
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("operator request = %v, want %v", got, want)
			}
		})
	}
}
