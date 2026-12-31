package repo

import (
	"slices"
	"strings"

	"github.com/kiarash86/Nexum/internal/worktree"
)

// ChangeKind says how a file differs.
type ChangeKind int

// The kinds of change.
const (
	Added ChangeKind = iota + 1
	Modified
	Deleted
)

// Change is one file that differs.
type Change struct {
	Path string
	Kind ChangeKind
}

// LocalChanges are the differences between HEAD, the index and the working
// files. Each list is sorted by path.
type LocalChanges struct {
	Staged    []Change // the index against HEAD
	Unstaged  []Change // the working files against the index
	Untracked []string // working files that are not in the index
}

// Clean reports whether no tracked file has changed. Untracked files do not
// count.
func (c LocalChanges) Clean() bool { return len(c.Staged) == 0 && len(c.Unstaged) == 0 }

// LocalChanges compares HEAD, the index and the working files. It changes
// nothing, reads a file only if its size and time cannot rule a change out, and
// never reads an untracked file.
func (r *Repo) LocalChanges() (LocalChanges, error) {
	head, err := r.Head()
	if err != nil {
		return LocalChanges{}, err
	}
	committed, err := r.SnapshotOfCommit(head.Commit)
	if err != nil {
		return LocalChanges{}, err
	}
	x, err := r.LoadIndex()
	if err != nil {
		return LocalChanges{}, err
	}
	files, err := r.worktree.Walk()
	if err != nil {
		return LocalChanges{}, err
	}

	var changes LocalChanges
	staged := x.Entries()
	for _, e := range staged {
		if old, ok := committed[e.Path]; !ok {
			changes.Staged = append(changes.Staged, Change{e.Path, Added})
		} else if old != e.Hash {
			changes.Staged = append(changes.Staged, Change{e.Path, Modified})
		}
	}
	for _, path := range committed.Paths() {
		if _, ok := x.Get(path); !ok {
			changes.Staged = append(changes.Staged, Change{path, Deleted})
		}
	}
	slices.SortFunc(changes.Staged, func(a, b Change) int { return strings.Compare(a.Path, b.Path) })

	onDisk := make(map[string]worktree.File, len(files))
	for _, f := range files {
		onDisk[f.Path] = f
		if _, ok := x.Get(f.Path); !ok {
			changes.Untracked = append(changes.Untracked, f.Path)
		}
	}
	for _, e := range staged {
		f, ok := onDisk[e.Path]
		if !ok {
			changes.Unstaged = append(changes.Unstaged, Change{e.Path, Deleted})
			continue
		}
		if x.Unchanged(e.Path, f.Size, f.ModTime) {
			continue
		}
		h, _, err := r.worktree.HashFile(e.Path)
		if err != nil {
			return LocalChanges{}, err
		}
		r.stats.Files++
		if h != e.Hash {
			changes.Unstaged = append(changes.Unstaged, Change{e.Path, Modified})
		}
	}
	return changes, nil
}
