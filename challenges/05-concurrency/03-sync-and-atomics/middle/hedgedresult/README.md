# Hedged Request Winner

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Tail latency is usually not a slow *system*, it is an unlucky *request* — one that landed on a replica busy with a compaction. Hedging is the standard cure: ask three replicas the same question simultaneously and use whichever answers first. The other two answers arrive milliseconds later and must be discarded.

"First one wins, the rest are dropped" is a single-writer publication problem. `atomic.Pointer[Result]` holds the answer, and `CompareAndSwap(nil, res)` both publishes it and tells the caller whether it was the one who published — in a single indivisible step, so two replicas finishing on different cores in the same nanosecond cannot both install their answer.

## Task

Implement the exported function(s) in [hedgedresult.go](hedgedresult.go) so that:

1. `NewRace` returns a zero-valued `Race`.
2. `Offer` rejects an empty replica name before counting anything.
3. `Offer` counts the offer, builds a `*Result` carrying the replica, value and attempt number, and returns the result of `winner.CompareAndSwap(nil, res)`.
4. A losing offer increments `dropped` and leaves the installed winner untouched.
5. `Winner` returns `Result{}, false` while the pointer is nil, otherwise a **copy** of the pointed-to result and `true`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  r := NewRace(); r.Offer("eu-1", "42")
Output: true
```

**Example 2:**

```
Input:  r.Offer("eu-1", "42"); r.Offer("us-1", "42"); r.Winner()
Output: false from the second offer; Winner() is still eu-1
```

**Example 3:**

```
Input:  64 replicas Offer at once
Output: exactly one returns true; Dropped() == 63
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **atomic.Pointer[T]** | Publishes a whole struct through one word — no torn reads of its fields. |
| 2 | **CAS against nil** | "Install if still empty" is the write-once primitive, and it reports the winner. |
| 3 | **Publish, don't mutate** | Build the `Result` fully *before* the CAS; after it, it is visible to everyone. |
| 4 | **Return a copy** | Dereferencing on read stops callers mutating shared published state. |
| 5 | **Wasted work is normal** | Hedging trades redundant calls for a shorter tail; the loser path must be cheap and silent. |

## Hint

The whole of `Offer` after the guard is three lines. Do not reach for a mutex, and do not check `Decided()` before the CAS — that check-then-act is exactly the race the CAS exists to close.

## Validate

```bash
make verify
go test -race ./...
```
