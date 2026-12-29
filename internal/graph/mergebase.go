package graph

import (
	"slices"

	"github.com/kiarash86/Nexum/internal/object"
)

///////////////////////////////////////////////////////////////////////////////

// MergeBases returns the nearest common ancestors of a and b: the common ones
// that are not an ancestor of another common one. They are sorted by hash.
// A criss-cross history has two or more; unrelated histories have none.
//
// Red walks from a and blue from b; a commit with both colours is common.
// The first meeting is not the answer (spec p.17), so both walks finish.
// Time: O(V + E), plus sorting the result. Memory: O(V).
func MergeBases(src CommitSource, a, b object.Hash) ([]object.Hash, error) {
	var r *reader
	var red, blue *side
	var common, bases []object.Hash
	var older map[object.Hash]bool
	var h, p object.Hash
	var err error

	r = newReader(src)
	red = newSide(a)
	blue = newSide(b)
	err = r.walkBoth(red, blue)
	if err != nil {
		return nil, err
	}

	for _, h = range blue.queue {
		if red.seen[h] {
			common = append(common, h)
		}
	}

	// Every parent of a common commit is common too, and it is not nearest.
	older = map[object.Hash]bool{}
	for _, h = range common {
		for _, p = range r.parents[h] {
			older[p] = true
		}
	}
	for _, h = range common {
		if !older[h] {
			bases = append(bases, h)
		}
	}
	slices.SortFunc(bases, object.Hash.Compare)
	return bases, nil
}
