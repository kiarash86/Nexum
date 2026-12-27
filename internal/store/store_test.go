package store_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kiarash86/Nexum/internal/object"
	"github.com/kiarash86/Nexum/internal/store"
)

func newStore(t *testing.T) (*store.Store, string) {
	t.Helper()
	root := t.TempDir()
	s := store.New(root)
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	return s, root
}

func put(t *testing.T, s *store.Store, kind object.Kind, data string) object.Hash {
	t.Helper()
	h, err := s.Put(kind, []byte(data))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func names(t *testing.T, dir string) string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var list []string
	for _, e := range entries {
		list = append(list, e.Name())
	}
	return strings.Join(list, " ")
}

func TestInit_CreatesFolders(t *testing.T) {
	_, root := newStore(t)
	if got := names(t, root); got != "blobs commits trees" {
		t.Errorf("folders = %q", got)
	}
}

func TestPut_StoresRawBytesUnderTheirHash(t *testing.T) {
	s, root := newStore(t)
	h := put(t, s, object.KindBlob, "hello")

	const want = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"
	data, err := os.ReadFile(filepath.Join(root, "blobs", want))
	if h.String() != want || err != nil || string(data) != "hello" {
		t.Errorf("Put = %s; stored file = %q, %v", h, data, err)
	}
	if found, err := s.Has(object.KindBlob, h); err != nil || !found {
		t.Errorf("Has = %v, %v", found, err)
	}
	if found, err := s.Has(object.KindTree, h); err != nil || found {
		t.Errorf("Has in another folder = %v, %v", found, err)
	}
}

func TestPut_WritesSameContentOnce(t *testing.T) {
	s, root := newStore(t)
	h := put(t, s, object.KindBlob, "hello")
	path := filepath.Join(root, "blobs", h.String())
	past := time.Unix(1_000_000, 0)
	if err := os.Chtimes(path, past, past); err != nil {
		t.Fatal(err)
	}

	put(t, s, object.KindBlob, "hello")

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.ModTime().Equal(past) {
		t.Error("the object was written again")
	}
	if got := names(t, filepath.Join(root, "blobs")); got != h.String() {
		t.Errorf("blobs = %q, want one object and no temporary files", got)
	}
}

func TestPut_Errors(t *testing.T) {
	if _, err := store.New(t.TempDir()).Put("tag", nil); err == nil {
		t.Error("an unknown kind was accepted")
	}
	// A file where the folder should be makes writing impossible.
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "blobs"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := store.New(root).Put(object.KindBlob, []byte("x")); err == nil {
		t.Error("Put succeeded without a blobs folder")
	}
}

func TestGet_ReturnsStoredBytes(t *testing.T) {
	s, _ := newStore(t)
	for _, kind := range []object.Kind{object.KindBlob, object.KindTree, object.KindCommit} {
		want := "content of a " + string(kind)
		data, err := s.Get(kind, put(t, s, kind, want))
		if err != nil || string(data) != want {
			t.Errorf("Get(%s) = %q, %v", kind, data, err)
		}
	}
}

func TestGet_MissingAndDamaged(t *testing.T) {
	s, root := newStore(t)
	h := object.HashOf([]byte("hello"))
	if _, err := s.Get(object.KindBlob, h); !errors.Is(err, object.ErrNotFound) {
		t.Errorf("missing object: err = %v", err)
	}
	put(t, s, object.KindBlob, "hello")
	if err := os.WriteFile(filepath.Join(root, "blobs", h.String()), []byte("jello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(object.KindBlob, h); err == nil || errors.Is(err, object.ErrNotFound) {
		t.Errorf("damaged object: err = %v", err)
	}
}
