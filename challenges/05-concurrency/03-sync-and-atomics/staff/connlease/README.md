# Connection Lease

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The pool lends out a fixed number of database connections. That count is the database's hard limit: lending out more than it holds does not make this service slower, it makes the database refuse connections for every service.

Callers are not careful. A request that retries, or that returns its lease both in an error branch and in a deferred cleanup, calls `Put` twice — routinely. The pool has to be the component that knows how many connections actually exist.

The code in [connlease.go](connlease.go) compiles, blocks correctly when the pool is empty and wakes waiters when a lease comes back. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Put` so that:

1. A borrowed lease returns to the pool and `Available()` reflects it.
2. Returning the same lease twice has no effect the second time.
3. The ceiling holds under careless callers — never more than `capacity` connections held at once.
4. Waiters are still woken when a lease is returned.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
l := p.Get(); p.Put(l)       => Available() back to capacity
```

**Example 2:**

```
p.Put(l); p.Put(l)            => the pool holds one copy of l
```

**Example 3:**

```
capacity 1, 500 callers       => never two holders at once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The pool owns the count** | Callers will get their bookkeeping wrong; the invariant lives here. |
| 2 | **State on the lease** | A returned flag makes the second `Put` a no-op rather than a fabrication. |
| 3 | **Guarded by the same lock** | The flag is read and written under `p.mu`, so concurrent `Put`s cannot both pass. |
| 4 | **Over-issue is an outage** | Exceeding a hard limit takes the dependency down for everyone. |

## Hint

`Put` appends an id to the free list. What is stopping it from appending the same id twice?

## Validate

```bash
make verify
go test -race ./...
```
