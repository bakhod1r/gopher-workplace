# Lock-Free Circuit Breaker State

**Level:** middle  
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

A circuit breaker sits in front of a flaky dependency. Every single request touches it, so it is the hottest shared object in the service — a mutex here would serialise the whole request path. The state machine is small enough to live entirely in atomics: three states, a failure counter, and a trip counter.

The interesting part is that the transitions are *conditional*. "Open the breaker" really means "open it **if** it is currently closed" — otherwise a burst of two hundred simultaneous failures would count two hundred trips and stamp on a half-open probe that was already in flight. Conditional transitions are what `CompareAndSwap` is for.

## Task

Implement the exported function(s) in [breakerstate.go](breakerstate.go) so that:

1. `Fail` in `HalfOpen` — CAS `HalfOpen → Open` — returns `Open` immediately.
2. `Fail` otherwise adds 1 to the failure count; if the new count reached the threshold, it CASes `Closed → Open`, and only the winning goroutine increments `Trips`.
3. `Succeed` CASes `HalfOpen → Closed`, then stores 0 into the failure count.
4. `Probe` returns exactly the result of CAS `Open → HalfOpen`, so only one goroutine ever gets the trial slot.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  b := NewBreaker(2); b.Fail(); b.Fail(); b.State()
Output: Open
```

**Example 2:**

```
Input:  b := NewBreaker(1); b.Fail(); b.Probe(); b.Probe()
Output: true, then false   // one probe slot only
```

**Example 3:**

```
Input:  b := NewBreaker(1); b.Fail(); b.Probe(); b.Succeed(); b.State()
Output: Closed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **CompareAndSwap** | Swaps only if the value still matches the one you decided on — and tells you whether it did. |
| 2 | **CAS as an election** | Exactly one of N racing goroutines gets `true`; that is how "one probe" is enforced without a lock. |
| 3 | **atomic.Int64** | `Add` returns the post-increment value, so the goroutine that crossed the threshold knows it did. |
| 4 | **Idempotent edges** | Counting a state *edge* needs CAS; counting inside an `if state == Open` read is a lost-update bug. |
| 5 | **Ordering of the two atomics** | The failure count and the state are separate words; each op must stay correct whatever another goroutine does between them. |

## Hint

Every method is one or two CAS calls and an `Add`. Nothing here needs a mutex, and nothing needs a loop: `Probe` is literally `return b.state.CompareAndSwap(int64(Open), int64(HalfOpen))`.

## Validate

```bash
make verify
go test -race ./...
```
