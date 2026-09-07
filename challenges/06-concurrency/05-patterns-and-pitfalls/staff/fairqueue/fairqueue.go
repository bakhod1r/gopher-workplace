// Package fairqueue — Gopher Workplace challenge.
package fairqueue

import "sync"

// Scheduler hands work to the shared pool on behalf of many tenants. Each tenant
// has its own backlog, and the pool's throughput is fixed — so the only question
// is whose work runs next.
//
// The answer is round-robin: one item per tenant per pass. A tenant that queues
// a million rows is entitled to its share, not to the whole cluster, and a
// tenant with three rows must not wait behind it.
type Scheduler struct {
	mu      sync.Mutex
	tenants []string
	queues  map[string][]int
}

// NewScheduler returns an empty scheduler.
func NewScheduler() *Scheduler {
	return &Scheduler{queues: make(map[string][]int)}
}

// Submit adds an item to a tenant's backlog.
func (s *Scheduler) Submit(tenant string, item int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, known := s.queues[tenant]; !known {
		s.tenants = append(s.tenants, tenant)
	}
	s.queues[tenant] = append(s.queues[tenant], item)
}

// Pending reports how many items are still queued for a tenant.
func (s *Scheduler) Pending(tenant string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.queues[tenant])
}

// Drain hands every queued item to run, in the order the scheduler chooses, and
// reports the tenants in the order they were served.
//
// Examples:
//
//	a: 3 items, b: 1 item  => a, b, a, a
func (s *Scheduler) Drain(run func(tenant string, item int)) []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	var served []string

	// CHANGE CODE BELOW THIS LINE
	for _, tenant := range s.tenants {
		for len(s.queues[tenant]) > 0 {
			item := s.queues[tenant][0]
			s.queues[tenant] = s.queues[tenant][1:]

			run(tenant, item)
			served = append(served, tenant)
		}
	}

	return served
	// CHANGE CODE ABOVE THIS LINE
}
