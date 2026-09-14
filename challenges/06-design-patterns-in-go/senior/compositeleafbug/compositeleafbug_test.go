package compositeleafbug

import (
	"errors"
	"testing"
)

func tree() *Dir {
	return NewDir("root",
		&File{"a.txt", 1},
		NewDir("sub", &File{"b.txt", 2}),
	)
}

func TestDirAdd(t *testing.T) {
	d := NewDir("d")

	if err := d.Add(&File{"a.txt", 3}); err != nil {
		t.Fatalf("Add err = %v, want nil", err)
	}
	if len(d.Children()) != 1 {
		t.Errorf("children = %d, want 1", len(d.Children()))
	}
	if d.Size() != 3 {
		t.Errorf("Size = %d, want 3", d.Size())
	}
}

func TestDirAddNil(t *testing.T) {
	d := NewDir("d")

	if err := d.Add(nil); !errors.Is(err, ErrNilChild) {
		t.Errorf("err = %v, want ErrNilChild", err)
	}
	if len(d.Children()) != 0 {
		t.Errorf("children = %d, want 0", len(d.Children()))
	}
}

func TestFileSizeAndChildren(t *testing.T) {
	f := &File{"a.txt", 7}

	if f.Size() != 7 {
		t.Errorf("Size = %d, want 7", f.Size())
	}
	if len(f.Children()) != 0 {
		t.Errorf("children = %d, want 0", len(f.Children()))
	}
}

func TestAddToALeafIsRefused(t *testing.T) {
	f := &File{"a.txt", 1}

	err := f.Add(&File{"b.txt", 2})

	if !errors.Is(err, ErrNotAContainer) {
		t.Errorf("err = %v, want ErrNotAContainer: a leaf must refuse, not swallow", err)
	}
}

func TestALeafStaysALeaf(t *testing.T) {
	f := &File{"a.txt", 1}

	_ = f.Add(&File{"b.txt", 2})

	if len(f.Children()) != 0 {
		t.Errorf("children = %d, want 0", len(f.Children()))
	}
	if f.Size() != 1 {
		t.Errorf("Size = %d, want 1: the added node must not be counted anywhere", f.Size())
	}
}

func TestInsertIntoADirectory(t *testing.T) {
	root := tree()

	if err := Insert(root, "root/sub", &File{"c.txt", 4}); err != nil {
		t.Fatalf("Insert err = %v, want nil", err)
	}
	if root.Size() != 7 {
		t.Errorf("Size = %d, want 7", root.Size())
	}
}

func TestInsertUnderALeafIsRefused(t *testing.T) {
	root := tree()

	err := Insert(root, "root/a.txt", &File{"c.txt", 4})

	if !errors.Is(err, ErrNotAContainer) {
		t.Errorf("err = %v, want ErrNotAContainer", err)
	}
}

func TestInsertUnderALeafChangesNothing(t *testing.T) {
	root := tree()
	before := root.Size()

	_ = Insert(root, "root/a.txt", &File{"c.txt", 4})

	if root.Size() != before {
		t.Errorf("Size = %d, want %d", root.Size(), before)
	}
	leaf, ok := find(root, "root/a.txt")
	if !ok {
		t.Fatal("a.txt disappeared")
	}
	if len(leaf.Children()) != 0 {
		t.Errorf("the leaf gained %d children", len(leaf.Children()))
	}
}

func TestInsertedNodeIsFindableOrTheErrorSaysWhyNot(t *testing.T) {
	root := tree()

	// The invariant a caller relies on: a nil error means the node is in the
	// tree and can be found again.
	if err := Insert(root, "root/a.txt", &File{"c.txt", 4}); err == nil {
		if _, ok := find(root, "root/a.txt/c.txt"); !ok {
			t.Error("Insert reported success for a node that is nowhere in the tree")
		}
	}
}

func TestInsertUnknownPath(t *testing.T) {
	root := tree()

	if err := Insert(root, "root/nope", &File{"c.txt", 4}); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestInsertNilChildIntoADirectory(t *testing.T) {
	root := tree()

	if err := Insert(root, "root", nil); !errors.Is(err, ErrNilChild) {
		t.Errorf("err = %v, want ErrNilChild", err)
	}
}

func TestLeafRefusalIsDistinguishableFromNotFound(t *testing.T) {
	root := tree()

	leafErr := Insert(root, "root/a.txt", &File{"c.txt", 4})
	missingErr := Insert(root, "root/zzz", &File{"c.txt", 4})

	if errors.Is(leafErr, ErrNotFound) {
		t.Error("adding under a leaf reported ErrNotFound; the leaf exists, it just cannot hold children")
	}
	if !errors.Is(missingErr, ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", missingErr)
	}
}

func TestNodeInterfaceIsSatisfiedByBoth(t *testing.T) {
	var nodes = []Node{&File{"a.txt", 1}, NewDir("d")}

	for _, n := range nodes {
		if n.Name() == "" {
			t.Errorf("node %T has no name", n)
		}
	}
}

func TestRepeatedRefusalsAreStable(t *testing.T) {
	f := &File{"a.txt", 1}

	for i := range 5 {
		if err := f.Add(&File{"x", 1}); !errors.Is(err, ErrNotAContainer) {
			t.Fatalf("Add #%d err = %v, want ErrNotAContainer", i, err)
		}
	}
	if f.Size() != 1 {
		t.Errorf("Size = %d, want 1", f.Size())
	}
}
