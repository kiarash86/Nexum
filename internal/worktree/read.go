package worktree

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// resolve turns a repository path into a file path. It refuses a path that
// leaves the root, enters .minigit or passes through a symlink.
func (w *Worktree) resolve(path string) (string, error) {
	local := filepath.FromSlash(path)
	if !filepath.IsLocal(local) || filepath.Clean(local) == "." {
		return "", fmt.Errorf("invalid path %q", path)
	}
	full := w.root
	parts := strings.Split(filepath.Clean(local), string(filepath.Separator))
	for i, part := range parts {
		if isRepoDir(part) {
			return "", fmt.Errorf("path %q is inside .minigit", path)
		}
		full = filepath.Join(full, part)
		if i == len(parts)-1 {
			break
		}
		info, err := os.Lstat(full)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return "", fmt.Errorf("path %q goes through a symlink", path)
		}
	}
	return full, nil
}

// Lstat describes what is at path without following a symlink. It returns
// object.ErrNotFound if nothing is there.
func (w *Worktree) Lstat(path string) (fs.FileInfo, error) {
	full, err := w.resolve(path)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(full)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%q: %w", path, object.ErrNotFound)
	}
	return info, err
}

// regular returns the file path of a regular file.
func (w *Worktree) regular(path string) (string, error) {
	info, err := w.Lstat(path)
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%q is not a regular file", path)
	}
	return w.resolve(path)
}

// ReadFile returns the content of a regular file.
func (w *Worktree) ReadFile(path string) ([]byte, error) {
	full, err := w.regular(path)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(full)
}

// HashFile returns the blob hash and size of a regular file, reading it in
// pieces so that large files need little memory.
func (w *Worktree) HashFile(path string) (object.Hash, int64, error) {
	full, err := w.regular(path)
	if err != nil {
		return object.Hash{}, 0, err
	}
	f, err := os.Open(full)
	if err != nil {
		return object.Hash{}, 0, err
	}
	defer f.Close()
	sum := sha256.New()
	size, err := io.Copy(sum, f)
	if err != nil {
		return object.Hash{}, 0, err
	}
	return object.Hash(sum.Sum(nil)), size, nil
}
