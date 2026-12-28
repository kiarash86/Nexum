package graph_test

import (
	"errors"
	"testing"

	"github.com/kiarash86/Nexum/internal/graph"
	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/testkit"
)

// The fake source must satisfy the contract it stands in for.
var _ graph.CommitSource = (*testkit.FakeSource)(nil)

///////////////////////////////////////////////////////////////////////////////

// visit walks every ancestor of tip once, with a manual queue and a visited
// set, the way Ancestors will (5.1). It is the pattern for B-04.
func visit(src graph.CommitSource, tip object.Hash) (int, error)
{
	var queue []object.Hash
	var seen map[object.Hash]bool
	var head int
	var c object.Commit
	var p object.Hash
	var err error

	seen = map[object.Hash]bool{tip: true}
	queue = append(queue, tip)
	for head < len(queue) {
		c, err = src.Commit(queue[head])
		head++
		if err != nil {
			return 0, err
		}
		for _, p = range c.Parents {
			if !seen[p] {
				seen[p] = true
				queue = append(queue, p)
			}
		}
	}
	return len(queue), nil
}

///////////////////////////////////////////////////////////////////////////////

func TestCommitSource_EachCommitAskedOnce(t *testing.T) {
	cases := []struct {
		name string
		f    *testkit.Fixture
		tip  string
		want int
	}{
		{"linear", testkit.Linear(t, 6), "c6", 6},
		{"diamond", testkit.Diamond(t), "merge", 4},
		{"crisscross", testkit.CrissCross(t), "A", 4},
		{"neartrap", testkit.NearTrap(t), "B", 4},
	}
	for _, c := range cases {
		n, err := visit(c.f.Source, c.f.H(t, c.tip))
		if err != nil || n != c.want {
			t.Errorf("%s: visited %d (err %v), want %d", c.name, n, err, c.want)
		}
		if c.f.Source.MostCalls() != 1 {
			t.Errorf("%s: some commit was asked %d times, want 1", c.name, c.f.Source.MostCalls())
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestCommitSource_MissingParentIsNotFound(t *testing.T) {
	var f *testkit.Fixture
	var err error

	f = testkit.Linear(t, 2)
	_, err = visit(f.Source, object.HashOf([]byte("not in the library")))
	if !errors.Is(err, object.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}
