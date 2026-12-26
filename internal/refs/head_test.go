package refs_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kiarash86/Nexum/internal/refs"
)

func initRefs(t *testing.T) (*refs.Refs, string) {
	t.Helper()
	r, dir := newRefs(t)
	if err := r.Init(); err != nil {
		t.Fatal(err)
	}
	return r, dir
}

func checkHead(t *testing.T, r *refs.Refs, want refs.Head) {
	t.Helper()
	if got, err := r.ReadHead(); err != nil || got != want {
		t.Errorf("ReadHead = %+v, %v; want %+v", got, err, want)
	}
}

func TestInit_StartsOnUnbornMain(t *testing.T) {
	r, dir := initRefs(t)
	data, err := os.ReadFile(filepath.Join(dir, "HEAD"))
	if err != nil || string(data) != "ref: refs/heads/main\n" {
		t.Errorf("HEAD = %q, %v", data, err)
	}
	h, err := r.ReadHead()
	if err != nil || h.Branch != "main" || !h.Unborn() || h.Detached() {
		t.Errorf("ReadHead = %+v, %v", h, err)
	}
	if names, err := r.ListBranches(); err != nil || len(names) != 0 {
		t.Errorf("a new repository lists %q, %v", names, err)
	}
}

func TestHead_FollowsItsBranch(t *testing.T) {
	r, _ := initRefs(t)
	writeBranch(t, r, "main", hashA)
	checkHead(t, r, refs.Head{Branch: "main", Commit: hashA})
}

func TestHead_DetachAndReturn(t *testing.T) {
	r, _ := initRefs(t)
	if err := r.WriteHead(refs.Head{Commit: hashB}); err != nil {
		t.Fatal(err)
	}
	// Moving a branch does not move a detached HEAD.
	writeBranch(t, r, "main", hashA)
	checkHead(t, r, refs.Head{Commit: hashB})

	if err := r.WriteHead(refs.Head{Branch: "main"}); err != nil {
		t.Fatal(err)
	}
	checkHead(t, r, refs.Head{Branch: "main", Commit: hashA})
}

func TestWriteHead_Rejects(t *testing.T) {
	r, _ := initRefs(t)
	for _, h := range []refs.Head{{}, {Branch: "a/b"}} {
		if r.WriteHead(h) == nil {
			t.Errorf("WriteHead(%+v) succeeded", h)
		}
	}
	checkHead(t, r, refs.Head{Branch: "main"})
}

func TestReadHead_Damaged(t *testing.T) {
	r, dir := newRefs(t)
	if _, err := r.ReadHead(); err == nil {
		t.Error("ReadHead without a HEAD file succeeded")
	}
	for _, content := range []string{"", "junk\n", "ref: main\n", "ref: refs/heads/../x\n"} {
		writeFile(t, filepath.Join(dir, "HEAD"), content)
		if h, err := r.ReadHead(); err == nil {
			t.Errorf("HEAD %q read as %+v", content, h)
		}
	}
	// A damaged branch file is reported, not treated as unborn.
	writeBranch(t, r, "main", hashA)
	writeFile(t, filepath.Join(dir, "refs", "heads", "main"), "junk\n")
	writeFile(t, filepath.Join(dir, "HEAD"), "ref: refs/heads/main\n")
	if _, err := r.ReadHead(); err == nil {
		t.Error("a damaged branch was ignored")
	}
}
