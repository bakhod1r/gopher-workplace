package compositevisit

import (
	"slices"
	"testing"
)

func TestFileAcceptReportsItself(t *testing.T) {
	var got []string
	File{"a.txt", 3}.Accept(FuncVisitor{File: func(f File) { got = append(got, f.FileName) }})

	if !slices.Equal(got, []string{"a.txt"}) {
		t.Errorf("visited = %v, want [a.txt]", got)
	}
}

func TestDirAcceptIsPreOrder(t *testing.T) {
	tree := NewDir("root",
		File{"a", 1},
		NewDir("sub", File{"b", 2}),
		File{"c", 3},
	)

	var got []string
	tree.Accept(FuncVisitor{
		File: func(f File) { got = append(got, f.FileName) },
		Dir:  func(d *Dir) { got = append(got, d.DirName) },
	})

	want := []string{"root", "a", "sub", "b", "c"}
	if !slices.Equal(got, want) {
		t.Errorf("visit order = %v, want %v", got, want)
	}
}

func TestVisitorSeesConcreteTypes(t *testing.T) {
	tree := NewDir("root", File{"a", 1}, NewDir("sub"))

	var files, dirs int
	tree.Accept(FuncVisitor{
		File: func(File) { files++ },
		Dir:  func(*Dir) { dirs++ },
	})

	if files != 1 {
		t.Errorf("files = %d, want 1", files)
	}
	if dirs != 2 {
		t.Errorf("dirs = %d, want 2", dirs)
	}
}

func TestNamesNilRoot(t *testing.T) {
	if got := Names(nil); got != nil {
		t.Errorf("Names(nil) = %v, want nil", got)
	}
}

func TestNamesLeaf(t *testing.T) {
	if got := Names(File{"a", 1}); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Names = %v, want [a]", got)
	}
}

func TestNamesNested(t *testing.T) {
	tree := NewDir("d", File{"a", 1}, NewDir("s"))

	got := Names(tree)
	want := []string{"d", "a", "s"}
	if !slices.Equal(got, want) {
		t.Errorf("Names = %v, want %v", got, want)
	}
}

func TestNamesDeep(t *testing.T) {
	tree := NewDir("l0", NewDir("l1", NewDir("l2", File{"leaf", 1})))

	got := Names(tree)
	want := []string{"l0", "l1", "l2", "leaf"}
	if !slices.Equal(got, want) {
		t.Errorf("Names = %v, want %v", got, want)
	}
}

func TestTotalSizeNilRoot(t *testing.T) {
	if got := TotalSize(nil); got != 0 {
		t.Errorf("TotalSize(nil) = %d, want 0", got)
	}
}

func TestTotalSizeLeaf(t *testing.T) {
	if got := TotalSize(File{"a", 42}); got != 42 {
		t.Errorf("TotalSize = %d, want 42", got)
	}
}

func TestTotalSizeSumsFilesOnly(t *testing.T) {
	tree := NewDir("d", File{"a", 3}, File{"b", 4})

	if got := TotalSize(tree); got != 7 {
		t.Errorf("TotalSize = %d, want 7: directories contribute nothing", got)
	}
}

func TestTotalSizeNested(t *testing.T) {
	tree := NewDir("root",
		File{"a", 10},
		NewDir("sub", File{"b", 20}, NewDir("deeper", File{"c", 30})),
	)

	if got := TotalSize(tree); got != 60 {
		t.Errorf("TotalSize = %d, want 60", got)
	}
}

func TestEmptyDir(t *testing.T) {
	empty := NewDir("empty")

	if got := Names(empty); !slices.Equal(got, []string{"empty"}) {
		t.Errorf("Names = %v, want [empty]", got)
	}
	if got := TotalSize(empty); got != 0 {
		t.Errorf("TotalSize = %d, want 0", got)
	}
}

func TestTraversalIsRepeatable(t *testing.T) {
	tree := NewDir("root", File{"a", 1}, NewDir("sub", File{"b", 2}))

	first := Names(tree)
	second := Names(tree)

	if !slices.Equal(first, second) {
		t.Errorf("second walk = %v, want %v: traversal must not consume the tree", second, first)
	}
}

func TestNilVisitorFuncsIgnoreThatKind(t *testing.T) {
	tree := NewDir("root", File{"a", 1}, NewDir("sub", File{"b", 2}))

	var files []string
	tree.Accept(FuncVisitor{File: func(f File) { files = append(files, f.FileName) }})

	if !slices.Equal(files, []string{"a", "b"}) {
		t.Errorf("files = %v, want [a b]", files)
	}
}
