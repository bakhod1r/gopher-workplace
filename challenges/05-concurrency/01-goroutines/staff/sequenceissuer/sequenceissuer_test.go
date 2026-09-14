package sequenceissuer

import (
	"slices"
	"testing"
)

func checkUnique(t *testing.T, ids []int64, last int64, orders int) {
	t.Helper()
	if len(ids) != orders {
		t.Fatalf("issued %d ids, want %d", len(ids), orders)
	}
	if last != int64(orders) {
		t.Fatalf("last issued id = %d, want %d", last, orders)
	}
	sorted := slices.Clone(ids)
	slices.Sort(sorted)
	duplicates := 0
	for i := 1; i < len(sorted); i++ {
		if sorted[i] == sorted[i-1] {
			duplicates++
		}
	}
	if duplicates != 0 {
		t.Fatalf("%d duplicate order ids were issued", duplicates)
	}
	for i, id := range sorted {
		if id != int64(i+1) {
			t.Fatalf("sorted ids[%d] = %d, want %d — the sequence has a gap", i, id, i+1)
		}
	}
}

func TestIssueOrderIDs(t *testing.T) {
	cases := []struct {
		name    string
		orders  int
		workers int
	}{
		{"no_orders", 0, 4},
		{"no_workers", 8, 0},
		{"single_order", 1, 4},
		{"single_worker", 500, 1},
		{"more_workers_than_orders", 3, 16},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ids, last := IssueOrderIDs(tc.orders, tc.workers)
			if tc.orders <= 0 || tc.workers <= 0 {
				if ids != nil || last != 0 {
					t.Fatalf("IssueOrderIDs(%d, %d) = %v, %d, want nil, 0", tc.orders, tc.workers, ids, last)
				}
				return
			}
			checkUnique(t, ids, last, tc.orders)
		})
	}
}

// TestIssueOrderIDsUnderLoad is the graded constraint: at checkout scale the
// sequence must stay unique and gap-free. Load-then-store is two atomic
// operations with a window between them, and in that window a second worker
// hands out the same number.
func TestIssueOrderIDsUnderLoad(t *testing.T) {
	const orders = 200_000

	for _, workers := range []int{2, 8, 32} {
		ids, last := IssueOrderIDs(orders, workers)
		if len(ids) != orders {
			t.Fatalf("issued %d ids, want %d", len(ids), orders)
		}
		if last != int64(orders) {
			t.Fatalf("with %d workers the last id was %d, want %d — %d numbers were handed out twice", workers, last, orders, int64(orders)-last)
		}
		checkUnique(t, ids, last, orders)
	}
}
