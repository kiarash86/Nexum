package repo_test

import (
	"maps"
	"strings"
	"testing"

	"github.com/kiarash86/Nexum/internal/index"
	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/repo"
)

// snapshotOf stores one blob per path, whose content is the file name.
func snapshotOf(t *testing.T, r *repo.Repo, paths ...string) object.Snapshot {
	t.Helper()
	s := object.Snapshot{}
	for _, path := range paths {
		h, err := r.WriteBlob([]byte(path[strings.LastIndex(path, "/")+1:]))
		if err != nil {
			t.Fatal(err)
		}
		s[path] = h
	}
	return s
}

func build(t *testing.T, r *repo.Repo, s object.Snapshot) object.Hash {
	t.Helper()
	root, err := r.BuildTree(s)
	if err != nil {
		t.Fatal(err)
	}
	return root
}

func TestBuildTree_RoundTrip(t *testing.T) {
	r, _ := newRepo(t)
	s := snapshotOf(t, r, "README.md", "a.txt", "a/b.txt", "docs/x/y.md", "docs/z", "پوشه/متن")
	root := build(t, r, s)

	if got, err := r.Flatten(root); err != nil || !maps.Equal(got, s) {
		t.Errorf("Flatten = %v, %v; want %v", got, err, s)
	}
	tree, err := r.Tree(root)
	var names []string
	for _, e := range tree {
		names = append(names, e.Name)
	}
	if got := strings.Join(names, " "); err != nil || got != "README.md a a.txt docs پوشه" {
		t.Errorf("root entries = %q, %v", got, err)
	}
}

func TestBuildTree_SameFolderStoredAndReadOnce(t *testing.T) {
	r, k := newRepo(t)
	root := build(t, r, snapshotOf(t, r, "x/f", "y/f"))
	if n := k.CountObjects("trees"); n != 2 {
		t.Errorf("%d trees stored, want the root and one shared folder", n)
	}
	fresh, err := repo.Open(k.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fresh.Flatten(root); err != nil || fresh.Stats().Trees != 2 {
		t.Errorf("Flatten read %d trees, %v; want 2", fresh.Stats().Trees, err)
	}
}

func TestBuildTree_EmptyAndInvalid(t *testing.T) {
	r, _ := newRepo(t)
	if root := build(t, r, object.Snapshot{}); root != object.HashOf(nil) {
		t.Errorf("empty tree = %s", root)
	}
	if s, err := r.SnapshotOfCommit(object.Hash{}); err != nil || len(s) != 0 {
		t.Errorf("SnapshotOfCommit(zero) = %v, %v", s, err)
	}
	if _, err := r.BuildTree(snapshotOf(t, r, "a", "a/b")); err == nil {
		t.Error("a file and a folder with one name were accepted")
	}
}

func TestSnapshotOfCommitAndIndex(t *testing.T) {
	r, _ := newRepo(t)
	s := snapshotOf(t, r, "a", "d/b")
	h, err := r.WriteCommit(object.Commit{Tree: build(t, r, s), Author: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if got, err := r.SnapshotOfCommit(h); err != nil || !maps.Equal(got, s) {
		t.Errorf("SnapshotOfCommit = %v, %v", got, err)
	}

	x := &index.Index{}
	for _, path := range s.Paths() {
		if err := x.Set(index.Entry{Path: path, Hash: s[path]}); err != nil {
			t.Fatal(err)
		}
	}
	if err := r.SaveIndex(x); err != nil {
		t.Fatal(err)
	}
	if got, err := r.SnapshotOfIndex(); err != nil || !maps.Equal(got, s) {
		t.Errorf("SnapshotOfIndex = %v, %v", got, err)
	}
}
