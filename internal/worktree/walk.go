package worktree

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// Worktree is the working directory of one repository.
type Worktree struct {
	root string
}

// New returns the working directory rooted at root.
func New(root string) *Worktree { return &Worktree{root: filepath.Clean(root)} }

// File is one regular file of the working directory.
type File struct {
	Path    string // relative to the root, separated by '/'
	Size    int64
	ModTime int64 // nanoseconds since the Unix epoch
}

// isRepoDir ignores case, as Windows and macOS file systems do.
func isRepoDir(name string) bool { return strings.EqualFold(name, ".minigit") }

// Walk returns every regular file, sorted by path byte-wise. It skips .minigit
// and symlinks, so empty folders do not show up either.
func (w *Worktree) Walk() ([]File, error) {
	var files []File
	// The trailing separator makes a root that is a symlink be followed.
	start := w.root + string(filepath.Separator)
	err := filepath.WalkDir(start, func(full string, d fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case full == start:
			return nil
		case isRepoDir(d.Name()):
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		case !d.IsDir() && !d.Type().IsRegular():
			return nil // symlinks, sockets and the like
		}
		name, err := filepath.Rel(w.root, full)
		if err != nil {
			return err
		}
		name = filepath.ToSlash(name)
		if strings.ContainsAny(d.Name(), "\t\n") {
			return &object.UserError{Msg: fmt.Sprintf("file name contains a tab or newline: %q", name)}
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if os.IsNotExist(err) {
			return nil // deleted while walking
		}
		if err != nil {
			return err
		}
		files = append(files, File{Path: name, Size: info.Size(), ModTime: info.ModTime().UnixNano()})
		return nil
	})
	if err != nil {
		return nil, err
	}
	// WalkDir sorts each folder, but "a.txt" comes before "a/b" byte-wise.
	slices.SortFunc(files, func(a, b File) int { return strings.Compare(a.Path, b.Path) })
	return files, nil
}
