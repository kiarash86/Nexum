package index_test

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/kiarash86/Nexum/internal/index"
)

func TestSaveLoad(t *testing.T) {
	file := filepath.Join(t.TempDir(), "index")
	x := build(t, "My File.txt", "a/b", "یادداشت.txt")
	if err := x.Save(file); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	want := "minigit-index 1\n"
	for _, e := range x.Entries() {
		want += e.Path + "\t" + e.Hash.String() + "\t"
		want += map[string]string{"My File.txt": "11", "a/b": "3", "یادداشت.txt": "18"}[e.Path] + "\t5\n"
	}
	if string(data) != want {
		t.Errorf("file = %q, want %q", data, want)
	}

	got, err := index.Load(file)
	if err != nil || !slices.Equal(got.Entries(), x.Entries()) {
		t.Errorf("Load = %+v, %v", got.Entries(), err)
	}
	left, _ := os.ReadDir(filepath.Dir(file))
	if len(left) != 1 {
		t.Errorf("temporary files were left: %v", left)
	}
}

func TestLoad_Missing(t *testing.T) {
	x, err := index.Load(filepath.Join(t.TempDir(), "index"))
	if err != nil || len(x.Entries()) != 0 {
		t.Errorf("Load = %v, %v; want an empty index", x, err)
	}
}

func TestLoad_Damaged(t *testing.T) {
	h := entry("a").Hash.String()
	line := func(path string) string { return path + "\t" + h + "\t1\t5\n" }
	cases := map[string]string{
		"empty file":       "",
		"no header":        line("a"),
		"missing field":    "minigit-index 1\na\t" + h + "\t1\n",
		"bad hash":         "minigit-index 1\na\tzz\t1\t5\n",
		"bad size":         "minigit-index 1\na\t" + h + "\tx\t5\n",
		"negative size":    "minigit-index 1\na\t" + h + "\t-1\t5\n",
		"padded number":    "minigit-index 1\na\t" + h + "\t01\t5\n",
		"unsorted":         "minigit-index 1\n" + line("b") + line("a"),
		"repeated":         "minigit-index 1\n" + line("a") + line("a"),
		"file and folder":  "minigit-index 1\n" + line("a") + line("a/b"),
		"bad path":         "minigit-index 1\n" + line("../a"),
		"no final newline": "minigit-index 1\n" + line("a")[:len(line("a"))-1],
	}
	file := filepath.Join(t.TempDir(), "index")
	for name, content := range cases {
		if err := os.WriteFile(file, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if x, err := index.Load(file); err == nil {
			t.Errorf("%s: loaded %+v", name, x.Entries())
		}
	}
}

func TestSave_Error(t *testing.T) {
	if build(t, "a").Save(filepath.Join(t.TempDir(), "missing", "index")) == nil {
		t.Error("Save into a missing folder succeeded")
	}
}
