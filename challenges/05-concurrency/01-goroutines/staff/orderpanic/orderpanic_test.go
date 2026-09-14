package orderpanic

import (
	"fmt"
	"strings"
	"testing"
)

// price panics on poisoned payloads, the way a third-party pricing library
// panics on a malformed field.
func price(order string) int {
	if strings.HasPrefix(order, "boom") {
		panic("pricing library: unexpected payload " + order)
	}
	return len(order)
}

func orders(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("order-%07d", i)
	}
	return out
}

func check(t *testing.T, prices []int, in []string, poisoned, wantPoisoned int) {
	t.Helper()
	if len(prices) != len(in) {
		t.Fatalf("returned %d prices, want %d", len(prices), len(in))
	}
	if poisoned != wantPoisoned {
		t.Errorf("poisoned = %d, want %d", poisoned, wantPoisoned)
	}
	missing := 0
	first := -1
	for i, order := range in {
		want := 0
		if !strings.HasPrefix(order, "boom") {
			want = len(order)
		}
		if prices[i] != want {
			if first < 0 {
				first = i
			}
			missing++
		}
	}
	if missing != 0 {
		t.Fatalf("%d of %d orders were never priced (first at index %d) — one poisoned order took its whole range down", missing, len(in), first)
	}
}

func TestPriceOrders(t *testing.T) {
	cases := []struct {
		name         string
		orders       []string
		workers      int
		wantPoisoned int
	}{
		{"empty", nil, 4, 0},
		{"no_workers", orders(4), 0, 0},
		{"all_clean", orders(64), 4, 0},
		{"poison_last_in_range", []string{"order-1", "order-2", "boom-3"}, 1, 1},
		{"poison_first", []string{"boom-1", "order-2", "order-3"}, 1, 1},
		{"two_poisons", []string{"boom-1", "order-2", "boom-3", "order-4"}, 1, 2},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			prices, poisoned := PriceOrders(tc.orders, tc.workers, price)
			if tc.workers <= 0 {
				if prices != nil || poisoned != 0 {
					t.Fatalf("PriceOrders() = %v, %d, want nil, 0", prices, poisoned)
				}
				return
			}
			check(t, prices, tc.orders, poisoned, tc.wantPoisoned)
		})
	}
}

// TestPriceOrdersUnderLoad is the graded constraint: a 100,000-order batch with
// a scatter of poisoned payloads must come back fully priced apart from the
// poisoned entries themselves. A recover registered once per worker turns one
// bad order into thousands of unpriced ones.
func TestPriceOrdersUnderLoad(t *testing.T) {
	const n = 100_000

	in := orders(n)
	wantPoisoned := 0
	for i := 5; i < n; i += 10_000 {
		in[i] = fmt.Sprintf("boom-%07d", i)
		wantPoisoned++
	}

	prices, poisoned := PriceOrders(in, 8, price)
	check(t, prices, in, poisoned, wantPoisoned)
}
