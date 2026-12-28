package testkit

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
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

// StateDigest hashes the names and contents of all files and directories, both
// the working files and .minigit, except the object store. A command that
// fails must leave it unchanged.
func (r *Repo) StateDigest() string {
	r.t.Helper()
	objects := r.path(".minigit/objects")
	sum := sha256.New()
	// WalkDir visits names in lexical order, so the digest is deterministic.
	err := filepath.WalkDir(r.Dir, func(path string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case d.IsDir() && path == objects:
			return fs.SkipDir
		}
		name, err := filepath.Rel(r.Dir, path)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if d.IsDir() {
			// Directories count too, so a leftover empty one is noticed.
			fmt.Fprintf(sum, "%q dir\n", name)
			return nil
		}
		var content []byte
		if d.Type()&fs.ModeSymlink != 0 {
			var target string
			target, err = os.Readlink(path)
			content = []byte(target)
		} else {
			content, err = os.ReadFile(path)
		}
		if err != nil {
			return err
		}
		// The name is quoted and the length written first, so two different
		// sets of files can never produce the same input.
		fmt.Fprintf(sum, "%q %v %d\n", name, d.Type(), len(content))
		sum.Write(content)
		return nil
	})
	if err != nil {
		r.t.Fatalf("StateDigest: %v", err)
	}
	return hex.EncodeToString(sum.Sum(nil))
}

// CountObjects returns the number of files in the object store. Given kinds
// ("blobs", "trees", "commits"), it counts only those.
func (r *Repo) CountObjects(kinds ...string) int {
	r.t.Helper()
	if len(kinds) == 0 {
		kinds = []string{"blobs", "trees", "commits"}
	}
	count := 0
	for _, kind := range kinds {
		entries, err := os.ReadDir(r.path(".minigit/objects/" + kind))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			r.t.Fatal(err)
		}
		count += len(entries)
	}
	return count
}
