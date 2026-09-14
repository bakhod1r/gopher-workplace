# Replica Probe

## Intuition

`out = append(out, v)` is three operations wearing one word: read the slice header, write `out[len]`, write back a header with `len+1`. Run it from many goroutines and two of them read the same length, write the same slot, and store the same new length — one result is silently overwritten and the slice ends up shorter than the input. That is what the pressure test sees: ~93_000 lags for 100_000 replicas.

Even if a mutex were bolted on, the order would still be wrong: with `append`, position is decided by *finish* order, and the controller reads position as *replica identity*.

The right move is to stop sharing a mutable header at all. Preallocate `make([]int, len(replicas))` and let each goroutine write its own index. Distinct slice elements are distinct memory, so concurrent index writes need no synchronisation — and `wg.Wait()` provides the happens-before edge the reader needs.

## Approach

1. Allocate the result at full length up front, so every slot exists before any goroutine runs.
2. Range with the index and have goroutine `i` write `out[i]`.
3. `wg.Wait()` publishes all of those writes to the returning goroutine.

## Solution

```go
out := make([]int, len(replicas))

var wg sync.WaitGroup
for i, replica := range replicas {
	wg.Add(1)
	go func() {
		defer wg.Done()
		out[i] = probe(replica)
	}()
}
wg.Wait()

return out
```

## Walkthrough

- The small ordered cases fail immediately with the bug: `[7 8 9]` comes back shuffled as often as not.
- `empty` passes either way — a zero-length result is right by accident.
- The 100_000-replica test converts the rare lost update into a certainty; the reported length is the loudest possible symptom.
- The goroutine settle confirms the fix waits for every probe rather than returning a partially filled slice.
- Under `-race`, the buggy version reports a write/write race on the slice header; the fixed one is clean because the writes touch disjoint elements.

## Pitfalls

- Guarding `append` with a mutex: race-free, still unordered — it fixes the length and not the contract.
- Sending results down a channel and appending as they arrive: same ordering problem, plus a goroutine to drain it.
- `make([]int, 0, n)` and index writes: the elements exist as capacity but not as length, so `out[i]` panics.
- Reading `out` before `wg.Wait()` — no happens-before edge, so the reader may see zeros even with correct writes.
