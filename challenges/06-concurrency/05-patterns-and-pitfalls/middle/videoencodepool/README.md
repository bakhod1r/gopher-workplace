# Transcode Farm Worker Pool

**Level:** middle
**Topic:** 06-concurrency → 05-patterns-and-pitfalls

## Context

The transcode farm turns uploaded clips into a delivery profile. Encoding is CPU-bound, so the farm runs a fixed pool of encoders sized to the machine rather than one goroutine per clip. Editors upload the occasional corrupt file, and losing a five-hundred-clip batch to one bad upload is unacceptable: the failure is recorded next to its clip and the pool keeps going.

## Task

Implement the stubbed function in [videoencodepool.go](videoencodepool.go) so that:

1. Distribute the clips over `workers` encoder goroutines through a jobs channel (a count below 1 means 1).
2. Return exactly one `EncodeOutcome` per clip, in queue order.
3. A failing clip gets `Err` set and an empty `Profile`; the pool must not stop.
4. Every clip is encoded exactly once.
5. Return an empty (non-nil) slice for an empty queue.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  EncodeClips(["a" "bad-b"], 2, encode)
Output: [{a a.h264 <nil>} {bad-b  errEncode}]
```

**Example 2:**

```
Input:  EncodeClips(["z" "a" "m"], 3, encode)
Output: [{z z.h264 <nil>} {a a.h264 <nil>} {m m.h264 <nil>}]
```

**Example 3:**

```
Input:  EncodeClips(nil, 2, encode)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Worker pool | A fixed number of goroutines ranging over one jobs channel — the right shape when the work is CPU-bound. |
| 2 | Indices as jobs | Sending `i` rather than the clip lets each worker write `out[i]` and keeps the report in queue order. |
| 3 | Errors as data | Storing `Err` in the result type reports partial failure without cancelling siblings. |
| 4 | Close ends the pool | `close(jobs)` after the last index is what makes every worker's `range` return, so `wg.Wait()` can finish. |

## Hint

`out := make([]EncodeOutcome, len(clips))` and a `jobs := make(chan int)`. No mutex is needed: each index has exactly one writer.

## Validate

```bash
make verify
```
