package repo_test

import (
	"errors"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
)

func TestCommit_ReadOnce(t *testing.T) {
	r, _ := newRepo(t)
	parent := object.HashOf([]byte("parent"))
	h, err := r.WriteCommit(object.Commit{Tree: object.HashOf(nil), Parents: []object.Hash{parent}, Author: "a", Message: "m"})
	if err != nil {
		t.Fatal(err)
	}
	c, err := r.Commit(h)
	if err != nil {
		t.Fatal(err)
	}
	c.Parents[0] = object.Hash{} // must not reach the cache

	again, err := r.Commit(h)
	if err != nil || again.Message != "m" || again.Parents[0] != parent {
		t.Errorf("Commit = %+v, %v", again, err)
	}
	if got := r.Stats().Commits; got != 1 {
		t.Errorf("commits read %d times", got)
	}
}

func TestObjects_Missing(t *testing.T) {
	r, _ := newRepo(t)
	h := object.HashOf([]byte("nothing"))
	if _, err := r.Commit(h); !errors.Is(err, object.ErrNotFound) {
		t.Errorf("Commit: err = %v", err)
	}
	if _, err := r.Tree(h); !errors.Is(err, object.ErrNotFound) {
		t.Errorf("Tree: err = %v", err)
	}
}

func TestBlobs(t *testing.T) {
	r, _ := newRepo(t)
	h, err := r.WriteBlob([]byte("content"))
	if err != nil {
		t.Fatal(err)
	}
	if data, err := r.ReadBlob(h); err != nil || string(data) != "content" {
		t.Errorf("ReadBlob = %q, %v", data, err)
	}
}
