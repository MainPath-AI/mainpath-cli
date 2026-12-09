package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFlutterSDKCandidatesFrom(t *testing.T) {
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	flutter := filepath.Join(bin, "flutter")
	if err := os.WriteFile(flutter, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	sdk := filepath.Join(root, "asdf", "installs", "flutter", "3.35.1")
	if err := os.MkdirAll(sdk, 0o755); err != nil {
		t.Fatal(err)
	}

	got := flutterSDKCandidatesFrom(flutter, filepath.Join(root, "asdf"))
	same := func(a, b string) bool {
		ar, aerr := filepath.EvalSymlinks(a)
		br, berr := filepath.EvalSymlinks(b)
		if aerr != nil || berr != nil {
			return a == b
		}
		return ar == br
	}
	wantBin := filepath.Dir(bin)
	foundBin := false
	foundSDK := false
	for _, dir := range got {
		if same(dir, wantBin) {
			foundBin = true
		}
		if same(dir, sdk) {
			foundSDK = true
		}
	}
	if !foundBin || !foundSDK {
		t.Fatalf("flutterSDKCandidatesFrom() = %#v, want %s and %s", got, wantBin, sdk)
	}
}
