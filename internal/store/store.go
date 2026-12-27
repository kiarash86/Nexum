package store

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kiarash86/Nexum/internal/object"
)

// Store keeps objects in a directory, usually .minigit/objects, with one
// folder per kind. Each object is a file named by the SHA-256 of its bytes.
type Store struct {
	root string
}

// New returns the store in root.
func New(root string) *Store { return &Store{root: root} }

// Init creates the folders of all three kinds.
func (s *Store) Init() error {
	for _, name := range []string{"blobs", "trees", "commits"} {
		if err := os.MkdirAll(filepath.Join(s.root, name), 0o755); err != nil {
			return err
		}
	}
	return nil
}

// dir returns the folder that holds objects of the given kind.
func (s *Store) dir(kind object.Kind) (string, error) {
	switch kind {
	case object.KindBlob:
		return filepath.Join(s.root, "blobs"), nil
	case object.KindTree:
		return filepath.Join(s.root, "trees"), nil
	case object.KindCommit:
		return filepath.Join(s.root, "commits"), nil
	}
	return "", fmt.Errorf("invalid object kind %q", kind)
}

// path returns the file that holds the object.
func (s *Store) path(kind object.Kind, h object.Hash) (string, error) {
	dir, err := s.dir(kind)
	return filepath.Join(dir, h.String()), err
}

// Has reports whether the object is stored.
func (s *Store) Has(kind object.Kind, h object.Hash) (bool, error) {
	path, err := s.path(kind, h)
	if err != nil {
		return false, err
	}
	_, err = os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	return err == nil, err
}

// Put stores data as an object of the given kind and returns its hash.
// Content that is already stored is not written again.
func (s *Store) Put(kind object.Kind, data []byte) (object.Hash, error) {
	h := object.HashOf(data)
	found, err := s.Has(kind, h)
	if err != nil {
		return object.Hash{}, err
	}
	if found {
		return h, nil
	}
	path, err := s.path(kind, h)
	if err != nil {
		return object.Hash{}, err
	}
	if err := writeAtomic(path, data); err != nil {
		return object.Hash{}, fmt.Errorf("storing %s %s: %w", kind, h.Short(), err)
	}
	return h, nil
}

// writeAtomic writes data to a temporary file next to path and renames it, so
// path never holds a partial object.
func writeAtomic(path string, data []byte) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, "tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(tmp.Name())
		}
	}()
	_, err = tmp.Write(data)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// Get returns the bytes of an object. It returns object.ErrNotFound for a
// missing object, and another error for a damaged one.
func (s *Store) Get(kind object.Kind, h object.Hash) ([]byte, error) {
	path, err := s.path(kind, h)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%s %s: %w", kind, h, object.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	if object.HashOf(data) != h {
		return nil, fmt.Errorf("corrupt %s %s: content does not match its name", kind, h)
	}
	return data, nil
}
