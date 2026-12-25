package object

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
)

// The stored forms below are the on-disk format: changing them changes every
// hash. Decoding accepts only the exact bytes that encoding writes.

// EncodeTree returns the stored form of t: one "<kind> <hash> <name>" line per
// entry, sorted by name byte-wise. The order of t does not matter.
func EncodeTree(t Tree) ([]byte, error) {
	entries := slices.Clone(t)
	slices.SortFunc(entries, func(a, b TreeEntry) int { return strings.Compare(a.Name, b.Name) })

	var b bytes.Buffer
	for i, e := range entries {
		switch {
		case e.Kind != KindBlob && e.Kind != KindTree:
			return nil, fmt.Errorf("tree entry %q: invalid kind %q", e.Name, e.Kind)
		case e.Hash.IsZero():
			return nil, fmt.Errorf("tree entry %q: missing hash", e.Name)
		case !validName(e.Name):
			return nil, fmt.Errorf("invalid tree entry name %q", e.Name)
		case i > 0 && e.Name == entries[i-1].Name:
			return nil, fmt.Errorf("duplicate tree entry name %q", e.Name)
		}
		fmt.Fprintf(&b, "%s %s %s\n", e.Kind, e.Hash, e.Name)
	}
	return b.Bytes(), nil
}

// validName reports whether name can be stored as one path element. "." and
// ".." are refused so that a tree never points outside its own directory.
func validName(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(name, "/\t\n")
}

// DecodeTree parses the stored form of a tree.
func DecodeTree(data []byte) (Tree, error) {
	var t Tree
	for rest := string(data); rest != ""; {
		var line string
		line, rest, _ = strings.Cut(rest, "\n")
		kind, tail, _ := strings.Cut(line, " ")
		digest, name, _ := strings.Cut(tail, " ")
		h, err := ParseHash(digest)
		if err != nil {
			return nil, fmt.Errorf("corrupt tree: %w", err)
		}
		t = append(t, TreeEntry{Kind: Kind(kind), Hash: h, Name: name})
	}
	// Encoding checks every entry, and different bytes mean that the data was
	// unsorted or badly terminated.
	again, err := EncodeTree(t)
	if err != nil {
		return nil, fmt.Errorf("corrupt tree: %w", err)
	}
	if !bytes.Equal(again, data) {
		return nil, errors.New("corrupt tree: not in its stored form")
	}
	return t, nil
}

var errNotImplemented = errors.New("object: commit serialization is not implemented yet")

// EncodeCommit returns the stored form of c.
func EncodeCommit(c Commit) ([]byte, error) { return nil, errNotImplemented }

// DecodeCommit parses the stored form of a commit.
func DecodeCommit(data []byte) (Commit, error) { return Commit{}, errNotImplemented }
