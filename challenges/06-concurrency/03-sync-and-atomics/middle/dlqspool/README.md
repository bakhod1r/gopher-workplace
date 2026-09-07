# Dead-Letter Ring Spool

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

When a consumer cannot deliver a message it parks it in a dead-letter spool for an operator to look at. During a real outage those failures arrive faster than anyone drains them — and a spool that grows to hold all of them turns a downstream incident into an out-of-memory kill on your own service.

So the spool is deliberately lossy and fixed-size: it keeps the most recent `capacity` failures and overwrites the oldest, counting every drop so the loss is visible in metrics rather than silent. A ring buffer gives exactly that, with no allocation per message and no shifting of elements.

## Task

Implement the exported function(s) in [dlqspool.go](dlqspool.go) so that:

1. `NewSpool` clamps a non-positive capacity to 1 and allocates the backing array up front.
2. `Push` counts the offer, and when the ring is full overwrites the slot at `head`, advances `head` modulo the capacity, counts a drop, and reports `false`.
3. `Push` otherwise writes at `(head + size) % capacity`, increments `size`, and reports `true`.
4. `Drain` copies out `size` messages starting at `head`, oldest first, resets `head` and `size` to 0, and returns the copy.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  s := NewSpool(3); push a, b, c; s.Drain()
Output: [a b c]
```

**Example 2:**

```
Input:  s := NewSpool(3); push a, b, c, d; s.Drain(), s.Dropped()
Output: [b c d], 1   // the oldest was overwritten
```

**Example 3:**

```
Input:  s := NewSpool(1); push a, b, c; s.Drain()
Output: [c]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Ring buffer indexing** | `head` plus `size` modulo capacity addresses the whole buffer with two ints and no shifting. |
| 2 | **One lock, whole update** | `head`, `size` and the array entry move together; a reader must never see two of the three. |
| 3 | **atomic counters beside a mutex** | `Pushed`/`Dropped` are read without the lock, so they are atomics — updated *inside* the lock, read outside it. |
| 4 | **Bounded memory** | Overwriting is a feature: the spool's cost is fixed no matter how bad the outage. |
| 5 | **Copy on read** | `Drain` returns a fresh slice; the ring's array is reused immediately afterwards. |

## Hint

The two `Push` branches differ only in *where* they write and whether `head` or `size` moves. Full: write at `head`, advance `head`. Not full: write at `(head+size)%capacity`, increment `size`. `Drain` reads `buf[(head+i)%capacity]` for `i` in `0..size`.

## Validate

```bash
make verify
go test -race ./...
```
