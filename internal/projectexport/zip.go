package projectexport

import (
	"archive/zip"
	"bytes"
	"fmt"
	"io"
	"path"
	"strings"
	"time"
)

func EncodeZip(entries []ZipEntry) ([]byte, error) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	used := map[string]struct{}{}
	now := time.Now()
	for _, entry := range entries {
		name := strings.TrimPrefix(strings.ReplaceAll(entry.Path, "\\", "/"), "/")
		if name == "" || strings.HasSuffix(name, "/") {
			continue
		}
		if _, exists := used[name]; exists {
			return nil, fmt.Errorf("duplicate zip entry %q", name)
		}
		used[name] = struct{}{}
		header := &zip.FileHeader{
			Name:     path.Clean(name),
			Method:   zip.Deflate,
			Modified: now,
		}
		header.SetMode(0o644)
		part, err := writer.CreateHeader(header)
		if err != nil {
			return nil, err
		}
		if _, err := io.Copy(part, bytes.NewReader(entry.Bytes)); err != nil {
			return nil, err
		}
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
