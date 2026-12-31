package merge

import (
	"maps"
	"slices"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
)

// snap builds a snapshot from path/value pairs; an empty value means "no file".
func snap(pairs ...string) object.Snapshot {
	s := object.Snapshot{}
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			s[pairs[i]] = object.HashOf([]byte(pairs[i+1]))
		}
	}
	return s
}

func TestThreeWay_SinglePath(t *testing.T) {
	t.Skip("remove when C-03 is implemented")

	tests := []struct {
		name                     string
		base, ours, theirs, want string
		conflict                 bool
	}{
		{"all same", "X", "X", "X", "X", false},
		{"only theirs modified", "X", "X", "Y", "Y", false},
		{"only ours modified", "X", "Y", "X", "Y", false},
		{"same modification", "X", "Y", "Y", "Y", false},
		{"different modifications", "X", "Y", "Z", "", true},
		{"theirs added", "", "", "X", "X", false},
		{"ours added", "", "X", "", "X", false},
		{"same addition", "", "X", "X", "X", false},
		{"different additions", "", "X", "Y", "", true},
		{"theirs deleted", "X", "X", "", "", false},
		{"ours deleted", "X", "", "X", "", false},
		{"both deleted", "X", "", "", "", false},
		{"ours deleted, theirs modified", "X", "", "Y", "", true},
		{"ours modified, theirs deleted", "X", "Y", "", "", true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			const p = "f.txt"
			got, conflicts := ThreeWay(snap(p, tc.base), snap(p, tc.ours), snap(p, tc.theirs))

			var wantConflicts []string
			if tc.conflict {
				wantConflicts = []string{p}
			}
			if !slices.Equal(conflicts, wantConflicts) {
				t.Fatalf("conflicts = %v, want %v", conflicts, wantConflicts)
			}
			if !tc.conflict && !maps.Equal(got, snap(p, tc.want)) {
				t.Fatalf("result = %v, want %v", got, snap(p, tc.want))
			}
		})
	}
}

func TestThreeWay_FileDirectoryConflict(t *testing.T) {
	t.Skip("remove when C-03 is implemented")

	_, conflicts := ThreeWay(snap(), snap("a", "X"), snap("a/b", "Y"))
	if want := []string{"a", "a/b"}; !slices.Equal(conflicts, want) {
		t.Fatalf("conflicts = %v, want %v", conflicts, want)
	}
}

func TestThreeWay_ConflictsSorted(t *testing.T) {
	t.Skip("remove when C-03 is implemented")

	base := snap("z.txt", "X", "a.txt", "X", "فایل.txt", "X")
	ours := snap("z.txt", "Y", "a.txt", "Y", "فایل.txt", "Y")
	theirs := snap("z.txt", "Z", "a.txt", "Z", "فایل.txt", "Z")

	_, conflicts := ThreeWay(base, ours, theirs)
	if want := []string{"a.txt", "z.txt", "فایل.txt"}; !slices.Equal(conflicts, want) {
		t.Fatalf("conflicts = %v, want %v", conflicts, want)
	}
}
