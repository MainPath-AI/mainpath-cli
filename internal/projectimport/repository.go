package projectimport

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/MainPath-AI/mainpath-cli/internal/precommit"
	"github.com/MainPath-AI/mainpath-cli/internal/repo"
)

func gitOutput(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	data, err := cmd.Output()
	// Git diagnostics may contain an authenticated clone URL.
	if err != nil {
		return "", fmt.Errorf("git %s failed (%w)", args[0], err)
	}
	return strings.TrimSpace(string(data)), nil
}

func sourceDigest(source string) (string, error) {
	sum := sha256.New()
	meta := json.NewEncoder(sum)
	globs := protectedGlobs()
	err := filepath.WalkDir(source, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)
		_, skip := skipDirNames[strings.ToLower(entry.Name())]
		if entry.IsDir() && (skip || IsProtectedRel(rel, true, globs)) {
			return fs.SkipDir
		}
		if IsProtectedRel(rel, false, globs) {
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if err = meta.Encode([]any{rel, info.Mode().String()}); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		if entry.Type()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return meta.Encode(target)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported source entry: %s", rel)
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		fileSum := sha256.New()
		if _, err = io.Copy(fileSum, f); err != nil {
			return err
		}
		return meta.Encode(hex.EncodeToString(fileSum.Sum(nil)))
	})
	return hex.EncodeToString(sum.Sum(nil)), err
}

func remoteIdentity(ctx context.Context, dir string) (string, error) {
	read, err := gitOutput(ctx, dir, "remote", "get-url", "origin")
	if err != nil {
		return "", err
	}
	write, err := gitOutput(ctx, dir, "remote", "get-url", "--push", "origin")
	if err != nil {
		return "", err
	}
	identity := func(raw string) string {
		if u, err := url.Parse(raw); err == nil {
			u.User = nil
			return u.String()
		}
		return raw
	}
	if identity(read) != identity(write) {
		return "", fmt.Errorf("the generated repository has different fetch and push destinations")
	}
	return digest(identity(read)), nil
}

// A stopped overlay may have written a subset of its files. Only continue
// when each changed file still matches the source that this import recorded.
func verifyOverlayChanges(ctx context.Context, dir, source string) error {
	cmd := exec.CommandContext(ctx, "git", "status", "--porcelain=v1", "--no-renames", "-z", "--untracked-files=all")
	cmd.Dir = dir
	status, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("could not inspect the staging directory")
	}
	globs := protectedGlobs()
	for _, entry := range bytes.Split(status, []byte{0}) {
		if len(entry) == 0 {
			continue
		}
		if len(entry) < 4 || entry[2] != ' ' {
			return fmt.Errorf("unexpected staging directory status")
		}
		rel := string(entry[3:])
		if !filepath.IsLocal(rel) || IsProtectedRel(rel, false, globs) {
			return fmt.Errorf("staging directory contains unrelated changes")
		}
		for _, part := range strings.Split(rel, "/") {
			if _, skipped := skipDirNames[strings.ToLower(part)]; skipped {
				return fmt.Errorf("staging directory contains unrelated changes: %s", rel)
			}
		}
		a := filepath.Join(source, filepath.FromSlash(rel))
		b := filepath.Join(dir, filepath.FromSlash(rel))
		if !sameSourceFile(a, b) {
			return fmt.Errorf("staging file differs from the import source: %s", rel)
		}
	}
	return nil
}

func sameSourceFile(a, b string) bool {
	left, err := os.Lstat(a)
	if err != nil {
		return false
	}
	right, err := os.Lstat(b)
	if err != nil || left.Mode().Type() != right.Mode().Type() {
		return false
	}
	if left.Mode()&os.ModeSymlink != 0 {
		src, e1 := os.Readlink(a)
		dst, e2 := os.Readlink(b)
		return e1 == nil && e2 == nil && src == dst
	}
	if !left.Mode().IsRegular() || left.Size() != right.Size() || left.Mode()&0111 != right.Mode()&0111 {
		return false
	}
	hash := func(path string) ([]byte, error) {
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		sum := sha256.New()
		_, err = io.Copy(sum, f)
		return sum.Sum(nil), err
	}
	src, e1 := hash(a)
	dst, e2 := hash(b)
	return e1 == nil && e2 == nil && bytes.Equal(src, dst)
}

