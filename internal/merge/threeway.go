// Package merge implements the pure three-way merge.
package merge

import (
	"maps"
	"slices"
	"strings"

	"github.com/kiarash86/Nexum/internal/object"
)

// ThreeWay merges ours and theirs against base. A missing key means "no file".
// It returns the merged snapshot and the sorted list of conflicting paths.
func ThreeWay(base, ours, theirs object.Snapshot) (object.Snapshot, []string) {
	all := object.Snapshot{}
	maps.Copy(all, base)
	maps.Copy(all, ours)
	maps.Copy(all, theirs)

	merged := object.Snapshot{}
	var conflicts []string
	for _, path := range all.Paths() {
		hash, ok := mergeOne(base[path], ours[path], theirs[path])
		if !ok {
			conflicts = append(conflicts, path)
		} else if !hash.IsZero() {
			merged[path] = hash
		}
	}

	conflicts = append(conflicts, fileDirConflicts(merged)...)
	slices.Sort(conflicts)
	return merged, slices.Compact(conflicts)
}

// mergeOne decides the result for one path. A zero hash means "no file".
// ok is false when the two sides conflict.
func mergeOne(base, ours, theirs object.Hash) (result object.Hash, ok bool) {
	switch {
	case ours == theirs: // both sides agree
		return ours, true
	case base == ours: // only theirs changed
		return theirs, true
	case base == theirs: // only ours changed
		return ours, true
	default: // both changed, differently
		return object.Hash{}, false
	}
}

// fileDirConflicts returns the paths that need one name to be both a file
// and a directory, such as "a" and "a/b".
func fileDirConflicts(s object.Snapshot) []string {
	var bad []string
	for path := range s {
		for i := strings.LastIndex(path, "/"); i > 0; i = strings.LastIndex(path[:i], "/") {
			if _, isFile := s[path[:i]]; isFile {
				bad = append(bad, path, path[:i])
			}
		}
	}
	return bad
}
