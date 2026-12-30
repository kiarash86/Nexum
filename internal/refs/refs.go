package refs

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// Refs reads and writes HEAD and the branches of one .minigit directory.
type Refs struct {
	dir string
}

// New returns the refs of the .minigit directory dir.
func New(dir string) *Refs { return &Refs{dir: dir} }

func (r *Refs) headsDir() string { return filepath.Join(r.dir, "refs", "heads") }

// ReadBranch returns the commit of a branch. It returns object.ErrNotFound if
// there is no such branch, which includes every invalid name.
func (r *Refs) ReadBranch(name string) (object.Hash, error) {
	notFound := fmt.Errorf("branch %q: %w", name, object.ErrNotFound)
	if !ValidBranchName(name) {
		return object.Hash{}, notFound
	}
	data, err := os.ReadFile(filepath.Join(r.headsDir(), name))
	if errors.Is(err, fs.ErrNotExist) {
		return object.Hash{}, notFound
	}
	if err != nil {
		return object.Hash{}, err
	}
	h, err := object.ParseHash(strings.TrimRight(string(data), "\r\n"))
	if err != nil {
		return object.Hash{}, fmt.Errorf("corrupt branch %q: %w", name, err)
	}
	return h, nil
}

// WriteBranch points a branch at a commit, creating the branch if needed.
func (r *Refs) WriteBranch(name string, h object.Hash) error {
	if !ValidBranchName(name) {
		return fmt.Errorf("invalid branch name %q", name)
	}
	if h.IsZero() {
		return fmt.Errorf("branch %q needs a commit", name)
	}
	return writeAtomic(filepath.Join(r.headsDir(), name), h.String()+"\n")
}

// ListBranches returns the names of all branches in byte order.
func (r *Refs) ListBranches() ([]string, error) {
	entries, err := os.ReadDir(r.headsDir()) // sorted by name
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		// This also skips temporary files, whose names start with a dot.
		if ValidBranchName(e.Name()) {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

// writeAtomic replaces path through a temporary file in the same folder, so a
// ref is never left half written.
func writeAtomic(path, content string) (err error) {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	defer func() {
		if err != nil {
			os.Remove(tmp.Name())
		}
	}()
	_, err = tmp.WriteString(content)
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
