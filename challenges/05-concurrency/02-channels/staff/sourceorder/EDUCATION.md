# Source Order

## Intuition

A channel preserves the order of sends performed *by one goroutine*. It promises nothing about sends performed by many: once each record has its own goroutine, the order on the wire is whatever the scheduler picks, and a shard's transactions arrive shuffled.

The planted code looks conscientious — it even tracks the per-record goroutines with an inner `WaitGroup`, so nothing is lost and the close still happens at the right time. Every record arrives exactly once. Only the *order* is destroyed, which is the one property the replica depends on.

It also buys nothing: the merged channel is a single point of serialisation, so the extra goroutines just queue up on it in a random order.

## Approach

1. Delete the per-record goroutine and the inner `WaitGroup`.
2. Send from the source's own forwarding goroutine, in loop order.
3. The outer `WaitGroup` plus closer goroutine already handle termination.

## Solution

```go
for r := range src {
	out <- r
}
```

## Walkthrough

- `one_source` with 5 records often passes with the bug: too few goroutines, too little contention.
- The consumer checks order *as it reads*, so a violation is detected at the first out-of-sequence record rather than by sorting afterwards.
- The `no_sources` case pins termination: with no sources, `wg.Wait()` returns immediately and the stream must still close.
- `TestWideReplayKeepsShardOrder` is the discriminator at scale — 160_000 records across 16 shards make reordering a certainty.
- The goroutine settle catches the other failure mode of the buggy shape: 160_000 simultaneous senders is a real resource ceiling, not just a correctness problem.

## Pitfalls

- One goroutine per item on a shared channel — the defect here; it converts a total order into a random one.
- Buffering `out` to "restore" order: buffering changes nothing about which sender wins the race.
- Sorting downstream by sequence number: possible, but it requires unbounded buffering and knowledge of every source's watermark.
- Serialising the sources into one goroutine: order-safe, and it makes a slow shard block every other shard.
