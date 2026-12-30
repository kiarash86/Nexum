package worktree_test

import (
	"os"
	"path/filepath"
	"testing"
)

func exists(root, name string) bool {
	_, err := os.Lstat(filepath.Join(root, filepath.FromSlash(name)))
	return err == nil
}

func TestWriteFile_CreatesAndReplaces(t *testing.T) {
	w, _ := newTree(t)
	for _, content := range []string{"first version", "new\r\n\x00bytes"} {
		if err := w.WriteFile("a/b/c.txt", []byte(content)); err != nil {
			t.Fatal(err)
		}
		if data, err := w.ReadFile("a/b/c.txt"); err != nil || string(data) != content {
			t.Errorf("ReadFile = %q, %v; want %q", data, err, content)
		}
	}
	for _, path := range []string{"a", "../x", ".minigit/index"} {
		if w.WriteFile(path, nil) == nil {
			t.Errorf("WriteFile(%q) succeeded", path)
		}
	}
}

func TestWriteFile_ReplacesASymlink(t *testing.T) {
	w, root := newTree(t)
	outside := t.TempDir()
	writeFile(t, outside, "target", "keep")
	symlink(t, filepath.Join(outside, "target"), filepath.Join(root, "link"))

	if err := w.WriteFile("link", []byte("new")); err != nil {
		t.Fatal(err)
	}
	if data, err := w.ReadFile("link"); err != nil || string(data) != "new" {
		t.Errorf("link = %q, %v", data, err)
	}
	if data, _ := os.ReadFile(filepath.Join(outside, "target")); string(data) != "keep" {
		t.Errorf("the target outside the repository became %q", data)
	}
}

func TestRemoveFile_CleansEmptyFolders(t *testing.T) {
	w, root := newTree(t)
	writeFile(t, root, "a/b/c.txt", "x")
	writeFile(t, root, "a/keep.txt", "x")

	if err := w.RemoveFile("a/b/c.txt"); err != nil {
		t.Fatal(err)
	}
	if exists(root, "a/b") || !exists(root, "a/keep.txt") {
		t.Error("only the emptied folder a/b should be gone")
	}
	if err := w.RemoveFile("a/keep.txt"); err != nil {
		t.Fatal(err)
	}
	if exists(root, "a") || !exists(root, "") {
		t.Error("folder a should be gone and the root kept")
	}
	if err := w.RemoveFile("a/keep.txt"); err != nil {
		t.Errorf("removing a missing file: %v", err)
	}
	writeFile(t, root, "d/f", "x")
	if w.RemoveFile("d") == nil {
		t.Error("RemoveFile removed a folder")
	}
}
