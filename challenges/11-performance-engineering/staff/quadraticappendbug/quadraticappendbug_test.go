package quadraticappendbug

import "testing"

func TestFlattenOrder(t *testing.T) {
	f := &Flattener{}
	got := f.Flatten([][]int{{1, 2}, {3}, {}, {4, 5}})
	want := []int{1, 2, 3, 4, 5}
	if len(got) != len(want) {
		t.Fatalf("Flatten = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("Flatten = %v, want %v", got, want)
		}
	}
}

func TestTotal(t *testing.T) {
	f := &Flattener{}
	if got := f.Total([][]int{{1, 2}, {3}}); got != 6 {
		t.Errorf("Total = %d, want 6", got)
	}
}

func TestEmpty(t *testing.T) {
	f := &Flattener{}
	if got := f.Flatten(nil); len(got) != 0 {
		t.Errorf("Flatten(nil) = %v, want empty", got)
	}
	if f.Copied != 0 {
		t.Errorf("Copied = %d, want 0", f.Copied)
	}
}

func TestCopiedPerBatchDoesNotGrow(t *testing.T) {
	f := &Flattener{}
	f.Flatten([][]int{{1, 2, 3}, {4, 5, 6}, {7, 8, 9}})
	if f.Copied > 9 {
		t.Errorf("Copied = %d for 9 elements, want at most 9 — earlier batches were re-copied", f.Copied)
	}
}

func TestCount(t *testing.T) {
	if got := Count([][]int{{1, 2}, {3}}); got != 3 {
		t.Errorf("Count = %d, want 3", got)
	}
}

// Staff dial: 10000 batches of 10 ids is n = 100000. Amortised appending
// copies O(n) elements in total; rebuild-per-batch copies about n^2/20.
func TestFlattenIsAmortisedLinear(t *testing.T) {
	const batches, per = 10000, 10
	const n = batches * per

	bs := make([][]int, batches)
	v := 0
	for i := range bs {
		b := make([]int, per)
		for j := range b {
			b[j] = v
			v++
		}
		bs[i] = b
	}

	f := &Flattener{}
	out := f.Flatten(bs)
	if len(out) != n {
		t.Fatalf("len(Flatten) = %d, want %d", len(out), n)
	}
	if out[0] != 0 || out[n-1] != n-1 {
		t.Fatalf("Flatten[0]=%d Flatten[%d]=%d, want 0 and %d", out[0], n-1, out[n-1], n-1)
	}
	if f.Copied > 4*n {
		t.Errorf("Copied = %d for n = %d, want under %d — the result is rebuilt on every batch, so building it is quadratic", f.Copied, n, 4*n)
	}
}
