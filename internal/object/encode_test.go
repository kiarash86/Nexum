package object_test

import (
	"slices"
	"testing"

	"github.com/kiarash86/Nexum/internal/object"
)

// The expected bytes and hashes were computed with sha256sum, not with this
// package, so any change to the stored format fails these tests.
const (
	docsHash  = "733186387eb750584262ff8622914f9e916da3fc20e26c2429a3a3a27245db9e"
	rootHash  = "dbb176b776f60c5d7ae3effdfbacf8077dedd25d307a5c53779ff900e0aaaf52"
	firstHash = "7bb41ad6bba462957d5989bb8d0db9b58e969760854c6120dc5aaa48d1e2f608"
	mergeHash = "92708ed38c949da8a1f7d47e3cb3cf4be0a6e6e81b185d577241058b37a627e7"
	emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
)

func blob(name string) object.TreeEntry {
	return object.TreeEntry{Kind: object.KindBlob, Hash: object.HashOf([]byte("hello")), Name: name}
}

func checkStored(t *testing.T, data []byte, err error, want, wantHash string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != want {
		t.Errorf("stored form:\n%q\nwant:\n%q", data, want)
	}
	if got := object.HashOf(data).String(); got != wantHash {
		t.Errorf("hash = %s, want %s", got, wantHash)
	}
}

func mustHash(t *testing.T, s string) object.Hash {
	t.Helper()
	h, err := object.ParseHash(s)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestEncodeTree_Golden(t *testing.T) {
	docs, err := object.EncodeTree(object.Tree{blob("guide.md")})
	checkStored(t, docs, err, "blob "+helloHash+" guide.md\n", docsHash)

	// Given out of order: README.md sorts before docs, byte-wise.
	root := object.Tree{
		{Kind: object.KindTree, Hash: object.HashOf(docs), Name: "docs"},
		blob("README.md"),
	}
	data, err := object.EncodeTree(root)
	checkStored(t, data, err, "blob "+helloHash+" README.md\ntree "+docsHash+" docs\n", rootHash)
	if root[0].Name != "docs" {
		t.Error("EncodeTree reordered its argument")
	}

	empty, err := object.EncodeTree(nil)
	checkStored(t, empty, err, "", emptyHash)
}

func TestTree_RoundTrip(t *testing.T) {
	var tree object.Tree
	for _, name := range []string{"é", "b", "a.txt", "My File.txt", "a", "B", "یادداشت.txt"} {
		tree = append(tree, blob(name))
	}
	data, err := object.EncodeTree(tree)
	if err != nil {
		t.Fatal(err)
	}
	got, err := object.DecodeTree(data)
	if err != nil {
		t.Fatal(err)
	}
	want := object.Tree{
		blob("B"), blob("My File.txt"), blob("a"), blob("a.txt"), blob("b"), blob("é"), blob("یادداشت.txt"),
	}
	if !slices.Equal(got, want) {
		t.Errorf("DecodeTree = %v, want %v", got, want)
	}
}

func TestEncodeTree_Rejects(t *testing.T) {
	hello := object.HashOf([]byte("hello"))
	cases := map[string]object.Tree{
		"empty name":  {blob("")},
		"dot":         {blob(".")},
		"dot dot":     {blob("..")},
		"slash":       {blob("a/b")},
		"tab":         {blob("a\tb")},
		"newline":     {blob("a\nb")},
		"duplicate":   {blob("a"), blob("b"), blob("a")},
		"commit kind": {{Kind: object.KindCommit, Hash: hello, Name: "a"}},
		"zero hash":   {{Kind: object.KindBlob, Name: "a"}},
	}
	for name, tree := range cases {
		if _, err := object.EncodeTree(tree); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestDecodeTree_Corrupt(t *testing.T) {
	line := "blob " + helloHash + " "
	cases := map[string]string{
		"no final newline": line + "a",
		"unsorted":         line + "b\n" + line + "a\n",
		"duplicate":        line + "a\n" + line + "a\n",
		"unknown kind":     "link " + helloHash + " a\n",
		"short hash":       "blob 2cf24db a\n",
		"no name":          "blob " + helloHash + "\n",
		"blank line":       line + "a\n\n",
		"unsafe name":      line + "..\n",
	}
	for name, data := range cases {
		if got, err := object.DecodeTree([]byte(data)); err == nil {
			t.Errorf("%s: decoded as %v", name, got)
		}
	}
}

func TestEncodeCommit_Golden(t *testing.T) {
	root := mustHash(t, rootHash)
	first := object.Commit{Tree: root, Author: "Ali", Time: 1768213800, Message: "Add login page"}
	data, err := object.EncodeCommit(first)
	checkStored(t, data, err, "tree "+rootHash+"\nauthor Ali\ntime 1768213800\n\nAdd login page", firstHash)

	merge := object.Commit{
		Tree:    root,
		Parents: []object.Hash{mustHash(t, firstHash), mustHash(t, helloHash)},
		Author:  "Sara Ahmadi",
		Time:    1768213860,
		Message: "Merge dev into main\n\nادغام تغییرات\n",
	}
	data, err = object.EncodeCommit(merge)
	checkStored(t, data, err, "tree "+rootHash+"\nparent "+firstHash+"\nparent "+helloHash+
		"\nauthor Sara Ahmadi\ntime 1768213860\n\nMerge dev into main\n\nادغام تغییرات\n", mergeHash)
}

func TestCommit_RoundTrip(t *testing.T) {
	h := object.HashOf([]byte("hello"))
	commits := []object.Commit{
		{Tree: h, Author: "unknown"},
		{Tree: h, Parents: []object.Hash{h}, Time: -1, Message: "\n\nnewlines around\n\n"},
	}
	for _, c := range commits {
		data, err := object.EncodeCommit(c)
		if err != nil {
			t.Fatal(err)
		}
		got, err := object.DecodeCommit(data)
		if err != nil {
			t.Fatal(err)
		}
		if got.Tree != c.Tree || !slices.Equal(got.Parents, c.Parents) ||
			got.Author != c.Author || got.Time != c.Time || got.Message != c.Message {
			t.Errorf("DecodeCommit = %+v, want %+v", got, c)
		}
	}
}

func TestEncodeCommit_Rejects(t *testing.T) {
	h := object.HashOf([]byte("hello"))
	cases := map[string]object.Commit{
		"no tree":           {},
		"three parents":     {Tree: h, Parents: []object.Hash{h, h, h}},
		"empty parent":      {Tree: h, Parents: []object.Hash{{}}},
		"newline in author": {Tree: h, Author: "Ali\ntime 1"},
	}
	for name, c := range cases {
		if _, err := object.EncodeCommit(c); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestDecodeCommit_Corrupt(t *testing.T) {
	tree := "tree " + rootHash + "\n"
	rest := "author Ali\ntime 5\n\nmsg"
	cases := map[string]string{
		"no empty line":  tree + "author Ali\ntime 5\n",
		"no tree":        rest,
		"no author":      tree + "time 5\n\nmsg",
		"wrong order":    tree + "time 5\nauthor Ali\n\nmsg",
		"repeated field": tree + "author A\n" + rest,
		"unknown field":  tree + "committer x\n" + rest,
		"bad parent":     tree + "parent abc\n" + rest,
		"padded time":    tree + "author Ali\ntime 05\n\nmsg",
		"not a number":   tree + "author Ali\ntime soon\n\nmsg",
	}
	for name, data := range cases {
		if got, err := object.DecodeCommit([]byte(data)); err == nil {
			t.Errorf("%s: decoded as %+v", name, got)
		}
	}
}
