package compositefind

import (
	"slices"
	"testing"
)

func tree() *Dir {
	return NewDir("root",
		File{"a.txt", 1},
		NewDir("sub",
			File{"b.txt", 2},
			NewDir("deeper", File{"c.txt", 3}),
		),
		NewDir("empty"),
	)
}

func TestChild(t *testing.T) {
	d := NewDir("d", File{"a", 1}, File{"b", 2})

	got, ok := d.Child("b")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got.Name() != "b" {
		t.Errorf("child = %q, want %q", got.Name(), "b")
	}
}

func TestChildMissing(t *testing.T) {
	d := NewDir("d", File{"a", 1})

	got, ok := d.Child("zz")
	if ok {
		t.Error("ok = true, want false")
	}
	if got != nil {
		t.Errorf("child = %v, want nil", got)
	}
}

func TestChildOfEmptyDir(t *testing.T) {
	if _, ok := NewDir("d").Child("a"); ok {
		t.Error("ok = true, want false")
	}
}

func TestChildFirstMatchWins(t *testing.T) {
	d := NewDir("d", File{"dup", 1}, File{"dup", 2})

	got, _ := d.Child("dup")
	if f, isFile := got.(File); !isFile || f.Bytes != 1 {
		t.Errorf("child = %v, want the first duplicate", got)
	}
}

func TestFindRootByName(t *testing.T) {
	root := tree()

	got, ok := Find(root, "root")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got != Node(root) {
		t.Errorf("node = %v, want root", got)
	}
}

func TestFindEmptyPathIsRoot(t *testing.T) {
	root := tree()

	for _, path := range []string{"", "/", "//"} {
		got, ok := Find(root, path)
		if !ok || got.Name() != "root" {
			t.Errorf("Find(%q) = (%v, %v), want root, true", path, got, ok)
		}
	}
}

func TestFindNested(t *testing.T) {
	root := tree()

	got, ok := Find(root, "root/sub/deeper/c.txt")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	f, isFile := got.(File)
	if !isFile || f.Bytes != 3 {
		t.Errorf("node = %v, want File c.txt", got)
	}
}

func TestFindIgnoresEmptySegments(t *testing.T) {
	root := tree()

	got, ok := Find(root, "/root//sub/")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got.Name() != "sub" {
		t.Errorf("node = %q, want sub", got.Name())
	}
}

func TestFindWrongRootName(t *testing.T) {
	root := tree()

	if _, ok := Find(root, "other/sub"); ok {
		t.Error("ok = true, want false: the path starts at the root's own name")
	}
}

func TestFindMissingSegment(t *testing.T) {
	root := tree()

	if _, ok := Find(root, "root/nope"); ok {
		t.Error("ok = true, want false")
	}
	if _, ok := Find(root, "root/sub/nope/c.txt"); ok {
		t.Error("ok = true, want false")
	}
}

func TestFindThroughAFileFails(t *testing.T) {
	root := tree()

	if _, ok := Find(root, "root/a.txt/x"); ok {
		t.Error("ok = true, want false: a leaf has no children")
	}
}

func TestFindLeafRoot(t *testing.T) {
	leaf := File{"a.txt", 1}

	if _, ok := Find(leaf, "a.txt"); !ok {
		t.Error("a file may be the root of its own one-node tree")
	}
	if _, ok := Find(leaf, "a.txt/x"); ok {
		t.Error("ok = true, want false")
	}
}

func TestFindNilRoot(t *testing.T) {
	got, ok := Find(nil, "root")
	if ok {
		t.Error("ok = true, want false")
	}
	if got != nil {
		t.Errorf("node = %v, want nil", got)
	}
}

func TestFindEmptyDir(t *testing.T) {
	root := tree()

	got, ok := Find(root, "root/empty")
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if got.Name() != "empty" {
		t.Errorf("node = %q, want empty", got.Name())
	}
}

func TestExists(t *testing.T) {
	root := tree()

	if !Exists(root, "root/sub/b.txt") {
		t.Error("Exists = false, want true")
	}
	if Exists(root, "root/sub/zz") {
		t.Error("Exists = true, want false")
	}
}

func TestPaths(t *testing.T) {
	root := tree()

	got := Paths(root)
	want := []string{
		"root",
		"root/a.txt",
		"root/sub",
		"root/sub/b.txt",
		"root/sub/deeper",
		"root/sub/deeper/c.txt",
		"root/empty",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Paths = %v, want %v", got, want)
	}
}

func TestPathsLeaf(t *testing.T) {
	if got := Paths(File{"a.txt", 1}); !slices.Equal(got, []string{"a.txt"}) {
		t.Errorf("Paths = %v, want [a.txt]", got)
	}
}

func TestPathsNilRoot(t *testing.T) {
	if got := Paths(nil); got != nil {
		t.Errorf("Paths(nil) = %v, want nil", got)
	}
}

func TestEveryPathResolves(t *testing.T) {
	root := tree()

	for _, p := range Paths(root) {
		if _, ok := Find(root, p); !ok {
			t.Errorf("Find(%q) failed for a path Paths produced", p)
		}
	}
}