func importRepository(ctx context.Context, dir, source string, j *journal, row *OverlayResult, skipCommit bool) error {
	top, err := gitOutput(ctx, dir, "rev-parse", "--show-toplevel")
	if err != nil || filepath.Clean(top) != dir {
		return fmt.Errorf("expected an independent cloned repository at %s", dir)
	}
	branch, err := gitOutput(ctx, dir, "branch", "--show-current")
	if err != nil || branch != "main" {
		return fmt.Errorf("expected the generated main branch")
	}
	head, err := gitOutput(ctx, dir, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	origin, err := remoteIdentity(ctx, dir)
	if err != nil {
		return err
	}
	if row.Phase != "pending" && row.RemoteIdentity != origin {
		return fmt.Errorf("staging repository origin changed")
	}
	if row.Phase == "pending" {
		row.RemoteIdentity = origin
		status, err := gitOutput(ctx, dir, "status", "--porcelain")
		if err != nil {
			return err
		}
		if status != "" {
			return fmt.Errorf("generated repository already has local changes")
		}
		row.SourceDigest, err = sourceDigest(source)
		if err != nil {
			return err
		}
		row.BaseSHA = head
		row.Phase = "overlay"
		if err = j.save(); err != nil {
			return err
		}
	}
	if row.Phase == "overlay" {
		digest, err := sourceDigest(source)
		if err != nil {
			return err
		}
		if digest != row.SourceDigest {
			return fmt.Errorf("source changed since this import began; restore the original source to resume")
		}
		if head != row.BaseSHA {
			return fmt.Errorf("staging branch changed during overlay")
		}
		if err := verifyOverlayChanges(ctx, dir, source); err != nil {
			return err
		}
		stats, err := OverlayTree(source, dir)
		if err != nil {
			return err
		}
		after, err := sourceDigest(source)
		if err != nil || after != row.SourceDigest {
			return fmt.Errorf("source changed during overlay; restore it to resume")
		}
		row.Copied = stats.Copied
		row.Skipped = stats.Skipped
		if skipCommit {
			row.Phase = "local"
			return j.save()
		}
		if _, err := gitOutput(ctx, dir, "add", "-A"); err != nil {
			return err
		}
		files, err := gitOutput(ctx, dir, "diff", "--cached", "--name-only")
		if err != nil {
			return err
		}
		if files != "" {
			rctx, err := repo.Detect(dir)
			if err != nil {
				return err
			}
			if code, err := precommit.Check(rctx); err != nil || code != 0 {
				return fmt.Errorf("pre-commit validation failed")
			}
		}
		row.TreeSHA, err = gitOutput(ctx, dir, "write-tree")
		if err != nil {
			return err
		}
		row.Phase = "commit"
		if err := j.save(); err != nil {
			return err
		}
	}
	if row.Phase == "commit" {
		marker := "MainPath-Import: " + j.Result.ResumeID
		if head != row.BaseSHA {
			parent, err := gitOutput(ctx, dir, "show", "-s", "--format=%P", head)
			if err != nil {
				return err
			}
			body, err := gitOutput(ctx, dir, "show", "-s", "--format=%b", head)
			if err != nil {
				return err
			}
			tree, err := gitOutput(ctx, dir, "show", "-s", "--format=%T", head)
			if err != nil || parent != row.BaseSHA || body != marker || tree != row.TreeSHA {
				return fmt.Errorf("staging branch contains an unrelated commit")
			}
		} else {
			tree, err := gitOutput(ctx, dir, "write-tree")
			if err != nil || tree != row.TreeSHA {
				return fmt.Errorf("staged files changed after the import was prepared")
			}
			if _, err := gitOutput(ctx, dir, "diff", "--quiet"); err != nil {
				return fmt.Errorf("working files changed after the import was prepared")
			}
			baseTree, err := gitOutput(ctx, dir, "show", "-s", "--format=%T", head)
			if err != nil {
				return err
			}
			if tree != baseTree {
				if _, err = gitOutput(ctx, dir, "commit", "-m", "chore: import local source into MainPath", "-m", marker); err != nil {
					return err
				}
				head, err = gitOutput(ctx, dir, "rev-parse", "HEAD")
				if err != nil {
					return err
				}
			}
		}
		row.CommitSHA = head
		row.Phase = "push"
		if err := j.save(); err != nil {
			return err
		}
	}
	if row.Phase != "push" || head != row.CommitSHA {
		return fmt.Errorf("unexpected staging branch or saved import phase")
	}
	remote, err := remoteMain(ctx, dir)
	if err != nil {
		return err
	}
	if remote == row.BaseSHA && remote != row.CommitSHA {
		// No force or merge. If a push response is lost, the remote ref settles it.
		_, pushErr := gitOutput(ctx, dir, "push", "origin", row.CommitSHA+":refs/heads/main")
		remote, err = remoteMain(ctx, dir)
		if err != nil {
			return err
		}
		if pushErr != nil && remote == row.BaseSHA {
			return pushErr
		}
	}
	if remote != row.CommitSHA {
		if _, err = gitOutput(ctx, dir, "fetch", "origin", "refs/heads/main"); err != nil {
			return err
		}
		remote, err = gitOutput(ctx, dir, "rev-parse", "FETCH_HEAD")
		if err != nil {
			return err
		}
		if _, err = gitOutput(ctx, dir, "merge-base", "--is-ancestor", row.CommitSHA, remote); err != nil {
			return fmt.Errorf("remote main does not contain the import commit; reconcile before resuming")
		}
	}
	row.RemoteSHA = remote
	row.Phase = "pushed"
	return j.save()
}

func remoteMain(ctx context.Context, dir string) (string, error) {
	out, err := gitOutput(ctx, dir, "ls-remote", "--exit-code", "origin", "refs/heads/main")
	if err != nil {
		return "", err
	}
	fields := strings.Fields(out)
	if len(fields) != 2 || fields[1] != "refs/heads/main" {
		return "", fmt.Errorf("could not verify remote main")
	}
	return fields[0], nil
}
