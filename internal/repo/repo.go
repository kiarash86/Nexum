package repo

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/kiarash86/Nexum/internal/index"
	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/refs"
	"github.com/kiarash86/Nexum/internal/store"
	"github.com/kiarash86/Nexum/internal/worktree"
)

// DirName is the folder, inside the root, that holds a repository's data.
const DirName = ".minigit"

// Repo is one repository: its working directory and its .minigit folder.
// Objects never change, so each commit and tree is read only once.
type Repo struct {
	dir      string // the .minigit folder
	store    *store.Store
	refs     *refs.Refs
	worktree *worktree.Worktree
	commits  map[object.Hash]object.Commit
	trees    map[object.Hash]object.Tree
	stats    Stats
}

// Stats counts what was read from disk, so that tests can check that nothing
// is read without need.
type Stats struct {
	Commits int // commit objects
	Trees   int // tree objects
	Files   int // working files hashed by LocalChanges
}

func newRepo(root string) *Repo {
	dir := filepath.Join(root, DirName)
	return &Repo{
		dir:      dir,
		store:    store.New(filepath.Join(dir, "objects")),
		refs:     refs.New(dir),
		worktree: worktree.New(root),
		commits:  map[object.Hash]object.Commit{},
		trees:    map[object.Hash]object.Tree{},
	}
}

// Init creates a repository in root. It is built in a temporary folder and
// then renamed, so a failed Init leaves nothing behind.
func Init(root string) (r *Repo, err error) {
	final := filepath.Join(root, DirName)
	if _, err := os.Lstat(final); err == nil {
		return nil, &object.UserError{Msg: "repository already exists"}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	tmp, err := os.MkdirTemp(root, DirName+"-init-*")
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(tmp)
		}
	}()
	if err := os.Chmod(tmp, 0o755); err != nil {
		return nil, err
	}
	if err := store.New(filepath.Join(tmp, "objects")).Init(); err != nil {
		return nil, err
	}
	if err := refs.New(tmp).Init(); err != nil {
		return nil, err
	}
	if err := (&index.Index{}).Save(filepath.Join(tmp, "index")); err != nil {
		return nil, err
	}
	if err := os.Rename(tmp, final); err != nil {
		return nil, err
	}
	return newRepo(root), nil
}

// Open opens the repository in root. It returns object.ErrNotRepository when
// root has no .minigit folder.
func Open(root string) (*Repo, error) {
	info, err := os.Stat(filepath.Join(root, DirName))
	if errors.Is(err, fs.ErrNotExist) || err == nil && !info.IsDir() {
		return nil, object.ErrNotRepository
	}
	if err != nil {
		return nil, err
	}
	return newRepo(root), nil
}

// Head returns the state of HEAD.
func (r *Repo) Head() (refs.Head, error) { return r.refs.ReadHead() }

// LoadIndex reads the index.
func (r *Repo) LoadIndex() (*index.Index, error) {
	return index.Load(filepath.Join(r.dir, "index"))
}

// SaveIndex writes the index.
func (r *Repo) SaveIndex(x *index.Index) error {
	return x.Save(filepath.Join(r.dir, "index"))
}

// Stats returns how much has been read from disk.
func (r *Repo) Stats() Stats { return r.stats }
