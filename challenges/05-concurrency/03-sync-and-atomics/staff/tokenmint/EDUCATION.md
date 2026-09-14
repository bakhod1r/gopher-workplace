# Token Mint

## Intuition

The mutex here is impeccable: taken on every read, taken on every write, released with `defer`. And it protects nothing, because the value that leaves the critical section is a *reference* to the memory the lock was guarding.

A slice is a header — pointer, length, capacity. Returning `m.tokens` copies the header and shares the array. The caller then reads that array long after the lock is gone, while `Rotate` writes to it. The audit record silently mutates as it is being written, and `go test -race` reports the read/write race directly.

The fix is to decide where ownership ends. A snapshot is a *value*, so materialise it — copy the array while the lock is held, hand the copy out, and the caller owns something nobody else can touch.

## Approach

1. Allocate a slice of the same length.
2. `copy` the tokens into it while still holding the lock.
3. Return the copy.

## Solution

```go
out := make([]string, len(m.tokens))
copy(out, m.tokens)
return out
```

## Walkthrough

- `TestSnapshotReportsCurrentTokens` passes with the bug: read immediately, before anything rotates, an alias looks exactly like a copy.
- `TestSnapshotIsFrozen` is the smallest discriminator and needs no concurrency at all — take a snapshot, rotate, and watch the snapshot change.
- `TestSnapshotSurvivesConcurrentRotation` adds the real hazard: the audit job walks its snapshot while 16 slots rotate, which `-race` reports as an unsynchronised read of `m.tokens`.
- The final assertion re-reads the mint to confirm the fix did not accidentally snapshot a stale copy — rotations must still be visible to *later* snapshots.
- Copying strings is cheap here: the headers are copied, the string data is immutable and shared safely.

## Pitfalls

- Returning internal slices or maps from behind a lock — the defect here; the same applies to `map` (which cannot even be copied by assignment) and to pointer fields.
- `out := m.tokens[:]`: a reslice is still the same backing array.
- `append([]string(nil), m.tokens...)`: correct, and equivalent to the copy above.
- Copying *after* releasing the lock: the copy itself then races with `Rotate`.
- Returning a copy of a struct containing a slice: the struct is copied, the slice inside it is still shared.
