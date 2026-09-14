# Sixteen Shards And Still One Lock's Worth Of Throughput

## Intuition

Striping trades one lock for N locks. The trade only pays if the stripe index is a function of the whole key. Deriving it from the key's length makes the index take as many values as there are distinct lengths — stack keys in a profiler are mostly a handful of lengths, so the load collapses onto a few shards and the other locks are never taken.

## Approach

1. Hash the key's bytes, not a property of the key.
2. Reduce the hash modulo the number of stripes so the index stays in range.

## Solution

```go
func (s *StripedMap) stripe(key string) int {
	return int(hashKey(key) % uint32(len(s.shards)))
}
```

`hashKey` is FNV-1a over the whole key: every byte changes the result, so distinct keys land on distinct stripes as often as a hash allows.

## Walkthrough

The buggy version is stable and in range, which is what most tests of a stripe function check — the same key always maps to the same shard, so `Add` and `Get` agree and nothing is ever lost or raced. `TestKeysSpreadOverEveryStripe` is what pins it: with 4096 keys over 8 stripes it demands every shard non-empty and none above twice the mean. Length-derived indices leave four shards empty and pile three quarters of the keys on one.

`TestConcurrentWritersAreSafe` under `-race` holds the other half of the contract: whatever the index is, it must be computed the same way by every caller so one mutex guards each entry.

## Pitfalls

- Hashing only a prefix of the key, which degrades the same way when keys share a common prefix — stack keys usually do.
- Using a different hash in the read path than in the write path, which loses entries instead of spreading them.
- A stripe count that is not co-prime with a structured hash: `hash % 16` on hashes whose low bits are constant leaves most shards empty even with a real hash.
