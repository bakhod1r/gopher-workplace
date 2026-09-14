# Error Count Snapshots

## Intuition

An `atomic.Pointer` publication is only as safe as the promise that the published object never changes. The mutex here serialises writers against each other, which is necessary — and it says nothing at all to the lock-free readers, who are already holding the very object the writer is mutating.

## Approach

1. Load the current snapshot as the base.
2. Build a **new** snapshot: fresh map, copied entries, incremented count and version.
3. Publish the new pointer with a single store; never touch the old object.

## Solution

```go
	// CHANGE CODE BELOW THIS LINE
	old := r.Current()

	next := &Snapshot{
		Version: old.Version + 1,
		Counts:  make(map[string]int64, len(old.Counts)+1),
	}
	for k, v := range old.Counts {
		next.Counts[k] = v
	}
	next.Counts[route]++

	r.current.Store(next)
	// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

In the buggy version every `Record` mutates the map a reader may be ranging over: `-race` reports the map read against the map write, and the runtime can abort with `concurrent map iteration and map write`. A dashboard that captured a snapshot to compute a rate sees its own baseline shift underneath it. Copy-on-write moves the mutation to an object nobody else can reach yet; the atomic store is the release that publishes it, and every reader keeps a stable, self-consistent view for as long as it holds the pointer. Under the pressure test the final version and total both land on exactly 100_000, because the writers still serialise on the mutex.

## Pitfalls

- Copying the struct but sharing the map: the map is a reference, so the "new" snapshot mutates the old one's data.
- Dropping the mutex now that publication is atomic: two writers would then both copy the same base and one increment would be lost.
- Copying on every record for a very large map is O(n) per write — real systems shard or batch; correctness first, then measure.
- Handing readers the map directly and asking them not to write to it: the same unenforced promise that caused this bug.
