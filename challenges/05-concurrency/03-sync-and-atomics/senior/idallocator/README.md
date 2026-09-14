# ID Allocator

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Order IDs are drawn from a pre-allocated block. Every API worker draws from the same allocator, and a duplicate ID means two customers share an order — a data-integrity incident, not a glitch. The counter is a single atomic word precisely so the draw needs no lock.

The code in [idallocator.go](idallocator.go) compiles, has no data races, and hands the same ID to several workers under load. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Next` so that:

1. Every successful draw returns an ID no other caller receives.
2. Draws past the end of the block return `0, false`.
3. `Issued()` never exceeds the block size.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a := NewAllocator(2); a.Next(); a.Next()   => (0, true), (1, true)
```

**Example 2:**

```
NewAllocator(1).Next(); a.Next()           => (0, true), (0, false)
```

**Example 3:**

```
32 workers draw from a block of 32   => 32 distinct IDs
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check-then-act** | `Load` then `Store` is two atomic operations with an open window between them. |
| 2 | **CAS retry loop** | A failed CAS means somebody moved the counter — re-read and try again. |
| 3 | **Why not `Add`** | `Add` cannot refuse past the limit; the bound is what forces the compare-and-swap. |
| 4 | **Race-free ≠ correct** | Both accesses are atomic, so `-race` is silent while the invariant breaks. |

## Hint

Write out what two workers do when both read `next == 7` before either stores.

## Validate

```bash
make verify
go test -race ./...
```
