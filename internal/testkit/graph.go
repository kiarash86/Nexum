package testkit

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
)

// Graph fixtures: small histories drawn by hand, so a graph test never needs a
// real repository. A fixture is a Fixture (names <-> hashes) plus a FakeSource
// (the library the graph code asks for commits, with a visit counter).

const graphStart = 1_700_000_000 // time of the first drawn commit
const graphStep = 60             // seconds between neighbours in a drawing

///////////////////////////////////////////////////////////////////////////////

// FakeSource implements graph.CommitSource and counts every question asked.
type FakeSource struct {
	commits map[object.Hash]object.Commit
	calls   map[object.Hash]int
}

// Commit returns the commit under h, or an error wrapping object.ErrNotFound.
// The Parents slice is a copy, so callers cannot damage the source.
func (s *FakeSource) Commit(h object.Hash) (object.Commit, error) {
	var c object.Commit
	var ok bool

	s.calls[h]++
	c, ok = s.commits[h]
	if !ok {
		return object.Commit{}, fmt.Errorf("commit %s: %w", h, object.ErrNotFound)
	}
	c.Parents = slices.Clone(c.Parents)
	return c, nil
}

///////////////////////////////////////////////////////////////////////////////

// Calls says how many times h was asked for.
func (s *FakeSource) Calls(h object.Hash) int {
	return s.calls[h]
}

///////////////////////////////////////////////////////////////////////////////

// MostCalls is the biggest Calls value of any hash. A traversal that visits
// each commit once leaves it at 1 (or 0 if nothing was asked).
func (s *FakeSource) MostCalls() int {
	var most int
	var n int

	for _, n = range s.calls {
		most = max(most, n)
	}
	return most
}

///////////////////////////////////////////////////////////////////////////////

// ResetCalls forgets all questions, so one fixture can serve several traversals.
func (s *FakeSource) ResetCalls() {
	clear(s.calls)
}

///////////////////////////////////////////////////////////////////////////////

// Fixture is a drawn history. Commits have short names ("Y") in tests and
// ordinary hashes in the code under test.
type Fixture struct {
	Source *FakeSource
	hashes map[string]object.Hash
	names  map[object.Hash]string
}

// H returns the hash of the commit called name. It stops the test for an
// unknown name, so a typo cannot silently become the zero hash.
func (f *Fixture) H(t testing.TB, name string) object.Hash {
	t.Helper()
	var h object.Hash
	var ok bool

	h, ok = f.hashes[name]
	if !ok {
		t.Fatalf("fixture has no commit %q", name)
	}
	return h
}

///////////////////////////////////////////////////////////////////////////////

// Name turns a hash back into its drawing name; unknown hashes keep their
// short hex form. Use it to make failure messages readable.
func (f *Fixture) Name(h object.Hash) string {
	var name string
	var ok bool

	name, ok = f.names[h]
	if !ok {
		return h.String()[:object.ShortHashLen]
	}
	return name
}

///////////////////////////////////////////////////////////////////////////////

// Names turns many hashes into their drawing names, in the given order.
func (f *Fixture) Names(hs []object.Hash) []string {
	var out []string
	var h object.Hash

	for _, h = range hs {
		out = append(out, f.Name(h))
	}
	return out
}

///////////////////////////////////////////////////////////////////////////////

// Draw builds a fixture from lines of the form
//
//	name time [parent ...]
//
// where time is in seconds after the first commit. A parent must be drawn on
// an earlier line, so the drawing is a DAG by construction.
//
//	Draw(t, "root 0", "x 60 root", "y 120 root", "m 180 x y")
func Draw(t testing.TB, lines ...string) *Fixture {
	t.Helper()
	var f *Fixture
	var err error

	f, err = draw(lines)
	if err != nil {
		t.Fatalf("Draw: %v", err)
	}
	return f
}

///////////////////////////////////////////////////////////////////////////////

// draw is Draw without the test, so its errors can be tested.
func draw(lines []string) (*Fixture, error) {
	var f *Fixture
	var line string
	var err error

	f = &Fixture{
		Source: &FakeSource{
			commits: map[object.Hash]object.Commit{},
			calls:   map[object.Hash]int{},
		},
		hashes: map[string]object.Hash{},
		names:  map[object.Hash]string{},
	}
	for _, line = range lines {
		err = f.add(line)
		if err != nil {
			return nil, fmt.Errorf("line %q: %w", line, err)
		}
	}
	return f, nil
}

///////////////////////////////////////////////////////////////////////////////

