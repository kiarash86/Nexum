package graph_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/kiarash86/Nexum/internal/graph"
	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/testkit"
)

///////////////////////////////////////////////////////////////////////////////

func TestMergeBases(t *testing.T) {
	cases := []struct {
		name string
		f    *testkit.Fixture
		a, b string
		want string
	}{
		{"spec p17", testkit.ExampleP17(t), "D", "F", "Y"},
		{"linear", testkit.Linear(t, 5), "c5", "c2", "c2"},
		{"same commit", testkit.Linear(t, 3), "c3", "c3", "c3"},
		{"diamond", testkit.Diamond(t), "left", "right", "root"},
		{"crisscross", testkit.CrissCross(t), "A", "B", "a b"},
		{"bfs trap", testkit.NearTrap(t), "A", "B", "Y"},
		{"unrelated", testkit.Draw(t, "p 0", "q 60"), "p", "q", ""},
	}
	for _, c := range cases {
		got, err := graph.MergeBases(c.f.Source, c.f.H(t, c.a), c.f.H(t, c.b))
		if err != nil || sorted(c.f, got) != c.want {
			t.Errorf("%s: got %q (err %v), want %q", c.name, sorted(c.f, got), err, c.want)
		}
		if !slices.IsSortedFunc(got, object.Hash.Compare) {
			t.Errorf("%s: result is not sorted by hash", c.name)
		}
		if c.f.Source.MostCalls() != 1 {
			t.Errorf("%s: a commit was read %d times", c.name, c.f.Source.MostCalls())
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestMergeBases_UnknownCommit(t *testing.T) {
	f := testkit.Linear(t, 2)
	bad := object.HashOf([]byte("missing"))
	tip := f.H(t, "c2")

	_, err1 := graph.MergeBases(f.Source, bad, tip)
	_, err2 := graph.MergeBases(f.Source, tip, bad)
	for i, err := range []error{err1, err2} {
		if !errors.Is(err, object.ErrNotFound) {
			t.Errorf("call %d: err = %v, want ErrNotFound", i+1, err)
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

// The brute force follows the definition: a common ancestor is a merge base
// if no other common ancestor can reach it.
func TestMergeBases_RandomDAG(t *testing.T) {
	const rounds, size = 300, 30
	rng := rand.New(rand.NewPCG(3, 4))

	for round := range rounds {
		f, parents := randomDAG(t, rng, size)
		a, b := rng.IntN(size), rng.IntN(size)

		inA, inB := map[int]bool{}, map[int]bool{}
		reach(parents, a, inA)
		reach(parents, b, inB)
		var want []object.Hash
		for x := range size {
			if !inA[x] || !inB[x] {
				continue
			}
			nearest := true
			for y := range size {
				if y != x && inA[y] && inB[y] {
					below := map[int]bool{}
					reach(parents, y, below)
					nearest = nearest && !below[x]
				}
			}
			if nearest {
				want = append(want, f.H(t, fmt.Sprintf("n%d", x)))
			}
		}
		slices.SortFunc(want, object.Hash.Compare)

		got, err := graph.MergeBases(f.Source, f.H(t, fmt.Sprintf("n%d", a)), f.H(t, fmt.Sprintf("n%d", b)))
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("round %d, n%d and n%d: got %v (err %v), want %v", round, a, b, f.Names(got), err, f.Names(want))
		}
		if f.Source.MostCalls() > 1 {
			t.Fatalf("round %d: a commit was read twice", round)
		}
	}
}
