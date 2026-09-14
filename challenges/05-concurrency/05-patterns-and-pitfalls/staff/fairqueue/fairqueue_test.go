package fairqueue

import (
	"fmt"
	"testing"
)

func TestDrainServesEveryItem(t *testing.T) {
	s := NewScheduler()
	s.Submit("a", 1)
	s.Submit("a", 2)
	s.Submit("b", 3)

	var got []string
	served := s.Drain(func(tenant string, item int) {
		got = append(got, fmt.Sprintf("%s%d", tenant, item))
	})

	if len(served) != 3 || len(got) != 3 {
		t.Fatalf("served %v (%v), want 3 items", served, got)
	}
	if s.Pending("a") != 0 || s.Pending("b") != 0 {
		t.Fatalf("items left queued: a=%d b=%d", s.Pending("a"), s.Pending("b"))
	}
}

// TestRoundRobinAcrossTenants is the discriminator: a noisy tenant must not be
// served to completion before anybody else starts.
func TestRoundRobinAcrossTenants(t *testing.T) {
	s := NewScheduler()
	for i := 0; i < 3; i++ {
		s.Submit("a", i)
	}
	s.Submit("b", 100)

	served := s.Drain(func(string, int) {})

	if len(served) != 4 {
		t.Fatalf("served %d items, want 4", len(served))
	}
	if served[1] != "b" {
		t.Fatalf("service order was %v, want b served in the second slot — one tenant "+
			"was drained to completion before the other started", served)
	}
}

// TestSmallTenantIsNotStarved is the shape that matters in production: one
// tenant with a huge backlog, one with a handful of rows.
func TestSmallTenantIsNotStarved(t *testing.T) {
	const noisy = 100_000

	s := NewScheduler()
	for i := 0; i < noisy; i++ {
		s.Submit("noisy", i)
	}
	for i := 0; i < 3; i++ {
		s.Submit("quiet", i)
	}

	served := s.Drain(func(string, int) {})

	if len(served) != noisy+3 {
		t.Fatalf("served %d items, want %d", len(served), noisy+3)
	}

	// The quiet tenant's last item must be served within a few passes, not after
	// the entire noisy backlog.
	last := -1
	for i, tenant := range served {
		if tenant == "quiet" {
			last = i
		}
	}
	if last > 16 {
		t.Fatalf("the quiet tenant's last item was served at position %d of %d — it "+
			"waited behind the whole noisy backlog", last, len(served))
	}
}

// TestTenantsKeepTheirOwnOrder checks fairness did not cost per-tenant ordering.
func TestTenantsKeepTheirOwnOrder(t *testing.T) {
	s := NewScheduler()
	for i := 0; i < 5; i++ {
		s.Submit("a", i)
		s.Submit("b", 100+i)
	}

	seen := map[string][]int{}
	s.Drain(func(tenant string, item int) {
		seen[tenant] = append(seen[tenant], item)
	})

	for tenant, want := range map[string][]int{
		"a": {0, 1, 2, 3, 4},
		"b": {100, 101, 102, 103, 104},
	} {
		got := seen[tenant]
		if len(got) != len(want) {
			t.Fatalf("tenant %s got %v, want %v", tenant, got, want)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("tenant %s got %v, want %v — a tenant's own items must stay in "+
					"submission order", tenant, got, want)
			}
		}
	}
}

// TestUnevenBacklogsAllDrain keeps the loop terminating with lopsided queues.
func TestUnevenBacklogsAllDrain(t *testing.T) {
	s := NewScheduler()
	counts := map[string]int{"a": 1, "b": 7, "c": 0, "d": 3}
	for tenant, n := range counts {
		for i := 0; i < n; i++ {
			s.Submit(tenant, i)
		}
	}

	served := s.Drain(func(string, int) {})

	total := 0
	for _, n := range counts {
		total += n
	}
	if len(served) != total {
		t.Fatalf("served %d items, want %d", len(served), total)
	}
	for tenant := range counts {
		if got := s.Pending(tenant); got != 0 {
			t.Fatalf("tenant %s still has %d items queued", tenant, got)
		}
	}
}
