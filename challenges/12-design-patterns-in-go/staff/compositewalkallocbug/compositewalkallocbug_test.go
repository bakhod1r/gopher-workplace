package compositewalkallocbug

import (
	"fmt"
	"slices"
	"testing"
	"time"
)

// balanced builds a binary tree of about n nodes: directories inside, files at
// the bottom, so depth stays logarithmic and only the node count grows.
func balanced(n int) *Dir {
	var build func(id, remaining int) Node
	build = func(id, remaining int) Node {
		if remaining <= 1 {
			return &File{fmt.Sprintf("f%d", id), 1}
		}
		d := NewDir(fmt.Sprintf("d%d", id))
		left := (remaining - 1) / 2
		right := remaining - 1 - left
		if left > 0 {
			d.Add(build(id*2+1, left))
		}
		if right > 0 {
			d.Add(build(id*2+2, right))
		}
		return d
	}

	root := NewDir("root")
	if child := build(0, n-1); child != nil {
		root.Add(child)
	}
	return root
}

func TestPathsSmallTree(t *testing.T) {
	root := NewDir("root", &File{"a", 1}, NewDir("sub", &File{"b", 2}))

	got := Paths(root)
	want := []string{"root", "root/a", "root/sub", "root/sub/b"}
	if !slices.Equal(got, want) {
		t.Errorf("Paths = %v, want %v", got, want)
	}
}

func TestPathsLeafRoot(t *testing.T) {
	if got := Paths(&File{"a", 1}); !slices.Equal(got, []string{"a"}) {
		t.Errorf("Paths = %v, want [a]", got)
	}
}

func TestPathsNilRoot(t *testing.T) {
	if got := Paths(nil); got != nil {
		t.Errorf("Paths(nil) = %v, want nil", got)
	}
}

func TestPathsEmptyDir(t *testing.T) {
	if got := Paths(NewDir("empty")); !slices.Equal(got, []string{"empty"}) {
		t.Errorf("Paths = %v, want [empty]", got)
	}
}

func TestPathsPreOrder(t *testing.T) {
	root := NewDir("root",
		&File{"a", 1},
		NewDir("sub", &File{"b", 2}, NewDir("deep", &File{"c", 3})),
		&File{"d", 4},
	)

	got := Paths(root)
	want := []string{
		"root",
		"root/a",
		"root/sub",
		"root/sub/b",
		"root/sub/deep",
		"root/sub/deep/c",
		"root/d",
	}
	if !slices.Equal(got, want) {
		t.Errorf("Paths = %v, want %v", got, want)
	}
}

func TestPathsCoversEveryNode(t *testing.T) {
	root := balanced(1000)

	got := Paths(root)
	if len(got) != Count(root) {
		t.Errorf("Paths returned %d entries for %d nodes", len(got), Count(root))
	}
}

func TestPathsAreDistinct(t *testing.T) {
	root := balanced(500)

	got := Paths(root)
	seen := make(map[string]bool, len(got))
	for _, p := range got {
		if seen[p] {
			t.Fatalf("duplicate path %q", p)
		}
		seen[p] = true
	}
}

func TestDuplicateNamesGetDistinctPaths(t *testing.T) {
	root := NewDir("root",
		NewDir("a", &File{"same", 1}),
		NewDir("b", &File{"same", 2}),
	)

	got := Paths(root)
	want := []string{"root", "root/a", "root/a/same", "root/b", "root/b/same"}
	if !slices.Equal(got, want) {
		t.Errorf("Paths = %v, want %v", got, want)
	}
}

// The difficulty dial: the walk already knows each node's prefix, so producing
// every path is linear work. Rebuilding it by searching from the root makes it
// quadratic — invisible on a ten-node tree, fatal on a real one.
func TestPathsAreLinearInTheNumberOfNodes(t *testing.T) {
	const (
		nodes   = 16_000
		ceiling = 500 * time.Millisecond
	)

	root := balanced(nodes)

	start := time.Now()
	got := Paths(root)
	elapsed := time.Since(start)

	if len(got) != Count(root) {
		t.Fatalf("Paths returned %d entries for %d nodes", len(got), Count(root))
	}
	if elapsed > ceiling {
		t.Errorf("Paths over %d nodes took %v, want at most %v: each node's path must come from the walk, not from another search",
			nodes, elapsed, ceiling)
	}
}

func TestDoublingTheTreeDoesNotQuadrupleTheWork(t *testing.T) {
	const (
		small = 4_000
		large = 8_000
	)

	measure := func(n int) time.Duration {
		root := balanced(n)
		Paths(root) // warm caches

		start := time.Now()
		for range 3 {
			Paths(root)
		}
		return time.Since(start) / 3
	}

	atSmall := measure(small)
	atLarge := measure(large)

	// Linear work doubles; quadratic work quadruples. Allow generous slack for
	// a noisy machine, but not a factor of four.
	if atLarge > 3*atSmall+5*time.Millisecond {
		t.Errorf("Paths took %v for %d nodes and %v for %d: the cost per node grows with the tree",
			atSmall, small, atLarge, large)
	}
}
