package repo_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kiarash86/Nexum/internal/index"
	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/refs"
	"github.com/kiarash86/Nexum/internal/repo"
	"github.com/kiarash86/Nexum/internal/testkit"
)

// past is older than any index written during a test, so files that carry it
// are not racy.
var past = time.Unix(1_600_000_000, 0)

func setTime(t *testing.T, k *testkit.Repo, name string, when time.Time) {
	t.Helper()
	if err := os.Chtimes(filepath.Join(k.Dir, filepath.FromSlash(name)), when, when); err != nil {
		t.Fatal(err)
	}
}

// stage writes a file and adds it to the index, as "add" will.
func stage(t *testing.T, r *repo.Repo, k *testkit.Repo, name, content string) {
	t.Helper()
	k.Write(name, content)
	setTime(t, k, name, past)
	h, err := r.WriteBlob([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	x, err := r.LoadIndex()
	if err != nil {
		t.Fatal(err)
	}
	e := index.Entry{Path: name, Hash: h, Size: int64(len(content)), ModTime: past.UnixNano()}
	if err := x.Set(e); err != nil {
		t.Fatal(err)
	}
	if err := r.SaveIndex(x); err != nil {
		t.Fatal(err)
	}
}

// commitIndex commits the staged files on main, as "commit" will.
func commitIndex(t *testing.T, r *repo.Repo, k *testkit.Repo) {
	t.Helper()
	s, err := r.SnapshotOfIndex()
	if err != nil {
		t.Fatal(err)
	}
	h, err := r.WriteCommit(object.Commit{Tree: build(t, r, s), Author: "a"})
	if err != nil {
		t.Fatal(err)
	}
	if err := refs.New(filepath.Join(k.Dir, repo.DirName)).WriteBranch("main", h); err != nil {
		t.Fatal(err)
	}
}

func checkChanges(t *testing.T, r *repo.Repo, want repo.LocalChanges) {
	t.Helper()
	got, err := r.LocalChanges()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("LocalChanges = %+v, want %+v", got, want)
	}
}

func TestLocalChanges_CleanReadsNothing(t *testing.T) {
	r, k := newRepo(t)
	stage(t, r, k, "a", "1")
	stage(t, r, k, "dir/b", "2")
	commitIndex(t, r, k)

	checkChanges(t, r, repo.LocalChanges{})
	if n := r.Stats().Files; n != 0 {
		t.Errorf("%d unchanged files were read", n)
	}
}

func TestLocalChanges_AllKinds(t *testing.T) {
	r, k := newRepo(t)
	for _, name := range []string{"keep", "mod", "del", "staged-mod", "staged-del"} {
		stage(t, r, k, name, name)
	}
	commitIndex(t, r, k)

	k.Write("mod", "changed")
	k.Remove("del")
	stage(t, r, k, "staged-mod", "new content")
	x, err := r.LoadIndex()
	if err != nil {
		t.Fatal(err)
	}
	x.Remove("staged-del")
	if err := r.SaveIndex(x); err != nil {
		t.Fatal(err)
	}
	stage(t, r, k, "added", "new")
	k.Write("untracked", "u")
	before := k.StateDigest()

	checkChanges(t, r, repo.LocalChanges{
		Staged:    []repo.Change{{Path: "added", Kind: repo.Added}, {Path: "staged-del", Kind: repo.Deleted}, {Path: "staged-mod", Kind: repo.Modified}},
		Unstaged:  []repo.Change{{Path: "del", Kind: repo.Deleted}, {Path: "mod", Kind: repo.Modified}},
		Untracked: []string{"staged-del", "untracked"},
	})
	if k.StateDigest() != before {
		t.Error("LocalChanges changed something")
	}
}

func TestLocalChanges_BeforeFirstCommit(t *testing.T) {
	r, k := newRepo(t)
	stage(t, r, k, "a", "1")
	checkChanges(t, r, repo.LocalChanges{Staged: []repo.Change{{Path: "a", Kind: repo.Added}}})
}

// A change of the same size, within one tick of the clock, is still seen.
func TestLocalChanges_Racy(t *testing.T) {
	r, k := newRepo(t)
	stage(t, r, k, "r", "aaa")
	commitIndex(t, r, k)
	setTime(t, k, ".minigit/index", past) // now "r" is as new as the index
	k.Write("r", "bbb")
	setTime(t, k, "r", past)

	checkChanges(t, r, repo.LocalChanges{Unstaged: []repo.Change{{Path: "r", Kind: repo.Modified}}})
}
