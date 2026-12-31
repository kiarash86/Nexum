package repo_test

import (
	"errors"
	"os"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/repo"
	"github.com/kiarash86/Nexum/internal/testkit"
)

func newRepo(t *testing.T) (*repo.Repo, *testkit.Repo) {
	t.Helper()
	k := testkit.New(t)
	r, err := repo.Init(k.Dir)
	if err != nil {
		t.Fatal(err)
	}
	return r, k
}

func TestInit_Layout(t *testing.T) {
	_, k := newRepo(t)
	if got := k.Read(".minigit/HEAD"); got != "ref: refs/heads/main\n" {
		t.Errorf("HEAD = %q", got)
	}
	if got := k.Read(".minigit/index"); got != "minigit-index 1\n" {
		t.Errorf("index = %q", got)
	}
	for _, dir := range []string{"objects/blobs", "objects/trees", "objects/commits", "refs/heads"} {
		if !k.Exists(".minigit/" + dir) {
			t.Errorf("%s is missing", dir)
		}
	}
	if k.Exists(".minigit/refs/heads/main") {
		t.Error("main must not exist before the first commit")
	}
	if entries, err := os.ReadDir(k.Dir); err != nil || len(entries) != 1 {
		t.Errorf("root holds %v, %v; want only .minigit", entries, err)
	}
	if _, err := repo.Open(k.Dir); err != nil {
		t.Errorf("Open: %v", err)
	}
}

func TestInit_Twice(t *testing.T) {
	_, k := newRepo(t)
	k.Write("work.txt", "x")
	before := k.StateDigest()

	_, err := repo.Init(k.Dir)

	var userErr *object.UserError
	if !errors.As(err, &userErr) || err.Error() != "repository already exists" {
		t.Errorf("Init again: err = %v", err)
	}
	if k.StateDigest() != before {
		t.Error("a failed init changed something")
	}
}

func TestOpen_NotARepository(t *testing.T) {
	k := testkit.New(t)
	if _, err := repo.Open(k.Dir); !errors.Is(err, object.ErrNotRepository) {
		t.Errorf("empty folder: err = %v", err)
	}
	k.Write(".minigit", "a file, not a folder")
	if _, err := repo.Open(k.Dir); !errors.Is(err, object.ErrNotRepository) {
		t.Errorf(".minigit file: err = %v", err)
	}
}
