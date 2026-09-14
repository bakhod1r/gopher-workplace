# Lease Keeper

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

A lease holds a connection-pool slot for the life of a request. The slot comes back exactly once: either the request finishes and closes the lease, or the request is cancelled and a `context.AfterFunc` hook returns it. Returning the same slot twice hands one connection to two requests, which corrupts responses in ways that are almost impossible to trace.

The code in [leasekeeper.go](leasekeeper.go) compiles and returns the slot on both paths. When a request closes its lease and the server later cancels the parent context, the slot is returned twice. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Close` so that:

1. A lease returns its slot exactly once, for every ordering of `Close` and cancellation.
2. `Close` after cancellation returns nothing extra — the hook already did it.
3. Calling `Close` twice returns the slot once.
4. Across 100_000 leases closed under a parent that is cancelled afterwards, the pool sees exactly 100_000 releases.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
l := Acquire(ctx, ret); l.Close(); l.Released()    => 1
```

**Example 2:**

```
l := Acquire(ctx, ret); cancel(); l.Close(); l.Released()   => 1
```

**Example 3:**

```
l.Close(); l.Close(); l.Released()                 => 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`stop()`'s return value** | `true` means the callback was prevented and is now *your* job; `false` means it already ran or is running. |
| 2 | **Exactly-once cleanup** | Two paths can fire; the stop result is the arbitration between them. |
| 3 | **Idempotence for free** | The second `Close` gets `false`, so no extra guard flag is needed. |
| 4 | **Double release is worse than a leak** | A leaked slot starves the pool; a doubled slot corrupts two live requests. |

## Hint

`stop()` returns a `bool` and the buggy code throws it away. What question is it answering?

## Validate

```bash
make verify
go test -race ./...
```
