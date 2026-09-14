# Fair Queue

## Intuition

The two loops are in the wrong order. With tenants on the outside and "drain this tenant" on the inside, the first tenant is served to completion before the second one starts. Every item is eventually served, no item is lost, and the tenant with three rows waits behind a million — which, from its side, is indistinguishable from an outage.

Round-robin is the same two loops swapped: an outer loop over *passes*, an inner loop over tenants, taking at most one item from each. Termination comes from the pass itself — if a full pass serves nothing, every queue is empty.

The per-tenant ordering survives for free, because each tenant's queue is still consumed from the front.

## Approach

1. Loop over passes.
2. In each pass, take at most one item from each non-empty tenant.
3. End when a pass serves nothing at all.

## Solution

```go
for {
	servedThisPass := false
	for _, tenant := range s.tenants {
		queue := s.queues[tenant]
		if len(queue) == 0 {
			continue
		}
		item := queue[0]
		s.queues[tenant] = queue[1:]

		run(tenant, item)
		served = append(served, tenant)
		servedThisPass = true
	}
	if !servedThisPass {
		return served
	}
}
```

## Walkthrough

- `TestDrainServesEveryItem` passes with the bug — completeness was never the issue.
- `TestRoundRobinAcrossTenants` is the smallest discriminator: four items, and the second slot must belong to the other tenant.
- `TestSmallTenantIsNotStarved` is the production shape — 100_000 against 3 — and asserts a *position* bound rather than a timing one, so it is exact.
- `TestTenantsKeepTheirOwnOrder` makes sure interleaving did not reorder anything within a tenant.
- `TestUnevenBacklogsAllDrain` includes a tenant with an empty queue, which is what the `servedThisPass` flag has to handle without spinning.
- Iterating `s.tenants` (a slice) rather than the map keeps the pass order deterministic; ranging a map would randomise it.

## Pitfalls

- Draining each producer fully before moving on — the defect here.
- Terminating on "the first tenant is empty": tenants with items left are then dropped.
- Ranging the map instead of the slice: fair on average, and the service order is unpredictable, which makes incidents hard to reason about.
- Weighted fairness by tenant size: a real design, and it is not what this contract promises.
