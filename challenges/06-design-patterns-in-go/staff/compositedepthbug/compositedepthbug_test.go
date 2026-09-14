package compositedepthbug

import (
	"fmt"
	"runtime"
	"slices"
	"testing"
)

// chain builds a directory nested depth levels deep with one file at the bottom.
func chain(depth int) *Dir {
	root := NewDir("d0")
	cur := root
	for i := 1; i < depth; i++ {
		next := NewDir(fmt.Sprintf("d%d", i))
		cur.Add(next)
		cur = next
	}
	cur.Add(&File{"leaf", 7})
	return root
}

// stackFrames reports how many frames are on the caller's stack.
func stackFrames() int {
	pcs := make([]uintptr, 4096)
	return runtime.Callers(0, pcs)
}

func TestWalkTree(t *testing.T) {
	root := NewDir("root",
		&File{"a", 1},
		NewDir("sub", &File{"b", 2}),
	)

	if got := Names(root); !slices.Equal(got, []string{"root", "a", "sub", "b"}) {
		t.Errorf("Names = %v, want [root a sub b]", got)
	}
}

func TestWalkLeaf(t *testing.T) {
	if got := Names(&File{"a", 1}); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Names = %v, want [a]", got)
	}
}

func TestWalkNil(t *testing.T) {
	visits := 0
	Walk(nil, func(Node) { visits++ })

	if visits != 0 {
		t.Errorf("visited %d nodes, want 0", visits)
	}
}

func TestPreOrder(t *testing.T) {
	root := NewDir("root",
		&File{"a", 1},
		NewDir("sub", &File{"b", 2}, NewDir("deep", &File{"c", 3})),
		&File{"d", 4},
	)

	got := Names(root)
	want := []string{"root", "a", "sub", "b", "deep", "c", "d"}
	if !slices.Equal(got, want) {
		t.Errorf("Names = %v, want %v", got, want)
	}
}

func TestTotalSize(t *testing.T) {
	root := NewDir("root", &File{"a", 3}, NewDir("sub", &File{"b", 4}))

	if got := TotalSize(root); got != 7 {
		t.Errorf("TotalSize = %d, want 7", got)
	}
}

func TestEmptyDir(t *testing.T) {
	if got := Names(NewDir("empty")); !slices.Equal(got, []string{"empty"}) {
		t.Errorf("Names = %v, want [empty]", got)
	}
}

func TestDeepChainIsWalkedCompletely(t *testing.T) {
	const depth = 100_000

	got := Names(chain(depth))

	if len(got) != depth+1 {
		t.Errorf("visited %d nodes, want %d", len(got), depth+1)
	}
	if got[0] != "d0" || got[len(got)-1] != "leaf" {
		t.Errorf("walk = [%s … %s], want [d0 … leaf]", got[0], got[len(got)-1])
	}
}

func TestDeepChainTotalSize(t *testing.T) {
	if got := TotalSize(chain(50_000)); got != 7 {
		t.Errorf("TotalSize = %d, want 7", got)
	}
}

// The difficulty dial: the walk's stack usage must not grow with the depth of
// the tree. Depth is attacker-controlled; the goroutine stack is finite, and a
// stack overflow is fatal — no recover, no per-request isolation.
func TestStackUsageIsIndependentOfDepth(t *testing.T) {
	const (
		shallow = 10
		deep    = 20_000
		slack   = 40 // frames the walk itself and the test harness may use
	)

	measure := func(depth int) int {
		var deepest int
		var seen int
		Walk(chain(depth), func(Node) {
			seen++
			if frames := stackFrames(); frames > deepest {
				deepest = frames
			}
		})
		if seen != depth+1 {
			t.Fatalf("visited %d nodes, want %d", seen, depth+1)
		}
		return deepest
	}

	atShallow := measure(shallow)
	atDeep := measure(deep)

	if atDeep > atShallow+slack {
		t.Errorf("the walk uses %d stack frames on a %d-deep tree but %d on a %d-deep one: stack usage must not grow with depth",
			atDeep, deep, atShallow, shallow)
	}
}

func TestVisitOrderInAWideTree(t *testing.T) {
	root := NewDir("root")
	for i := range 1000 {
		root.Add(&File{fmt.Sprintf("f%d", i), 1})
	}

	got := Names(root)
	if len(got) != 1001 {
		t.Fatalf("visited %d nodes, want 1001", len(got))
	}
	for i := range 1000 {
		if got[i+1] != fmt.Sprintf("f%d", i) {
			t.Fatalf("node %d = %q, want f%d: children keep their order", i+1, got[i+1], i)
		}
	}
}

func TestDeepAndWide(t *testing.T) {
	// Each level holds a file and the next level: pre-order must still put the
	// file before the descent.
	root := NewDir("d0")
	cur := root
	for i := 1; i < 1000; i++ {
		cur.Add(&File{fmt.Sprintf("f%d", i), 1})
		next := NewDir(fmt.Sprintf("d%d", i))
		cur.Add(next)
		cur = next
	}

	got := Names(root)
	if len(got) != 1999 {
		t.Fatalf("visited %d nodes, want 1999", len(got))
	}
	if got[0] != "d0" || got[1] != "f1" || got[2] != "d1" {
		t.Errorf("walk starts %v, want [d0 f1 d1 …]", got[:3])
	}
}
