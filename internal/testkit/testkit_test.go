package testkit_test

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/kiarash86/Nexum/internal/testkit"
)

// A sample test: set up files, run a command, check what it did. Command
// tests follow the same shape.
func TestSample_RejectedCommandChangesNothing(t *testing.T) {
	r := testkit.New(t)
	r.Write("docs/یادداشت.txt", "سلام\n")
	before := r.StateDigest()

	res := r.Run("no-such-command")

	if res.Code != 2 || res.Stderr == "" || res.Stdout != "" {
		t.Errorf("Run = %+v, want exit code 2 and a message on stderr", res)
	}
	if r.StateDigest() != before {
		t.Error("a rejected command changed the files")
	}
	testkit.Golden(t, "sample", r.Read("docs/یادداشت.txt"))
}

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
	before = r.StateDigest()
	if err := os.Mkdir(filepath.Join(r.Dir, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	if r.StateDigest() == before {
		t.Error("a new empty directory went unnoticed")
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

// recorder notes a failure instead of failing the real test.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Helper()               {}
func (r *recorder) Errorf(string, ...any) { r.failed = true }
func (r *recorder) Fatalf(string, ...any) { r.failed = true }

// A helper that passes silently would hide bugs, so check that they fail.
func TestHelpersReportFailures(t *testing.T) {
	rec := &recorder{TB: t}
	testkit.New(rec).MustRun("no-such-command")
	if !rec.failed {
		t.Error("MustRun ignored a failing command")
	}
	if flag.Lookup("update").Value.String() == "true" {
		return // Golden would overwrite the file
	}
	rec = &recorder{TB: t}
	testkit.Golden(rec, "sample", "something else")
	if !rec.failed {
		t.Error("Golden ignored a difference")
	}
}
