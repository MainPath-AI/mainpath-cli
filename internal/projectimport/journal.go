package projectimport

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type journal struct {
	Version int    `json:"version"`
	Plan    string `json:"plan"`
	Result  Result `json:"result"`
	path    string
}

func digest(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(data))
}

func canonicalPath(path string) (string, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	real, err := filepath.EvalSymlinks(path)
	if err == nil {
		return real, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	parent := filepath.Dir(path)
	if parent == path {
		return "", err
	}
	real, err = canonicalPath(parent)
	return filepath.Join(real, filepath.Base(path)), err
}

func inside(parent, path string) bool {
	rel, err := filepath.Rel(parent, path)
	return err == nil && (rel == "." || filepath.IsLocal(rel))
}

// The binding names the journal. The random ID is durable before the first POST.
func openJournal(root, binding, plan, resumeID string) (*journal, func(), error) {
	dir := filepath.Join(root, "imports")
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, nil, err
	}
	path := filepath.Join(dir, binding+".json")
	f, err := os.OpenFile(path+".lock", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, nil, err
	}
	if err := lockImport(f); err != nil {
		f.Close()
		return nil, nil, fmt.Errorf("import already running or journal unavailable")
	}
	closeLock := func() { _ = f.Close() }
	j := &journal{path: path, Version: 1, Plan: plan}
	data, err := os.ReadFile(path)
	switch {
	case err == nil:
		if err = json.Unmarshal(data, j); err != nil || j.Version != 1 || j.Result.ResumeID == "" {
			closeLock()
			return nil, nil, fmt.Errorf("invalid import journal; preserve it before recovery")
		}
		if resumeID != "" && resumeID != j.Result.ResumeID {
			closeLock()
			return nil, nil, fmt.Errorf("resume ID does not match this source, project, user and organization")
		}
	case os.IsNotExist(err):
		if strings.TrimSpace(resumeID) != "" {
			closeLock()
			return nil, nil, fmt.Errorf("no matching saved import for this source, project, user and organization")
		}
		var id [16]byte
		if _, err = rand.Read(id[:]); err == nil {
			id[6] = id[6]&0x0f | 0x40
			id[8] = id[8]&0x3f | 0x80
			j.Result.ResumeID = fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
			err = j.advance("create")
		}
		if err != nil {
			closeLock()
			return nil, nil, err
		}
	default:
		closeLock()
		return nil, nil, err
	}
	return j, closeLock, nil
}

func (j *journal) advance(phase string) error {
	j.Result.Phase = phase
	return j.save()
}

func (j *journal) save() error {
	data, err := json.Marshal(j)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(j.path), ".import-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(f.Name(), j.path); err != nil {
		return err
	}
	return syncJournalDir(filepath.Dir(j.path))
}
