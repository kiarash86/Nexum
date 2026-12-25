package object

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

const (
	// HashLen is the length of a hash written in hex.
	HashLen = 2 * sha256.Size
	// ShortHashLen is how many hex characters users are shown.
	ShortHashLen = 7
)

// Hash is the SHA-256 digest that names an object.
// The zero value means "no object".
type Hash [sha256.Size]byte

// HashOf returns the hash of data. A blob's hash is the hash of the file's bytes.
func HashOf(data []byte) Hash {
	return sha256.Sum256(data)
}

// ParseHash reads a full hash: exactly HashLen lowercase hex characters.
func ParseHash(s string) (Hash, error) {
	var h Hash
	if len(s) != HashLen || s != strings.ToLower(s) {
		return Hash{}, fmt.Errorf("invalid hash %q", s)
	}
	if _, err := hex.Decode(h[:], []byte(s)); err != nil {
		return Hash{}, fmt.Errorf("invalid hash %q: %w", s, err)
	}
	return h, nil
}

// String returns the lowercase hex form.
func (h Hash) String() string { return hex.EncodeToString(h[:]) }

// Short returns the first ShortHashLen characters of the hex form.
func (h Hash) Short() string { return h.String()[:ShortHashLen] }

// IsZero reports whether h names no object.
func (h Hash) IsZero() bool { return h == Hash{} }

// Compare orders hashes like their hex forms. Use it with slices.SortFunc.
func (h Hash) Compare(other Hash) int { return bytes.Compare(h[:], other[:]) }
