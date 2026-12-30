package index_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kiarash86/Nexum/internal/index"
)

func TestUnchanged(t *testing.T) {
	written := time.Unix(1_700_000_000, 0)
	at := func(d time.Duration) int64 { return written.Add(d).UnixNano() }

	x := &index.Index{}
	for path, modTime := range map[string]int64{"old": at(-time.Second), "same": at(0), "new": at(time.Second)} {
		e := entry(path)
		e.ModTime = modTime
		if err := x.Set(e); err != nil {
			t.Fatal(err)
		}
	}
	if x.Unchanged("old", 3, at(-time.Second)) {
		t.Error("an index that was never saved must trust nothing")
	}
	file := filepath.Join(t.TempDir(), "index")
	if err := x.Save(file); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(file, written, written); err != nil {
		t.Fatal(err)
	}
	loaded, err := index.Load(file)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path    string
		size    int64
		modTime int64
		want    bool
	}{
		{"old", 3, at(-time.Second), true},
		{"old", 4, at(-time.Second), false}, // another size
		{"old", 3, at(-time.Minute), false}, // another time
		{"same", 4, at(0), false},           // racy: as new as the index
		{"new", 3, at(time.Second), false},  // racy: newer than the index
		{"missing", 3, at(-time.Second), false},
	}
	for _, tc := range tests {
		if got := loaded.Unchanged(tc.path, tc.size, tc.modTime); got != tc.want {
			t.Errorf("Unchanged(%q, %d, %d) = %v, want %v", tc.path, tc.size, tc.modTime, got, tc.want)
		}
	}
}
