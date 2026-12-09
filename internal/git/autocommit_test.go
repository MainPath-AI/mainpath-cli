package git

import (
	"strings"
	"testing"
)

func TestDefaultCommitMessageSingleFile(t *testing.T) {
	msg := defaultCommitMessage([]string{"README.md"})
	if !strings.HasPrefix(msg, "chore: update README.md") {
		t.Fatalf("unexpected message: %q", msg)
	}
}

func TestDefaultCommitMessageMultipleFiles(t *testing.T) {
	msg := defaultCommitMessage([]string{"a.go", "b.go"})
	if !strings.HasPrefix(msg, "chore: auto-commit") {
		t.Fatalf("unexpected subject: %q", msg)
	}
	if !strings.Contains(msg, "- a.go") || !strings.Contains(msg, "- b.go") {
		t.Fatalf("missing file list: %q", msg)
	}
}

func TestFormatMergeConflictError(t *testing.T) {
	err := formatMergeConflictError([]string{"internal/foo.go", "README.md"})
	text := err.Error()
	if !strings.Contains(text, "merge conflicts detected") {
		t.Fatalf("unexpected error: %q", text)
	}
	if !strings.Contains(text, "internal/foo.go") {
		t.Fatalf("missing conflict file: %q", text)
	}
}
