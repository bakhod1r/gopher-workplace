package topnheapbug

import "testing"

func equal(a, b []int) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestTopOfASmallStream(t *testing.T) {
	got := NewTopN(3).PushAll([]int{1, 2, 3, 4}).Top()
	want := []int{4, 3, 2}
	if !equal(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
}

func TestTopWithFewerValuesThanN(t *testing.T) {
	got := NewTopN(5).PushAll([]int{7, 2}).Top()
	want := []int{7, 2}
	if !equal(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
	if got := NewTopN(3).Top(); len(got) != 0 {
		t.Errorf("Top on an empty selector = %v, want empty", got)
	}
}

func TestDuplicatesAndNegatives(t *testing.T) {
	got := NewTopN(4).PushAll([]int{-5, 3, 3, -1, 9, 3}).Top()
	want := []int{9, 3, 3, 3}
	if !equal(got, want) {
		t.Errorf("Top = %v, want %v", got, want)
	}
}

func TestLenIsBoundedByN(t *testing.T) {
	tn := NewTopN(4)
	tn.PushAll([]int{1, 2, 3, 4, 5, 6, 7, 8})
	if got, want := tn.Len(), 4; got != want {
		t.Errorf("Len = %d, want %d — the selector is retaining values outside the top %d", got, want, want)
	}
}

// TestWorkStaysLinearAtScale is the staff dial: with n bounded, each push may
// shift at most n elements, so a hundred thousand pushes must stay far below
// the quadratic budget a whole-stream sort would need.
func TestWorkStaysLinearAtScale(t *testing.T) {
	const (
		stream = 100000
		keep   = 100
	)
	budget := int64(2) * keep * stream

	tn := NewTopN(keep)
	for i := 0; i < stream; i++ {
		tn.Push(i) // ascending: every value enters at the front
		if tn.Moves() > budget {
			t.Fatalf("after %d pushes Moves = %d, want at most %d — the selector is shifting the whole retained stream on every insert", i+1, tn.Moves(), budget)
		}
		if tn.Len() > keep {
			t.Fatalf("after %d pushes Len = %d, want at most %d — the selector is retaining the whole input", i+1, tn.Len(), keep)
		}
	}
	if got, want := tn.Pushes(), int64(stream); got != want {
		t.Errorf("Pushes = %d, want %d", got, want)
	}
	top := tn.Top()
	if len(top) != keep || top[0] != stream-1 || top[keep-1] != stream-keep {
		t.Errorf("Top = first %d of %v..., want %d down to %d", len(top), top[:min(3, len(top))], stream-1, stream-keep)
	}
}

func TestStorageStaysAtNOverALongStream(t *testing.T) {
	const keep = 8
	tn := NewTopN(keep)
	for i := 0; i < 50000; i++ {
		tn.Push((i * 7919) % 50000)
	}
	if got := len(tn.items); got != keep {
		t.Errorf("retained storage = %d values, want %d — the selector pins the whole input instead of the top %d", got, keep, keep)
	}
	if got := tn.Top()[0]; got != 49999 {
		t.Errorf("largest = %d, want 49999", got)
	}
}
