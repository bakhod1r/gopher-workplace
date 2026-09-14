package compositesize

import "testing"

func TestFileSize(t *testing.T) {
	if got := (File{"a.txt", 12}).Size(); got != 12 {
		t.Errorf("File.Size() = %d, want 12", got)
	}
	if got := (File{"empty", 0}).Size(); got != 0 {
		t.Errorf("File.Size() = %d, want 0", got)
	}
}

func TestEmptyDirIsZero(t *testing.T) {
	if got := NewDir("empty").Size(); got != 0 {
		t.Errorf("empty Dir.Size() = %d, want 0", got)
	}
}

func TestFlatDir(t *testing.T) {
	d := NewDir("root").Add(File{"a", 3}, File{"b", 4}, File{"c", 0})
	if got := d.Size(); got != 7 {
		t.Errorf("Size() = %d, want 7", got)
	}
}

func TestNestedDirs(t *testing.T) {
	tree := NewDir("root").Add(
		File{"top.txt", 10},
		NewDir("sub").Add(
			File{"a.bin", 5},
			NewDir("deep").Add(File{"b.bin", 7}),
		),
		NewDir("empty"),
	)
	if got := tree.Size(); got != 22 {
		t.Errorf("Size() = %d, want 22", got)
	}
}

func TestAddReturnsTheSameDir(t *testing.T) {
	d := NewDir("root")
	got := d.Add(File{"a", 1})
	if got != d {
		t.Fatal("Add returned a different directory; it must append to d and return d")
	}
	d.Add(File{"b", 2})
	if n := len(d.Children); n != 2 {
		t.Errorf("len(Children) = %d, want 2: Add appends, it does not replace", n)
	}
	if got := d.Size(); got != 3 {
		t.Errorf("Size() = %d, want 3", got)
	}
}

func TestDirIsANode(t *testing.T) {
	var n Node = NewDir("root").Add(File{"a", 8})
	if n.Name() != "root" {
		t.Errorf("Name() = %q, want \"root\"", n.Name())
	}
	if n.Size() != 8 {
		t.Errorf("Size() = %d, want 8", n.Size())
	}
}

func TestUniformTreatmentOfNodes(t *testing.T) {
	nodes := []Node{
		File{"a", 1},
		NewDir("d").Add(File{"b", 2}, File{"c", 3}),
		NewDir("empty"),
	}
	total := 0
	for _, n := range nodes {
		total += n.Size()
	}
	if total != 6 {
		t.Errorf("total = %d, want 6", total)
	}
}
