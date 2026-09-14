package poolreuse

import (
	"fmt"
	"testing"
)

func orders(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("order-%08d", i)
	}
	return out
}

func check(t *testing.T, got []string, in []string) {
	t.Helper()
	if len(got) != len(in) {
		t.Fatalf("rendered %d receipts, want %d", len(got), len(in))
	}
	wrong, first := 0, ""
	for i, order := range in {
		want := "receipt:" + order
		if got[i] != want {
			if wrong == 0 {
				first = fmt.Sprintf("receipts[%d] = %q, want %q", i, got[i], want)
			}
			wrong++
		}
	}
	if wrong != 0 {
		t.Fatalf("%d of %d receipts are corrupted; first: %s", wrong, len(in), first)
	}
}

func TestRenderReceipts(t *testing.T) {
	cases := []struct {
		name    string
		orders  []string
		workers int
	}{
		{"empty", nil, 4},
		{"no_workers", orders(4), 0},
		{"single_order", orders(1), 4},
		{"single_worker", orders(500), 1},
		{"more_workers_than_orders", orders(3), 16},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := RenderReceipts(tc.orders, tc.workers)
			if len(tc.orders) == 0 || tc.workers <= 0 {
				if got != nil {
					t.Fatalf("RenderReceipts() = %v, want nil", got)
				}
				return
			}
			check(t, got, tc.orders)
		})
	}
}

// TestRenderReceiptsUnderLoad is the graded constraint: a 200,000-order run over
// a shared pool must still render every receipt correctly. A buffer returned to
// the pool before its bytes have been read is a buffer another goroutine is
// already overwriting.
func TestRenderReceiptsUnderLoad(t *testing.T) {
	const n = 200_000
	in := orders(n)

	for _, workers := range []int{2, 8, 32} {
		check(t, RenderReceipts(in, workers), in)
	}
}
