# Copying What You Already Own

## Intuition

Two facts decide this:

1. `Blocks` guarantees a block stays valid until the **next** `Next` call.
2. The adapter only calls `Next` when `a.rest` is empty — that is, after every byte
   of the previous block has been copied into a caller's buffer.

So the adapter never holds a reference to a block past the point where the transport
is allowed to reuse it. The defensive copy protects against a hazard the code has
already ruled out, and costs one allocation and one full copy per block.

## Approach

1. Point `a.rest` at the block instead of duplicating it.
2. The existing `a.rest = a.rest[n:]` reslices the view — it never writes to the
   block, so the transport's memory is untouched.

## Solution

```go
a.rest = block
```

## Walkthrough

At 512 blocks the buggy version reports 513 allocations per drain — one per block
plus the adapter itself. With the assignment it reports 0 or 1, flat, at any block
count: the bytes reach the caller through `copy(p, a.rest)`, which writes into the
caller's buffer and allocates nothing.

The correctness tests are unchanged by the fix, which is the point: `TestSmallBuffer`
still splits blocks across `Read` calls, and `TestDataIsCorrectAtScale` compares 32 KiB
of joined blocks byte for byte.

## Pitfalls

- Keeping the copy "to be safe" without checking the contract — that is how a
  service ends up allocating per block on its hottest path.
- Dropping the copy where it *is* needed: if the adapter buffered several blocks, or
  if `Read` could return a slice of `a.rest` to the caller, the transport could
  overwrite live data.
- Writing into `a.rest` (say, to normalise bytes in place): that mutates the
  transport's buffer, which the contract does not permit.
- Reusing one adapter-owned scratch buffer instead: fewer allocations than the bug,
  still a copy per block, and shared mutable state if the adapter is ever shared.
- Measuring at a single block count, where a fixed cost and a per-block cost are
  indistinguishable.
