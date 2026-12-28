package object

import "errors"

// The signatures below are part of the module contract. Task A-05 implements
// them; until then they only return an error.

var errNotImplemented = errors.New("object: serialization is not implemented yet (task A-05)")

// EncodeTree returns the stored form of t: one "<kind> <hash> <name>" line per
// entry, sorted by name byte-wise. It rejects names containing '/', TAB or
// newline.
func EncodeTree(t Tree) ([]byte, error) { return nil, errNotImplemented }

// DecodeTree parses the stored form of a tree.
func DecodeTree(data []byte) (Tree, error) { return nil, errNotImplemented }

// EncodeCommit returns the stored form of c: the tree, parent, author and time
// lines, an empty line, then the message.
func EncodeCommit(c Commit) ([]byte, error) { return nil, errNotImplemented }

// DecodeCommit parses the stored form of a commit.
func DecodeCommit(data []byte) (Commit, error) { return Commit{}, errNotImplemented }
