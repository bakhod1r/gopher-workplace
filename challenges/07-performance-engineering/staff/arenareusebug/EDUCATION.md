# The Arena That Resets Its Chunks Away

## Intuition

A bump allocator is two numbers: which chunk, and how far into it. Resetting means setting both to zero. `a.chunks = a.chunks[:0]` is not part of that — it keeps the outer slice's capacity but drops every reference to the chunks themselves, so the next `Alloc` finds no chunk to bump through and buys a new one. The arena becomes a slow `make`.

## Approach

1. Keep `a.cur = 0` and `a.off = 0` — that is the rewind.
2. Delete the line that truncates `a.chunks`.
3. `Alloc` already walks forward through `a.chunks` before appending, so with the chunks still present it reuses them without any other change.

## Solution

```go
a.cur = 0
a.off = 0
```

## Walkthrough

Take `NewArena(4096)` and `Round(32, 64)`: 32 allocations of 64 bytes is 2048 bytes, so `Alloc` makes one chunk and `ChunksAllocated` is 1. With the bug, the next `Round` calls `Reset`, which truncates `a.chunks` to length 0; `Alloc` then finds `a.cur == len(a.chunks)`, falls through to `make([]byte, 4096)` and `a.made` becomes 2. After 100000 rounds `ChunksAllocated` is 100001 — one fresh 4 KB chunk per round, all of it garbage for the collector.

With the fix, `Reset` leaves `a.chunks` holding its one chunk. `Alloc` sees `a.off+64 <= 4096` and returns a slice of the chunk already there. `ChunksAllocated` stays at 1 through all 100000 rounds, and `AllocsPerRun` over a warm `Round` is 0.

## Pitfalls

- `a.chunks = a.chunks[:1]` "keep just the first chunk": a round that needs three chunks then reallocates two of them every time.
- Zeroing the chunks on reset (`clear(a.chunks[i])`): correct memory, but it turns an O(1) reset into O(bytes). A bump allocator documents its contents as undefined precisely to avoid this.
- Judging reuse by `Bytes()`: with the bug the arena still holds one 4 KB chunk at the end of every round, so `Bytes()` looks identical. Only a counter of chunks ever requested tells the truth.
