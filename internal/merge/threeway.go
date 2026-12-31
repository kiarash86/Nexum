// Package merge implements the pure three-way merge.
package merge

import "github.com/kiarash86/Nexum/internal/object"

// ThreeWay merges ours and theirs against base. A missing key means "no file".
// It returns the merged snapshot and the sorted list of conflicting paths.
// Stub: the implementation is task C-03.
func ThreeWay(base, ours, theirs object.Snapshot) (object.Snapshot, []string) {
	return nil, nil
}
