package testkit_test

import (
	"testing"

	"github.com/kiarash86/Nexum/internal/testkit"
)

func TestFiles(t *testing.T) {
	r := testkit.New(t)
	r.Write("a/b.txt", "one")
	if !r.Exists("a/b.txt") || r.Read("a/b.txt") != "one" {
		t.Fatal("the written file is not there")
	}
	r.Remove("a")
	if r.Exists("a/b.txt") || r.Exists("a") {
		t.Error("Remove left the directory behind")
	}
}

func TestStateDigest(t *testing.T) {
	r := testkit.New(t)
	r.Write(".minigit/HEAD", "ref: refs/heads/main\n")
	base := r.StateDigest()

	r.Write(".minigit/objects/blobs/x", "a new object")
	if r.StateDigest() != base {
		t.Error("the object store must not affect the digest")
	}
	for _, name := range []string{"work.txt", ".minigit/HEAD", ".minigit/index.tmp"} {
		before := r.StateDigest()
		r.Write(name, "changed")
		if r.StateDigest() == before {
			t.Errorf("a change to %s went unnoticed", name)
		}
	}
	before := r.StateDigest()
	r.Remove("work.txt")
	if r.StateDigest() == before {
		t.Error("removing a file went unnoticed")
	}
}

func TestCountObjects(t *testing.T) {
	r := testkit.New(t)
	if n := r.CountObjects(); n != 0 {
		t.Fatalf("CountObjects without a repository = %d", n)
	}
	r.Write(".minigit/objects/blobs/a", "")
	r.Write(".minigit/objects/trees/b", "")
	if all, blobs := r.CountObjects(), r.CountObjects("blobs"); all != 2 || blobs != 1 {
		t.Errorf("CountObjects = %d, blobs = %d; want 2 and 1", all, blobs)
	}
}

func TestClockAndAuthor(t *testing.T) {
	r := testkit.New(t)
	getenv := r.Env(nil, nil).Getenv
	check := func(key, want string) {
		t.Helper()
		if got := getenv(key); got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}
	check("MINIGIT_TIMESTAMP", "1700000000")
	check("MINIGIT_AUTHOR", "tester")
	r.Tick()
	r.SetAuthor("Ali")
	check("MINIGIT_TIMESTAMP", "1700000060")
	check("MINIGIT_AUTHOR", "Ali")
}
