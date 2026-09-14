# Fair Queue

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The scheduler hands work to a shared pool on behalf of many tenants. Throughput is fixed, so the only real question is whose work runs next — and the answer is round-robin: one item per tenant per pass.

A tenant that queues a million rows is entitled to its share of the cluster, not to all of it. A tenant with three rows must not wait behind that backlog, because from its point of view the platform is simply down.

The code in [fairqueue.go](fairqueue.go) compiles, serves every item and preserves each tenant's own order. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Drain` so that:

1. Every queued item is served exactly once and the queues end empty.
2. Tenants are served round-robin: one item each per pass.
3. A tenant with three items is served within the first few passes even when another has 100_000 queued.
4. Each tenant's own items stay in submission order.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a: 3 items, b: 1 item   => a, b, a, a
```

**Example 2:**

```
noisy: 100_000, quiet: 3  => quiet is finished within the first few passes
```

**Example 3:**

```
a: 0 items               => skipped, no infinite loop
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Starvation is a scheduling bug** | Every item is eventually served, and "eventually" is the whole problem. |
| 2 | **Round-robin** | Outer loop over passes, inner loop over tenants — not the other way round. |
| 3 | **Termination** | A pass that serves nothing means everybody is empty; that is the exit. |
| 4 | **Fairness ≠ order** | Interleaving between tenants must not reorder within a tenant. |

## Hint

Look at which loop is on the outside. For a tenant with a million rows, when does the second tenant get its first turn?

## Validate

```bash
make verify
go test -race ./...
```
