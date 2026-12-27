package worktree_test

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
)

func TestReadAndHash(t *testing.T) {
	w, root := newTree(t)
	writeFile(t, root, "d/hello.txt", "hello")

	if data, err := w.ReadFile("d/hello.txt"); err != nil || string(data) != "hello" {
		t.Errorf("ReadFile = %q, %v", data, err)
	}
	h, size, err := w.HashFile("d/hello.txt")
	if err != nil || h != object.HashOf([]byte("hello")) || size != 5 {
		t.Errorf("HashFile = %s, %d, %v", h, size, err)
	}
	if info, err := w.Lstat("d"); err != nil || !info.IsDir() {
		t.Errorf("Lstat(d) = %v, %v", info, err)
	}
}

func TestRead_Errors(t *testing.T) {
	w, root := newTree(t)
	writeFile(t, root, "dir/f", "x")
	writeFile(t, root, ".minigit/HEAD", "x")

	if _, err := w.ReadFile("nope"); !errors.Is(err, object.ErrNotFound) {
		t.Errorf("missing file: err = %v", err)
	}
	for _, path := range []string{"", ".", "..", "../x", "dir/../../x", "/etc/passwd", ".minigit/HEAD", "dir/.MiniGit/x", "dir"} {
		if _, err := w.ReadFile(path); err == nil {
			t.Errorf("ReadFile(%q) succeeded", path)
		}
		if _, _, err := w.HashFile(path); err == nil {
			t.Errorf("HashFile(%q) succeeded", path)
		}
	}
}

func TestRead_NotThroughSymlinks(t *testing.T) {
	w, root := newTree(t)
	outside := t.TempDir()
	writeFile(t, outside, "secret", "x")
	symlink(t, outside, filepath.Join(root, "link"))
	symlink(t, filepath.Join(outside, "secret"), filepath.Join(root, "file"))
	for _, path := range []string{"link/secret", "file"} {
		if _, err := w.ReadFile(path); err == nil {
			t.Errorf("ReadFile(%q) followed a symlink", path)
		}
	}
}
