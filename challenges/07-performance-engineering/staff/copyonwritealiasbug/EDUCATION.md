# The Snapshot That Moves Under You

## Intuition

The condition `l.shared && cap(l.items) == len(l.items)` encodes the reasoning "we only disturb the snapshot when the append reallocates". That is backwards. When the append reallocates, the snapshot is safe — it keeps the old array. It is the append that *fits* in spare capacity that writes into the array the snapshot is reading.

## Approach

1. Recognise that sharing alone decides whether a copy is owed.
2. Reduce the condition to `l.shared`.
3. The body already clears `shared` after copying, so the next appends run without copying again.

## Solution

```go
needCopy = l.shared
```

## Walkthrough

Start with `New(8)`, append 1, 2, 3, and snapshot: `snap` has length 3 over an array of capacity 8, and `shared` is true. `Rollback(1)` reslices the list's own view to `[1 2]` — the snapshot is untouched, still length 3. Then `Append(99)`: with the bug, `cap` is 8 and `len` is 2, so no copy is made and the append writes 99 at index 2 of the shared array. `snap[2]` is now 99, a value written after the snapshot was taken.

With `needCopy = l.shared`, that append copies `[1 2]` into a fresh array first, so 99 lands there and `snap[2]` stays 3.

The other assertions pin down the cost. `TestOneCopyPerSnapshot` fails with the bug for the opposite reason: with capacity 1024 and 8 items, no append ever hits the reallocation boundary, so `Copies()` is 0 when it should be 1 — the copy was never paid for at all. And `AllocsPerRun` over `Snapshot` stays 0 either way, which is the guard against "fixing" this by copying eagerly in `Snapshot`.

## Pitfalls

- Copying inside `Snapshot`: correct, and it destroys the point of the type — the read path now allocates on every snapshot, and the alloc-ceiling test says so.
- `cap(l.items) > len(l.items)` — the inverted condition. It fixes the write-through case and then copies on every append that grows, which is a copy per reallocation forever, since `shared` gets cleared and set again by nothing.
- Making `Rollback` copy instead: the write-through happens on the append, and a snapshot followed by a plain append with spare capacity still aliases.
