# The Sharded Counter With One Hot Shard

## Intuition

`size & (size - 1)` is the idiom for *testing* whether a number is a power of two — for a power of two it evaluates to 0. The mask for indexing into a power-of-two array is `size - 1`. The two expressions are one character apart and one of them turns the shard index into a constant 0.

## Approach

1. Recognise that `mask` is used as `h & c.mask`, so it must be a run of low bits set, not a power-of-two test.
2. Replace the expression with `size - 1`.
3. Nothing else moves: `size` is already rounded up to a power of two, so `size-1` masks exactly the bits that index the array.

## Solution

```go
mask := uint64(size - 1)
```

## Walkthrough

For `NewCounter(16)`, `size` is 16 and the buggy mask is `16 & 15 == 0`. `ShardOf` then computes a perfectly good 64-bit hash and ands it with 0, so every id routes to shard 0. `Total` is still exact — the increments are atomic and summing 16 shards where 15 are zero gives the right answer — which is why the correctness tests pass and only the distribution tests fail. `Occupied()` reports 1 of 16 after 100000 increments, and under `-race` with eight writers all eight are contending on the same 64-bit word: the padding is intact and useless.

With `mask = 15`, the hash's low four bits select the shard. Over 100000 ids each of the 16 shards receives roughly 6250 events, well over the `100000/16/2` floor the test asserts, and the eight concurrent writers spread over eight separate cache lines.

## Pitfalls

- `mask := uint64(size) % uint64(size-1)`: happens to give 1 for size 2 and nonsense elsewhere; a mask is not a modulus.
- Switching `ShardOf` to `int(h) % len(c.shards)`: it distributes, but `int(h)` can be negative on the conversion, and it throws away the reason `size` was rounded to a power of two in the first place.
- Widening the padding to 128 bytes: the false sharing that remains is not caused by the line size, it is caused by every writer being sent to one slot.
