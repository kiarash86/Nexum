package index_test

import (
	"slices"
	"testing"

	"github.com/kiarash86/Nexum/internal/index"
	"github.com/kiarash86/Nexum/internal/object"
)

func entry(path string) index.Entry {
	return index.Entry{Path: path, Hash: object.HashOf([]byte(path)), Size: int64(len(path)), ModTime: 5}
}

func build(t *testing.T, paths ...string) *index.Index {
	t.Helper()
	x := &index.Index{}
	for _, p := range paths {
		if err := x.Set(entry(p)); err != nil {
			t.Fatal(err)
		}
	}
	return x
}

func checkPaths(t *testing.T, x *index.Index, want ...string) {
	t.Helper()
	var got []string
	for _, e := range x.Entries() {
		got = append(got, e.Path)
	}
	if !slices.Equal(got, want) {
		t.Errorf("paths = %q, want %q", got, want)
	}
}

func TestSet_KeepsPathOrder(t *testing.T) {
	x := build(t, "b", "a/c", "a.txt", "یادداشت", "B")
	checkPaths(t, x, "B", "a.txt", "a/c", "b", "یادداشت")

	changed := entry("b")
	changed.Size = 99
	if err := x.Set(changed); err != nil {
		t.Fatal(err)
	}
	if got, ok := x.Get("b"); !ok || got != changed {
		t.Errorf("Get(b) = %+v, %v", got, ok)
	}
	checkPaths(t, x, "B", "a.txt", "a/c", "b", "یادداشت")
}

func TestSet_ResolvesFileAndFolder(t *testing.T) {
	x := build(t, "a", "a.txt", "a-b")
	checkPaths(t, x, "a", "a-b", "a.txt")
	if err := x.Set(entry("a/b/c")); err != nil {
		t.Fatal(err)
	}
	checkPaths(t, x, "a-b", "a.txt", "a/b/c") // the file "a" made way

	x = build(t, "x/y/z", "x/w", "x.txt")
	if err := x.Set(entry("x")); err != nil {
		t.Fatal(err)
	}
	checkPaths(t, x, "x", "x.txt") // the folder "x" made way
}

func TestSet_RejectsBadPaths(t *testing.T) {
	x := &index.Index{}
	for _, p := range []string{"", ".", "..", "/a", "a/", "a//b", "a/../b", "a\tb", "a\nb"} {
		if x.Set(entry(p)) == nil {
			t.Errorf("Set(%q) succeeded", p)
		}
	}
	checkPaths(t, x)
}

func TestRemove(t *testing.T) {
	x := build(t, "dir/a", "dir/b/c", "dir.txt", "dirx/y")
	if x.Remove("dir") || !x.Remove("dir.txt") {
		t.Error("Remove reported the wrong result")
	}
	if got := x.RemovePrefix("dir"); !slices.Equal(got, []string{"dir/a", "dir/b/c"}) {
		t.Errorf("RemovePrefix = %q", got)
	}
	checkPaths(t, x, "dirx/y")
	x.RemovePrefix("")
	checkPaths(t, x)
	if _, ok := x.Get("dirx/y"); ok {
		t.Error("Get found a removed entry")
	}
}
