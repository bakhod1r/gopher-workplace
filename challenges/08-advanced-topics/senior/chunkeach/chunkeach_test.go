package chunkeach

import (
	"testing"
	"unsafe"
)

func TestEach(t *testing.T) {
	var got [][]int
	Each([]int{1, 2, 3, 4, 5}, 2, func(c []int) {
		cp := make([]int, len(c))
		copy(cp, c)
		got = append(got, cp)
	})
	want := [][]int{{1, 2}, {3, 4}, {5}}
	if len(got) != len(want) {
		t.Fatalf("got %d chunks, want %d: %v", len(got), len(want), got)
	}
	for i := range want {
		if len(got[i]) != len(want[i]) {
			t.Fatalf("chunk %d = %v, want %v", i, got[i], want[i])
		}
		for j := range want[i] {
			if got[i][j] != want[i][j] {
				t.Errorf("chunk %d = %v, want %v", i, got[i], want[i])
			}
		}
	}
}

func TestEachExactMultiple(t *testing.T) {
	n := 0
	Each([]int{1, 2, 3, 4}, 2, func(c []int) {
		if len(c) != 2 {
			t.Errorf("chunk len = %d, want 2", len(c))
		}
		n++
	})
	if n != 2 {
		t.Errorf("chunks = %d, want 2: no empty trailing chunk", n)
	}
}

func TestEachNoCalls(t *testing.T) {
	called := false
	mark := func([]int) { called = true }
	Each(nil, 2, mark)
	Each([]int{1}, 0, mark)
	Each([]int{1}, -1, mark)
	if called {
		t.Error("fn was called when it should not have been")
	}
	Each([]int{1}, 1, nil) // must not panic
}

func TestEachChunksAreViews(t *testing.T) {
	a := []int{1, 2, 3, 4}
	Each(a, 2, func(c []int) {
		c[0] = 9
	})
	if a[0] != 9 || a[2] != 9 {
		t.Errorf("a = %v, want writes through the chunks to reach a", a)
	}
	if unsafe.SliceData(a) == nil {
		t.Fatal("unexpected")
	}
}

func TestEachSizeLargerThanInput(t *testing.T) {
	n := 0
	Each([]int{1, 2}, 10, func(c []int) {
		n++
		if len(c) != 2 {
			t.Errorf("chunk len = %d, want 2", len(c))
		}
	})
	if n != 1 {
		t.Errorf("chunks = %d, want 1", n)
	}
}
