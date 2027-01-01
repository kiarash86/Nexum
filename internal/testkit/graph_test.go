package testkit

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
)

///////////////////////////////////////////////////////////////////////////////

func TestFakeSource_CountsCalls(t *testing.T) {
	var f *Fixture
	var x object.Hash

	f = Linear(t, 3)
	x = f.H(t, "c2")
	if f.Source.MostCalls() != 0 {
		t.Fatal("a new source has been asked nothing")
	}
	f.Source.Commit(x)
	f.Source.Commit(x)
	f.Source.Commit(f.H(t, "c1"))
	if f.Source.Calls(x) != 2 || f.Source.MostCalls() != 2 {
		t.Fatalf("calls of c2 = %d, most = %d, want 2 and 2", f.Source.Calls(x), f.Source.MostCalls())
	}
	f.Source.ResetCalls()
	if f.Source.MostCalls() != 0 {
		t.Fatal("ResetCalls must forget everything")
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestFakeSource_UnknownHash(t *testing.T) {
	var f *Fixture
	var err error

	f = Linear(t, 2)
	_, err = f.Source.Commit(object.HashOf([]byte("nobody")))
	if !errors.Is(err, object.ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestFakeSource_ParentsAreACopy(t *testing.T) {
	var f *Fixture
	var c, again object.Commit

	f = Diamond(t)
	c, _ = f.Source.Commit(f.H(t, "merge"))
	c.Parents[0] = object.Hash{}
	again, _ = f.Source.Commit(f.H(t, "merge"))
	if again.Parents[0] != f.H(t, "left") {
		t.Fatal("changing a returned commit changed the source")
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestFixtures_Shapes(t *testing.T) {
	cases := []struct {
		name    string
		f       *Fixture
		commits int
		parents map[string][]string // commit -> its parents, in order
	}{
		{"linear", Linear(t, 4), 4, map[string][]string{"c1": nil, "c4": {"c3"}}},
		{"diamond", Diamond(t), 4, map[string][]string{"root": nil, "merge": {"left", "right"}}},
		{"crisscross", CrissCross(t), 5, map[string][]string{"A": {"a", "b"}, "B": {"a", "b"}, "a": {"root"}}},
		{"skewed", SkewedClock(t), 3, map[string][]string{"tip": {"mid"}, "mid": {"base"}}},
		{"equal", EqualTimestamps(t), 4, map[string][]string{"m": {"x", "y"}}},
		{"p17", ExampleP17(t), 6, map[string][]string{"D": {"C"}, "F": {"E"}, "E": {"Y"}, "C": {"Y"}, "Y": {"X"}}},
		{"neartrap", NearTrap(t), 5, map[string][]string{"B": {"X", "F"}, "F": {"Y"}, "A": {"Y"}}},
	}
	for _, c := range cases {
		if len(c.f.Source.commits) != c.commits {
			t.Errorf("%s: %d commits, want %d", c.name, len(c.f.Source.commits), c.commits)
		}
		for name, want := range c.parents {
			got, err := c.f.Source.Commit(c.f.H(t, name))
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(c.f.Names(got.Parents), want) && !(len(got.Parents) == 0 && len(want) == 0) {
				t.Errorf("%s: parents of %s = %v, want %v", c.name, name, c.f.Names(got.Parents), want)
			}
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestFixtures_Clocks(t *testing.T) {
	var f *Fixture
	var mid, tip object.Commit

	f = SkewedClock(t)
	mid, _ = f.Source.Commit(f.H(t, "mid"))
	tip, _ = f.Source.Commit(f.H(t, "tip"))
	if mid.Time <= tip.Time {
		t.Fatal("SkewedClock: the parent must be newer than its child")
	}

	f = EqualTimestamps(t)
	mid, _ = f.Source.Commit(f.H(t, "x"))
	tip, _ = f.Source.Commit(f.H(t, "y"))
	if mid.Time != tip.Time {
		t.Fatal("EqualTimestamps: x and y must have the same time")
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestDraw_Mistakes(t *testing.T) {
	cases := []struct {
		name  string
		lines []string
		want  string
	}{
		{"parent not drawn", []string{"a 0 ghost"}, "not drawn yet"},
		{"drawn twice", []string{"a 0", "a 1"}, "drawn twice"},
		{"bad time", []string{"a soon"}, "bad time"},
		{"too short", []string{"a"}, "want"},
		{"three parents", []string{"a 0", "b 1", "c 2", "d 3 a b c"}, "at most two"},
	}
	for _, c := range cases {
		_, err := draw(c.lines)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want it to contain %q", c.name, err, c.want)
		}
	}
}

///////////////////////////////////////////////////////////////////////////////

func TestFixture_Name(t *testing.T) {
	var f *Fixture
	var other object.Hash

	f = Diamond(t)
	if f.Name(f.H(t, "left")) != "left" {
		t.Fatal("Name must undo H")
	}
	other = object.HashOf([]byte("stranger"))
	if f.Name(other) != other.String()[:object.ShortHashLen] {
		t.Fatal("an unknown hash is shown in its short form")
	}
}
