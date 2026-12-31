package repo

import (
	"fmt"
	"slices"

	"github.com/kiarash86/Nexum/internal/object"
)

// Commit returns the commit h, reading it from disk at most once. With this
// method a Repo is a graph.CommitSource.
func (r *Repo) Commit(h object.Hash) (object.Commit, error) {
	c, ok := r.commits[h]
	if !ok {
		data, err := r.store.Get(object.KindCommit, h)
		if err != nil {
			return object.Commit{}, err
		}
		if c, err = object.DecodeCommit(data); err != nil {
			return object.Commit{}, fmt.Errorf("commit %s: %w", h.Short(), err)
		}
		r.commits[h] = c
		r.stats.Commits++
	}
	c.Parents = slices.Clone(c.Parents) // the caller must not change the cache
	return c, nil
}

// Tree returns the tree h, reading it from disk at most once.
func (r *Repo) Tree(h object.Hash) (object.Tree, error) {
	t, ok := r.trees[h]
	if !ok {
		data, err := r.store.Get(object.KindTree, h)
		if err != nil {
			return nil, err
		}
		if t, err = object.DecodeTree(data); err != nil {
			return nil, fmt.Errorf("tree %s: %w", h.Short(), err)
		}
		r.trees[h] = t
		r.stats.Trees++
	}
	return slices.Clone(t), nil
}

// WriteCommit stores c and returns its hash.
func (r *Repo) WriteCommit(c object.Commit) (object.Hash, error) {
	data, err := object.EncodeCommit(c)
	if err != nil {
		return object.Hash{}, err
	}
	return r.store.Put(object.KindCommit, data)
}

// WriteBlob stores the content of a file and returns its hash.
func (r *Repo) WriteBlob(data []byte) (object.Hash, error) {
	return r.store.Put(object.KindBlob, data)
}

// ReadBlob returns the file content stored under h.
func (r *Repo) ReadBlob(h object.Hash) ([]byte, error) {
	return r.store.Get(object.KindBlob, h)
}
