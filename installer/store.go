package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// An absent file differs from an empty one. Keep the original across updates.
type file struct {
	Exists bool
	Data   []byte
	Mode   fs.FileMode
}
type record struct {
	Component string
	Original  file
	Installed string
}
type change struct {
	Path          string
	Before, After file
}
type store struct {
	home  *os.Root
	state string
}

func (f file) equal(g file) bool {
	return f.Exists == g.Exists && f.Mode == g.Mode && bytes.Equal(f.Data, g.Data)
}
func (f file) digest() string {
	if !f.Exists {
		return "missing"
	}
	return fmt.Sprintf("%x", sha256.Sum256(f.Data))
}
func content(b []byte) file {
	if runtime.GOOS == "windows" {
		return file{true, b, 0666}
	}
	return file{true, b, 0600}
}

// Reject even links that would stay in the home. os.Root also bounds resolution
// if a path changes between validation and use.
func read(root *os.Root, path string) (file, error) {
	if !filepath.IsLocal(path) || filepath.Clean(path) != path || path == "." {
		return file{}, fmt.Errorf("unsafe path %q", path)
	}
	for p := path; p != "."; p = filepath.Dir(p) {
		info, err := root.Lstat(p)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return file{}, err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return file{}, fmt.Errorf("linked path %s, use manual installation", p)
		}
		if p == path && (!info.Mode().IsRegular() || info.Size() > 32<<20) {
			return file{}, fmt.Errorf("unsupported file %s", p)
		}
	}
	info, err := root.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return file{}, nil
	}
	if err != nil {
		return file{}, err
	}
	b, err := root.ReadFile(path)
	return file{true, b, info.Mode().Perm()}, err
}

func (s store) write(path string, value file) error {
	if !value.Exists {
		return s.home.Remove(path)
	}
	dir := filepath.Dir(path)
	if err := s.home.MkdirAll(dir, 0700); err != nil {
		return err
	}
	var id [12]byte
	if _, err := rand.Read(id[:]); err != nil {
		return err
	}
	tmp := filepath.Join(dir, fmt.Sprintf(".dots-%x", id))
	f, err := s.home.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer s.home.Remove(tmp)
	if _, err = f.Write(value.Data); err == nil {
		err = f.Chmod(value.Mode)
	}
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return s.home.Rename(tmp, path)
}

func (s store) apply(c change) error {
	current, err := read(s.home, c.Path)
	if err != nil {
		return err
	}
	if current.equal(c.After) {
		return nil
	}
	if !current.equal(c.Before) {
		return fmt.Errorf("changed during operation: %s", c.Path)
	}
	return s.write(c.Path, c.After)
}

func (s store) journal() string  { return filepath.Join(s.state, "pending.json") }
func (s store) manifest() string { return filepath.Join(s.state, "files.json") }

func (s store) rollback(changes []change) error {
	var failures []error
	for i := len(changes) - 1; i >= 0; i-- {
		c := changes[i]
		if err := s.apply(change{c.Path, c.After, c.Before}); err != nil {
			failures = append(failures, err)
		}
	}
	if len(failures) > 0 {
		return errors.Join(failures...)
	}
	return s.home.Remove(s.journal())
}

func (s store) commit(changes []change) error {
	if len(changes) == 0 {
		return nil
	}
	lock := filepath.Join(s.state, "lock")
	if err := s.home.MkdirAll(s.state, 0700); err != nil {
		return err
	}
	if err := s.home.Mkdir(lock, 0700); err != nil {
		return fmt.Errorf("installer lock %s: %w", lock, err)
	}
	defer s.home.Remove(lock)
	pending, err := read(s.home, s.journal())
	if err != nil {
		return err
	}
	if pending.Exists {
		return errors.New("unfinished transaction, run recover")
	}
	data, err := json.Marshal(changes)
	if err != nil {
		return err
	}
	if len(data) > 32<<20 {
		return errors.New("backup exceeds 32 MiB")
	}
	if err = s.write(s.journal(), content(data)); err != nil {
		return err
	}
	for i, c := range changes {
		var current file
		current, err = read(s.home, c.Path)
		if err == nil && !current.equal(c.Before) {
			err = fmt.Errorf("file changed since preview: %s", c.Path)
		}
		if err == nil {
			err = s.write(c.Path, c.After)
		}
		if err != nil {
			return errors.Join(err, s.rollback(changes[:i]))
		}
	}
	return s.home.Remove(s.journal())
}

func (s store) recover() error {
	lock := filepath.Join(s.state, "lock")
	pending, err := read(s.home, s.journal())
	if err != nil {
		return err
	}
	if !pending.Exists {
		return errors.New("no interrupted transaction")
	}
	if err = s.home.Mkdir(lock, 0700); err != nil {
		return fmt.Errorf("check for a running installer before removing stale %s: %w", lock, err)
	}
	defer s.home.Remove(lock)
	var changes []change
	if err = json.Unmarshal(pending.Data, &changes); err != nil {
		return err
	}
	return s.rollback(changes)
}
