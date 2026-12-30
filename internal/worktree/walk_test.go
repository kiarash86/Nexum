package worktree_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/worktree"
)

func newTree(t *testing.T) (*worktree.Worktree, string) {
	t.Helper()
	root := t.TempDir()
	return worktree.New(root), root
}

func writeFile(t *testing.T, root, name, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// symlink skips the test where symlinks are not allowed, as on some Windows.
func symlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Skip("cannot create symlinks:", err)
	}
}

func walkPaths(t *testing.T, w *worktree.Worktree) []string {
	t.Helper()
	files, err := w.Walk()
	if err != nil {
		t.Fatal(err)
	}
	var paths []string
	for _, f := range files {
		paths = append(paths, f.Path)
	}
	return paths
}

func TestWalk_SortedFilesOnly(t *testing.T) {
	w, root := newTree(t)
	for _, name := range []string{"b.txt", "a/b.txt", "یادداشت.txt", "a.txt", ".env", ".minigit/HEAD", "sub/.MiniGit/x"} {
		writeFile(t, root, name, "x")
	}
	if err := os.Mkdir(filepath.Join(root, "empty"), 0o755); err != nil {
		t.Fatal(err)
	}
	want := []string{".env", "a.txt", "a/b.txt", "b.txt", "یادداشت.txt"}
	if got := walkPaths(t, w); !slices.Equal(got, want) {
		t.Errorf("Walk = %q, want %q", got, want)
	}
}

func TestWalk_SizeAndTime(t *testing.T) {
	w, root := newTree(t)
	writeFile(t, root, "f", "hello")
	when := time.Unix(1_700_000_000, 0)
	if err := os.Chtimes(filepath.Join(root, "f"), when, when); err != nil {
		t.Fatal(err)
	}
	files, err := w.Walk()
	want := []worktree.File{{Path: "f", Size: 5, ModTime: when.UnixNano()}}
	if err != nil || !slices.Equal(files, want) {
		t.Errorf("Walk = %+v, %v; want %+v", files, err, want)
	}
}

func TestWalk_Symlinks(t *testing.T) {
	w, root := newTree(t)
	writeFile(t, root, "dir/real", "x")
	symlink(t, filepath.Join(root, "dir"), filepath.Join(root, "dirlink"))
	symlink(t, filepath.Join(root, "dir", "real"), filepath.Join(root, "link"))
	if got := walkPaths(t, w); !slices.Equal(got, []string{"dir/real"}) {
		t.Errorf("symlinks were followed: %q", got)
	}

	// A repository reached through a symlink is still walked.
	alias := filepath.Join(t.TempDir(), "alias")
	symlink(t, root, alias)
	if got := walkPaths(t, worktree.New(alias)); !slices.Equal(got, []string{"dir/real"}) {
		t.Errorf("through a symlinked root: %q", got)
	}
}

func TestWalk_RejectsTabInName(t *testing.T) {
	w, root := newTree(t)
	if err := os.WriteFile(filepath.Join(root, "a\tb"), nil, 0o644); err != nil {
		t.Skip("the file system refuses tabs:", err)
	}
	var userErr *object.UserError
	if _, err := w.Walk(); !errors.As(err, &userErr) {
		t.Errorf("Walk: err = %v, want a user error", err)
	}
}
