package compositecyclebug

import (
	"slices"
	"testing"
	"time"
)

// within runs fn in a goroutine and fails if it has not finished in time — a
// walk that never terminates would otherwise take the whole suite with it.
func within(t *testing.T, d time.Duration, fn func()) {
	t.Helper()

	done := make(chan struct{})
	go func() {
		defer close(done)
		fn()
	}()

	select {
	case <-done:
	case <-time.After(d):
		t.Fatal("the walk did not finish: it is following a cycle")
	}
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
	if got := Walk(nil); got != nil {
		t.Errorf("Walk(nil) = %v, want nil", got)
	}
}

func TestSizeOfATree(t *testing.T) {
	root := NewDir("root", &File{"a", 1}, NewDir("sub", &File{"b", 2}))

	if got := root.Size(); got != 3 {
		t.Errorf("Size = %d, want 3", got)
	}
}

func TestSharedNodeIsVisitedOnce(t *testing.T) {
	shared := NewDir("shared", &File{"s", 5})
	root := NewDir("root", shared, NewDir("other", shared))

	var got []string
	within(t, 2*time.Second, func() { got = Names(root) })

	want := []string{"root", "shared", "s", "other"}
	if !slices.Equal(got, want) {
		t.Errorf("Names = %v, want %v: a node linked twice is reported once", got, want)
	}
}

func TestSharedNodeIsCountedOnce(t *testing.T) {
	shared := NewDir("shared", &File{"s", 5})
	root := NewDir("root", shared, NewDir("other", shared))

	var got int
	within(t, 2*time.Second, func() { got = root.Size() })

	if got != 5 {
		t.Errorf("Size = %d, want 5", got)
	}
}

func TestSelfReferencingDirectoryTerminates(t *testing.T) {
	loop := NewDir("loop", &File{"a", 1})
	loop.Add(loop) // a directory that contains itself

	var got []string
	within(t, 2*time.Second, func() { got = Names(loop) })

	if !slices.Equal(got, []string{"loop", "a"}) {
		t.Errorf("Names = %v, want [loop a]", got)
	}
}

func TestTwoNodeCycleTerminates(t *testing.T) {
	a := NewDir("a")
	b := NewDir("b", &File{"leaf", 3})
	a.Add(b)
	b.Add(a) // b points back at its parent

	var got []string
	within(t, 2*time.Second, func() { got = Names(a) })

	if !slices.Equal(got, []string{"a", "b", "leaf"}) {
		t.Errorf("Names = %v, want [a b leaf]", got)
	}
}

func TestSizeOfACyclicGraphIsFinite(t *testing.T) {
	a := NewDir("a", &File{"x", 2})
	b := NewDir("b", &File{"y", 3})
	a.Add(b)
	b.Add(a)

	var got int
	within(t, 2*time.Second, func() { got = a.Size() })

	if got != 5 {
		t.Errorf("Size = %d, want 5: each file counted once", got)
	}
}

func TestDeepCycleTerminates(t *testing.T) {
	root := NewDir("d0")
	cur := root
	for i := 1; i < 50; i++ {
		next := NewDir("d" + string(rune('a'+i%26)))
		cur.Add(next)
		cur = next
	}
	cur.Add(root) // close the loop back to the top

	var n int
	within(t, 2*time.Second, func() { n = len(Walk(root)) })

	if n != 50 {
		t.Errorf("visited %d nodes, want 50", n)
	}
}

func TestSharedLeafIsReportedOnce(t *testing.T) {
	leaf := &File{"shared", 4}
	root := NewDir("root", leaf, NewDir("sub", leaf))

	var got []string
	within(t, 2*time.Second, func() { got = Names(root) })

	if !slices.Equal(got, []string{"root", "shared", "sub"}) {
		t.Errorf("Names = %v, want [root shared sub]", got)
	}
}

func TestWalkOrderIsPreOrder(t *testing.T) {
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

func TestHasCycle(t *testing.T) {
	tree := NewDir("root", NewDir("sub", &File{"a", 1}))
	if HasCycle(tree) {
		t.Error("HasCycle = true for a tree")
	}

	loop := NewDir("loop")
	loop.Add(loop)
	if !HasCycle(loop) {
		t.Error("HasCycle = false for a self-referencing directory")
	}
}

func TestSharedNodeIsNotACycle(t *testing.T) {
	shared := NewDir("shared")
	root := NewDir("root", shared, NewDir("other", shared))

	if HasCycle(root) {
		t.Error("HasCycle = true: a node linked twice is not a cycle")
	}
}