// add draws one line.
func (f *Fixture) add(line string) error {
	var words []string
	var name string
	var secs int64
	var parents []object.Hash
	var h object.Hash
	var ok bool
	var err error
	var i int

	words = strings.Fields(line)
	if len(words) < 2 {
		return fmt.Errorf("want \"name time [parent ...]\"")
	}
	name = words[0]
	_, taken := f.hashes[name]
	if taken {
		return fmt.Errorf("name %q is drawn twice", name)
	}
	secs, err = strconv.ParseInt(words[1], 10, 64)
	if err != nil {
		return fmt.Errorf("bad time: %w", err)
	}
	for i = 2; i < len(words); i++ {
		h, ok = f.hashes[words[i]]
		if !ok {
			return fmt.Errorf("parent %q is not drawn yet", words[i])
		}
		parents = append(parents, h)
	}
	if len(parents) > 2 {
		return fmt.Errorf("a commit has at most two parents")
	}
	f.put(name, secs, parents)
	return nil
}

///////////////////////////////////////////////////////////////////////////////

// put stores one commit. Its hash comes from its name, so it is stable
// from run to run and different for every name.
func (f *Fixture) put(name string, secs int64, parents []object.Hash) {
	var h object.Hash
	var c object.Commit

	h = object.HashOf([]byte("fixture commit " + name))
	c = object.Commit{
		Tree:    object.HashOf([]byte("fixture tree " + name)),
		Parents: parents,
		Author:  "tester",
		Time:    graphStart + secs,
		Message: name,
	}
	f.hashes[name] = h
	f.names[h] = name
	f.Source.commits[h] = c
}

///////////////////////////////////////////////////////////////////////////////

// Linear is c1 <- c2 <- ... <- cn, the newest last (for log, bisect, simple
// merge bases). It stops the test if n < 1.
func Linear(t testing.TB, n int) *Fixture {
	t.Helper()
	var lines []string
	var i int

	if n < 1 {
		t.Fatalf("Linear(%d): want at least one commit", n)
	}
	for i = 1; i <= n; i++ {
		line := fmt.Sprintf("c%d %d", i, i*graphStep)
		if i > 1 {
			line += fmt.Sprintf(" c%d", i-1)
		}
		lines = append(lines, line)
	}
	return Draw(t, lines...)
}

///////////////////////////////////////////////////////////////////////////////

// Diamond is a fork that comes back together:
//
//	root <- left  <- merge
//	root <- right <- merge     (merge's parents: left, right)
func Diamond(t testing.TB) *Fixture {
	t.Helper()
	return Draw(t,
		"root 0",
		"left 60 root",
		"right 120 root",
		"merge 180 left right",
	)
}

///////////////////////////////////////////////////////////////////////////////

// CrissCross has two merge bases, a and b (spec p.20):
//
//	root <- a, root <- b
//	A (parents a, b)   B (parents a, b)
func CrissCross(t testing.TB) *Fixture {
	t.Helper()
	return Draw(t,
		"root 0",
		"a 60 root",
		"b 120 root",
		"A 180 a b",
		"B 240 a b",
	)
}

///////////////////////////////////////////////////////////////////////////////

// SkewedClock is a history whose middle commit was made on a fast clock:
// the parent "mid" is newer than its child "tip". Date order prints
// mid, tip, base; topological order must print tip, mid, base.
func SkewedClock(t testing.TB) *Fixture {
	t.Helper()
	return Draw(t,
		"base 100",
		"mid 900 base",
		"tip 400 mid",
	)
}

///////////////////////////////////////////////////////////////////////////////

// EqualTimestamps is a diamond where every commit has the same time, so the
// order is decided only by the tie-break (smaller hash first).
func EqualTimestamps(t testing.TB) *Fixture {
	t.Helper()
	return Draw(t,
		"root 0",
		"x 0 root",
		"y 0 root",
		"m 0 x y",
	)
}

///////////////////////////////////////////////////////////////////////////////

// ExampleP17 is the merge-base figure of the spec (p.17):
//
//	A=D -> C -> Y -> X
//	B=F -> E -> Y
//
// SA = {D,C,Y,X}, SB = {F,E,Y,X}, the only merge base is Y.
func ExampleP17(t testing.TB) *Fixture {
	t.Helper()
	return Draw(t,
		"X 0",
		"Y 60 X",
		"C 120 Y",
		"D 180 C",
		"E 240 Y",
		"F 300 E",
	)
}

///////////////////////////////////////////////////////////////////////////////

// NearTrap is a history where the first common commit that a BFS from B
// meets is NOT the merge base (the warning on spec p.17):
//
//	A -> Y -> X
//	B (parents X, F),  F -> Y
//
// BFS from B reaches X (one step) before Y (two steps), but X is an
// ancestor of Y, so the answer is Y.
func NearTrap(t testing.TB) *Fixture {
	t.Helper()
	return Draw(t,
		"X 0",
		"Y 60 X",
		"A 120 Y",
		"F 180 Y",
		"B 240 X F",
	)
}
