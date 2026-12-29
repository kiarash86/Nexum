package graph_test

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/kiarash86/Nexum/internal/graph"
	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/testkit"
)

///////////////////////////////////////////////////////////////////////////////

// sorted turns hashes into one string of names, so results compare easily.
func sorted(f *testkit.Fixture, hs []object.Hash) string {
	var names []string

	names = f.Names(hs)
	slices.Sort(names)
	return strings.Join(names, " ")
}

///////////////////////////////////////////////////////////////////////////////

func TestAncestors(t *testing.T) {
	cases := []struct {
		name string
		f    *testkit.Fixture
		tip  string
		want string
	}{
		{"root", testkit.Linear(t, 3), "c1", "c1"},
		{"linear", testkit.Linear(t, 3), "c3", "c1 c2 c3"},
		{"diamond", testkit.Diamond(t), "merge", "left merge right root"},
		{"spec p17", testkit.ExampleP17(t), "D", "C D X Y"},
		{"crisscross", testkit.CrissCross(t), "A", "A a b root"},
	}
	for _, c := range cases {
		got, err := graph.Ancestors(c.f.Source, c.f.H(t, c.tip))
		if err != nil || sorted(c.f, got) != c.want {
			t.Errorf("%s: got %q (err %v), want %q", c.name, sorted(c.f, got), err, c.want)
		}
		if c.f.Source.MostCalls() != 1 {
			t.Errorf("%s: a commit was read %d times", c.name, c.f.Source.MostCalls())
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestIsAncestor(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"Y", "Y", true}, // itself
		{"X", "F", true},
		{"F", "X", false}, // wrong direction
		{"C", "F", false}, // side branch
	}
	f := testkit.ExampleP17(t)
	for _, c := range cases {
		got, err := graph.IsAncestor(f.Source, f.H(t, c.a), f.H(t, c.b))
		if err != nil || got != c.want {
			t.Errorf("IsAncestor(%s, %s) = %v (err %v), want %v", c.a, c.b, got, err, c.want)
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestBetween(t *testing.T) {
	cases := []struct {
		name    string
		exclude []string
		include string
		want    string
	}{
		{"rev-list D..F", []string{"D"}, "F", "E F"},
		{"rev-list F..D", []string{"F"}, "D", "C D"},
		{"same commit", []string{"D"}, "D", ""},
		{"include is older", []string{"D"}, "Y", ""},
		{"nothing excluded", nil, "Y", "X Y"},
		{"two excluded", []string{"C", "E"}, "F", "F"},
	}
	for _, c := range cases {
		var exclude []object.Hash

		f := testkit.ExampleP17(t)
		for _, name := range c.exclude {
			exclude = append(exclude, f.H(t, name))
		}
		got, err := graph.Between(f.Source, exclude, f.H(t, c.include))
		if err != nil || sorted(f, got) != c.want {
			t.Errorf("%s: got %q (err %v), want %q", c.name, sorted(f, got), err, c.want)
		}
		if f.Source.MostCalls() > 1 {
			t.Errorf("%s: a commit was read %d times", c.name, f.Source.MostCalls())
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestAncestors_UnknownCommit(t *testing.T) {
	f := testkit.Linear(t, 2)
	bad := object.HashOf([]byte("missing"))
	tip := f.H(t, "c2")

	_, err1 := graph.Ancestors(f.Source, bad)
	_, err2 := graph.IsAncestor(f.Source, tip, bad)
	_, err3 := graph.Between(f.Source, []object.Hash{bad}, tip)
	_, err4 := graph.Between(f.Source, nil, bad)
	for i, err := range []error{err1, err2, err3, err4} {
		if !errors.Is(err, object.ErrNotFound) {
			t.Errorf("call %d: err = %v, want ErrNotFound", i+1, err)
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

// reach is the slow and obvious answer: a depth-first recursion.
func reach(parents [][]int, i int, seen map[int]bool) {
	if seen[i] {
		return
	}
	seen[i] = true
	for _, p := range parents[i] {
		reach(parents, p, seen)
	}
}

///////////////////////////////////////////////////////////////////////////////

// randomDAG draws commits n0..n<size-1>; parents[i] lists the parents of n<i>.
func randomDAG(t *testing.T, rng *rand.Rand, size int) (*testkit.Fixture, [][]int) {
	var lines []string

	t.Helper()
	parents := make([][]int, size)
	for i := range size {
		line := fmt.Sprintf("n%d %d", i, i)
		if i > 0 {
			parents[i] = append(parents[i], rng.IntN(i))
			second := rng.IntN(i)
			if second != parents[i][0] && rng.IntN(3) == 0 {
				parents[i] = append(parents[i], second)
			}
		}
		for _, p := range parents[i] {
			line += fmt.Sprintf(" n%d", p)
		}
		lines = append(lines, line)
	}
	return testkit.Draw(t, lines...), parents
}

///////////////////////////////////////////////////////////////////////////////

// Random DAGs with a fixed seed: the BFS must agree with the recursion.
func TestBetween_RandomDAG(t *testing.T) {
	const rounds, size = 200, 30
	rng := rand.New(rand.NewPCG(1, 2))

	for round := range rounds {
		f, parents := randomDAG(t, rng, size)
		a, b := rng.IntN(size), rng.IntN(size)

		inA, inB := map[int]bool{}, map[int]bool{}
		reach(parents, a, inA)
		reach(parents, b, inB)
		var want []string
		for i := range inB {
			if !inA[i] {
				want = append(want, fmt.Sprintf("n%d", i))
			}
		}
		slices.Sort(want)

		got, err := graph.Between(f.Source, []object.Hash{f.H(t, fmt.Sprintf("n%d", a))}, f.H(t, fmt.Sprintf("n%d", b)))
		if err != nil || sorted(f, got) != strings.Join(want, " ") {
			t.Fatalf("round %d, n%d..n%d: got %q (err %v), want %q", round, a, b, sorted(f, got), err, strings.Join(want, " "))
		}
		if f.Source.MostCalls() > 1 {
			t.Fatalf("round %d: a commit was read twice", round)
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

// A near target is found without reading the old history.
func TestIsAncestor_StopsEarly(t *testing.T) {
	var reads int

	f := testkit.Linear(t, 100)
	got, err := graph.IsAncestor(f.Source, f.H(t, "c99"), f.H(t, "c100"))
	for i := 1; i <= 100; i++ {
		reads += f.Source.Calls(f.H(t, fmt.Sprintf("c%d", i)))
	}
	if err != nil || !got || reads != 2 {
		t.Fatalf("got %v, %d reads (err %v), want true with 2 reads", got, reads, err)
	}
}

///////////////////////////////////////////////////////////////////////////////

// Blue reaches X one step from B, long before red does. X must still be
// dropped, so the two sides may not stop where they first meet.
func TestBetween_LateMeeting(t *testing.T) {
	f := testkit.NearTrap(t)
	got, err := graph.Between(f.Source, []object.Hash{f.H(t, "A")}, f.H(t, "B"))
	if err != nil || sorted(f, got) != "B F" {
		t.Fatalf("got %q (err %v), want %q", sorted(f, got), err, "B F")
	}
}
