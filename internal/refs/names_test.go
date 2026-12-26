package refs_test

import (
	"testing"

	"github.com/kiarash86/Nexum/internal/refs"
)

func TestValidBranchName(t *testing.T) {
	for _, name := range []string{"main", "dev-2", "feature_x", "v1.0", "A", "1", "head", "x-"} {
		if !refs.ValidBranchName(name) {
			t.Errorf("%q rejected", name)
		}
	}
	for _, name := range []string{"", "HEAD", "-x", ".x", ".", "..", "a/b", `a\b`, "a b", "a\n", "a:b", "*", "شاخه", "é"} {
		if refs.ValidBranchName(name) {
			t.Errorf("%q accepted", name)
		}
	}
}
