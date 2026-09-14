# Sharded Ingest Counters

## Intuition

Cache coherence works on lines, not variables. Eight `atomic.Int64` shards packed back to back occupy one 64-byte line, so eight cores incrementing "their own" counter are all writing the same line — every increment invalidates it in the other seven caches. The counters are independent; the hardware does not know that.

## Approach

1. Recognise that the shard struct is exactly one word wide.
2. Pad it out to a full cache line so each shard starts on its own line.
3. Leave the counter logic alone — this is purely a layout fix.

## Solution

```go
type shard struct {
	// CHANGE CODE BELOW THIS LINE
	events atomic.Int64
	_      [CacheLine - 8]byte
	// CHANGE CODE ABOVE THIS LINE
}
```

## Walkthrough

Before the fix, `make([]shard, 8)` lays eight counters end to end inside one line. Under the pressure test each worker hammers its own index, and every one of those 100_000 increments takes exclusive ownership of the shared line away from the other cores — the fleet paid for sharding and kept the contention. After padding, `unsafe.Sizeof(shard{})` is 64 and neighbouring shards are 64 bytes apart, so each core writes a line no other core touches. The tallies are identical; the coherence traffic is not.

## Pitfalls

- Padding with a field of a real type instead of `_ [N]byte`: it works, and now the struct has a member somebody will "clean up".
- Hard-coding 56 instead of `CacheLine - 8`: the intent disappears and the next platform bump silently unpads it.
- Padding the *slice* rather than the element (allocating spacer shards): the elements still sit adjacently.
- Assuming the Go compiler will pad hot fields for you; layout is your responsibility.
