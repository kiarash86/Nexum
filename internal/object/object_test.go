package object_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
)

// SHA-256 of "hello", as printed by sha256sum.
const helloHash = "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824"

func TestHashOf(t *testing.T) {
	h := object.HashOf([]byte("hello"))
	if got := h.String(); got != helloHash {
		t.Errorf("String() = %s, want %s", got, helloHash)
	}
	if got := h.Short(); got != "2cf24db" {
		t.Errorf("Short() = %s, want 2cf24db", got)
	}
}

func TestParseHash(t *testing.T) {
	h, err := object.ParseHash(helloHash)
	if err != nil || h != object.HashOf([]byte("hello")) {
		t.Fatalf("ParseHash(valid) = %s, %v", h, err)
	}
	invalid := []string{
		"",
		helloHash[:63],
		helloHash + "0",
		strings.ToUpper(helloHash),
		"g" + helloHash[1:],
		helloHash[:63] + "g",
	}
	for _, s := range invalid {
		if h, err := object.ParseHash(s); err == nil || !h.IsZero() {
			t.Errorf("ParseHash(%q) = %s, %v; want zero hash and an error", s, h, err)
		}
	}
}

func TestHashZeroAndOrder(t *testing.T) {
	var zero object.Hash
	if !zero.IsZero() || object.HashOf(nil).IsZero() {
		t.Error("IsZero is wrong")
	}
	hashes := []object.Hash{object.HashOf([]byte("a")), object.HashOf([]byte("b")), object.HashOf([]byte("c")), zero}
	slices.SortFunc(hashes, object.Hash.Compare)
	var text []string
	for _, h := range hashes {
		text = append(text, h.String())
	}
	if !slices.IsSorted(text) {
		t.Errorf("Compare order differs from hex order: %v", text)
	}
}

func TestSnapshotPaths(t *testing.T) {
	s := object.Snapshot{"b": {}, "a/b": {}, "یادداشت.txt": {}, "a.txt": {}, "README.md": {}}
	want := []string{"README.md", "a.txt", "a/b", "b", "یادداشت.txt"}
	if got := s.Paths(); !slices.Equal(got, want) {
		t.Errorf("Paths() = %q, want %q", got, want)
	}
	if got := (object.Snapshot{}).Paths(); len(got) != 0 {
		t.Errorf("empty snapshot: Paths() = %q", got)
	}
}
