package refs_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/refs"
)

var (
	hashA = object.HashOf([]byte("a"))
	hashB = object.HashOf([]byte("b"))
)

func newRefs(t *testing.T) (*refs.Refs, string) {
	t.Helper()
	dir := t.TempDir()
	return refs.New(dir), dir
}

func writeBranch(t *testing.T, r *refs.Refs, name string, h object.Hash) {
	t.Helper()
	if err := r.WriteBranch(name, h); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWriteBranch_CreatesAndMoves(t *testing.T) {
	r, dir := newRefs(t)
	writeBranch(t, r, "dev", hashA)
	writeBranch(t, r, "dev", hashB)

	if h, err := r.ReadBranch("dev"); err != nil || h != hashB {
		t.Errorf("ReadBranch = %s, %v", h, err)
	}
	data, err := os.ReadFile(filepath.Join(dir, "refs", "heads", "dev"))
	if err != nil || string(data) != hashB.String()+"\n" {
		t.Errorf("branch file = %q, %v", data, err)
	}
}

func TestReadBranch_MissingOrDamaged(t *testing.T) {
	r, dir := newRefs(t)
	for _, name := range []string{"nope", "../HEAD", ""} {
		if _, err := r.ReadBranch(name); !errors.Is(err, object.ErrNotFound) {
			t.Errorf("ReadBranch(%q): err = %v", name, err)
		}
	}
	writeBranch(t, r, "dev", hashA)
	writeFile(t, filepath.Join(dir, "refs", "heads", "dev"), "junk\n")
	if _, err := r.ReadBranch("dev"); err == nil || errors.Is(err, object.ErrNotFound) {
		t.Errorf("damaged branch: err = %v", err)
	}
}

func TestWriteBranch_Errors(t *testing.T) {
	r, dir := newRefs(t)
	if r.WriteBranch("../x", hashA) == nil || r.WriteBranch("dev", object.Hash{}) == nil {
		t.Error("an invalid branch was written")
	}
	if _, err := r.ListBranches(); err == nil {
		t.Error("ListBranches without refs/heads succeeded")
	}
	// A file where the folder should be makes writing impossible.
	writeFile(t, filepath.Join(dir, "refs"), "")
	if r.WriteBranch("dev", hashA) == nil {
		t.Error("WriteBranch succeeded without refs/heads")
	}
}

func TestListBranches_SortedWithoutTemporaryFiles(t *testing.T) {
	r, dir := newRefs(t)
	for _, name := range []string{"main", "dev", "B-1", "a.b"} {
		writeBranch(t, r, name, hashA)
	}
	writeFile(t, filepath.Join(dir, "refs", "heads", ".tmp-1"), "")

	got, err := r.ListBranches()
	if want := []string{"B-1", "a.b", "dev", "main"}; err != nil || !slices.Equal(got, want) {
		t.Errorf("ListBranches = %q, %v; want %q", got, err, want)
	}
}
