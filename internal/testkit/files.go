package testkit

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// The names given to these methods are relative to the repository root and
// separated by '/'.

func (r *Repo) path(name string) string {
	return filepath.Join(r.Dir, filepath.FromSlash(name))
}

// Write creates or replaces a file, creating its directories.
func (r *Repo) Write(name, content string) {
	r.t.Helper()
	path := r.path(name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		r.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		r.t.Fatal(err)
	}
}

// Read returns the content of a file.
func (r *Repo) Read(name string) string {
	r.t.Helper()
	data, err := os.ReadFile(r.path(name))
	if err != nil {
		r.t.Fatal(err)
	}
	return string(data)
}

// Remove deletes a file, or a directory with everything in it.
func (r *Repo) Remove(name string) {
	r.t.Helper()
	if err := os.RemoveAll(r.path(name)); err != nil {
		r.t.Fatal(err)
	}
}

// Exists reports whether a file or directory is there.
func (r *Repo) Exists(name string) bool {
	r.t.Helper()
	_, err := os.Lstat(r.path(name))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		r.t.Fatal(err)
	}
	return err == nil
}
