package index

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// Entry is one staged file.
type Entry struct {
	Path    string // relative to the repository root, separated by '/'
	Hash    object.Hash
	Size    int64
	ModTime int64 // modification time of the file when staged, in nanoseconds
}

// Index is the staging area. Its entries are sorted by path byte-wise and it
// never holds both "a" and "a/b". The zero value is an empty index.
type Index struct {
	entries []Entry
	written int64 // modification time of the file it was loaded from
}

// find returns the position of path, or where it would be inserted.
func (x *Index) find(path string) (int, bool) {
	return slices.BinarySearchFunc(x.entries, path, func(e Entry, p string) int {
		return strings.Compare(e.Path, p)
	})
}

// Get returns the entry of path.
func (x *Index) Get(path string) (Entry, bool) {
	i, ok := x.find(path)
	if !ok {
		return Entry{}, false
	}
	return x.entries[i], true
}

// Entries returns a copy of the entries in path order.
func (x *Index) Entries() []Entry { return slices.Clone(x.entries) }

// Set adds e, or replaces the entry with the same path. A file where e needs a
// folder is removed, and so are the files inside a folder named like e.
func (x *Index) Set(e Entry) error {
	if !validPath(e.Path) {
		return fmt.Errorf("invalid index path %q", e.Path)
	}
	for i := range len(e.Path) {
		if e.Path[i] == '/' {
			x.Remove(e.Path[:i])
		}
	}
	x.RemovePrefix(e.Path)
	if i, found := x.find(e.Path); found {
		x.entries[i] = e
	} else {
		x.entries = slices.Insert(x.entries, i, e)
	}
	return nil
}

// Remove deletes the entry of path and reports whether there was one.
func (x *Index) Remove(path string) bool {
	i, found := x.find(path)
	if found {
		x.entries = slices.Delete(x.entries, i, i+1)
	}
	return found
}

// RemovePrefix deletes every entry inside the folder dir and returns their
// paths. An empty dir means the whole index.
func (x *Index) RemovePrefix(dir string) []string {
	prefix := ""
	if dir != "" {
		prefix = dir + "/"
	}
	// Byte-wise, all paths with the same prefix are next to each other.
	start, _ := x.find(prefix)
	end := start
	var removed []string
	for end < len(x.entries) && strings.HasPrefix(x.entries[end].Path, prefix) {
		removed = append(removed, x.entries[end].Path)
		end++
	}
	x.entries = slices.Delete(x.entries, start, end)
	return removed
}

// validPath accepts a relative path without empty, "." or ".." elements, and
// without the TAB and newline that separate the fields of the index file.
func validPath(path string) bool {
	for _, part := range strings.Split(path, "/") {
		if part == "" || part == "." || part == ".." {
			return false
		}
	}
	return !strings.ContainsAny(path, "\t\n")
}
