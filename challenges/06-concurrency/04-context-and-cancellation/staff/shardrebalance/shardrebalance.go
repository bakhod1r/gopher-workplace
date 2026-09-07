// Package shardrebalance — Gopher Workplace challenge.
package shardrebalance

import (
	"context"
	"sync"
	"sync/atomic"
)

// Coordinator owns one long-running lease per shard. Each lease has its own
// cancellable context and a monitor goroutine that exits when the lease is
// cancelled. Rebalancing reassigns a shard to a new owner, which must retire
// the previous lease — the cluster rebalances thousands of times a day.
type Coordinator struct {
	mu       sync.Mutex
	assigned map[string]context.CancelFunc
	live     atomic.Int64
	retired  atomic.Int64
}

// NewCoordinator returns a coordinator with no shards assigned.
func NewCoordinator() *Coordinator {
	return &Coordinator{assigned: map[string]context.CancelFunc{}}
}

// Assign takes ownership of a shard, replacing any previous assignment. The
// lease that is replaced must be retired, not merely forgotten.
//
// Examples:
//
//	c.Assign(ctx, "shard-1"); c.Live()  => 1
//	c.Assign(ctx, "shard-1"); c.Assign(ctx, "shard-1"); c.Live()  => 1
func (c *Coordinator) Assign(parent context.Context, shard string) {
	ctx, cancel := context.WithCancel(parent)

	c.mu.Lock()
	previous, existed := c.assigned[shard]
	c.assigned[shard] = cancel
	c.mu.Unlock()

	// CHANGE CODE BELOW THIS LINE
	if existed {
		_ = previous
	}
	// CHANGE CODE ABOVE THIS LINE

	c.live.Add(1)
	go func() {
		<-ctx.Done()
		c.live.Add(-1)
		c.retired.Add(1)
	}()
}

// Release gives up a shard and retires its lease.
func (c *Coordinator) Release(shard string) {
	c.mu.Lock()
	cancel, ok := c.assigned[shard]
	delete(c.assigned, shard)
	c.mu.Unlock()
	if ok {
		cancel()
	}
}

// Live reports how many lease monitors are still running.
func (c *Coordinator) Live() int64 { return c.live.Load() }

// Retired reports how many leases have been retired.
func (c *Coordinator) Retired() int64 { return c.retired.Load() }

// Held reports how many shards the coordinator currently owns.
func (c *Coordinator) Held() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.assigned)
}
