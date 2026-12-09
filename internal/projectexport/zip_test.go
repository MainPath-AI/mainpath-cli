package projectexport

import (
	"archive/zip"
	"bytes"
	"io"
	"testing"
)

func TestEncodeZipIsUnencryptedStoreCompatible(t *testing.T) {
	payload, err := EncodeZip([]ZipEntry{
		{Path: "project-export.md", Bytes: []byte("# hello\n")},
		{Path: "secrets/ssh/demo/password.txt", Bytes: []byte("secret\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	reader, err := zip.NewReader(bytes.NewReader(payload), int64(len(payload)))
	if err != nil {
		t.Fatalf("standard zip reader: %v", err)
	}
	found := map[string]string{}
	for _, file := range reader.File {
		if file.Flags&1 != 0 {
			t.Fatalf("entry %s is encrypted", file.Name)
		}
		rc, err := file.Open()
		if err != nil {
			t.Fatalf("open %s: %v", file.Name, err)
		}
		body, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatalf("read %s: %v", file.Name, err)
		}
		found[file.Name] = string(body)
	}
	if found["project-export.md"] != "# hello\n" {
		t.Fatalf("readme = %q", found["project-export.md"])
	}
	if found["secrets/ssh/demo/password.txt"] != "secret\n" {
		t.Fatalf("secret = %q", found["secrets/ssh/demo/password.txt"])
	}
}

func TestAuthenticatedCloneURLHelperStaysInProjectclone(t *testing.T) {
	if ZipFilename("sample-app") != "project-export-sample-app.zip" {
		t.Fatal("filename")
	}
}
