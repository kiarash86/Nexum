package object

import (
	"maps"
	"slices"
)

// Kind says what an object is.
type Kind string

// The kinds of objects in the object store.
const (
	KindBlob   Kind = "blob"   // the bytes of one file
	KindTree   Kind = "tree"   // one directory
	KindCommit Kind = "commit" // one point in history
)

// TreeEntry is one file or subdirectory of a Tree.
type TreeEntry struct {
	Kind Kind // KindBlob or KindTree
	Hash Hash
	Name string // one path element, without '/', TAB or newline
}

// Tree is one directory. Its stored form lists the entries sorted by name,
// byte-wise, so equal directories always have equal hashes.
type Tree []TreeEntry

// Commit is one point in history.
type Commit struct {
	Tree    Hash
	Parents []Hash // none for the first commit, two for a merge
	Author  string // without newlines
	Time    int64  // Unix seconds
	Message string
}

// Snapshot is a whole tree flattened: it maps each file's path, relative to
// the repository root and separated by '/', to its blob hash. An empty
// snapshot is valid. A stored snapshot never holds both "a" and "a/b".
type Snapshot map[string]Hash

// Paths returns the paths in byte order. Use it wherever a snapshot is
// printed, stored or hashed, because map iteration order is random.
func (s Snapshot) Paths() []string {
	return slices.Sorted(maps.Keys(s))
}
