package repo

import (
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// Flatten reads the tree h, with all folders below it, into a snapshot.
func (r *Repo) Flatten(h object.Hash) (object.Snapshot, error) {
	type folder struct {
		hash   object.Hash
		prefix string
	}
	snapshot := object.Snapshot{}
	stack := []folder{{hash: h}}
	for len(stack) > 0 {
		dir := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		tree, err := r.Tree(dir.hash)
		if err != nil {
			return nil, err
		}
		for _, e := range tree {
			if e.Kind == object.KindTree {
				stack = append(stack, folder{e.Hash, dir.prefix + e.Name + "/"})
			} else {
				snapshot[dir.prefix+e.Name] = e.Hash
			}
		}
	}
	return snapshot, nil
}

// SnapshotOfCommit returns the files of a commit. The zero hash, as on a branch
// without commits, gives an empty snapshot.
func (r *Repo) SnapshotOfCommit(h object.Hash) (object.Snapshot, error) {
	if h.IsZero() {
		return object.Snapshot{}, nil
	}
	c, err := r.Commit(h)
	if err != nil {
		return nil, err
	}
	return r.Flatten(c.Tree)
}

// SnapshotOfIndex returns the staged files.
func (r *Repo) SnapshotOfIndex() (object.Snapshot, error) {
	x, err := r.LoadIndex()
	if err != nil {
		return nil, err
	}
	snapshot := object.Snapshot{}
	for _, e := range x.Entries() {
		snapshot[e.Path] = e.Hash
	}
	return snapshot, nil
}

// BuildTree stores the trees of snapshot, from the deepest folders up, and
// returns the hash of the root tree. Stored trees are not written again.
func (r *Repo) BuildTree(snapshot object.Snapshot) (object.Hash, error) {
	return r.buildTree(snapshot, snapshot.Paths(), "")
}

// buildTree stores the tree of the folder prefix, whose files are paths.
func (r *Repo) buildTree(snapshot object.Snapshot, paths []string, prefix string) (object.Hash, error) {
	var tree object.Tree
	for i := 0; i < len(paths); {
		name, _, isFolder := strings.Cut(paths[i][len(prefix):], "/")
		if !isFolder {
			tree = append(tree, object.TreeEntry{Kind: object.KindBlob, Hash: snapshot[paths[i]], Name: name})
			i++
			continue
		}
		// In byte order the files of one folder are next to each other.
		sub := prefix + name + "/"
		end := i + 1
		for end < len(paths) && strings.HasPrefix(paths[end], sub) {
			end++
		}
		h, err := r.buildTree(snapshot, paths[i:end], sub)
		if err != nil {
			return object.Hash{}, err
		}
		tree = append(tree, object.TreeEntry{Kind: object.KindTree, Hash: h, Name: name})
		i = end
	}
	// EncodeTree rejects a name that is both a file and a folder.
	data, err := object.EncodeTree(tree)
	if err != nil {
		return object.Hash{}, err
	}
	return r.store.Put(object.KindTree, data)
}
