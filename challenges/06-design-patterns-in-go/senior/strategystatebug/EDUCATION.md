# One Rotation for Everybody

## Intuition

`RoundRobin` is a factory: each call is supposed to hand back an independent
strategy. The rotation state decides whether that is true. A package-level `cursor`
makes every balancer in the process a view onto one counter, so pools interfere
in proportion to their traffic — the classic "works with one pool" bug.

Moving the counter inside the factory changes nothing about the algorithm and
everything about ownership: each call to `RoundRobin` creates a fresh `cursor`, and
the returned closure is the only thing that can see it.

## Approach

1. Declare `cursor` inside `RoundRobin`, before the returned closure.
2. Leave the rest of the algorithm untouched.
3. Delete the package-level variable — nothing else refers to it.

## Solution

```go
func RoundRobin() Balancer {
	cursor := 0
	return func(backends []string) string {
		if len(backends) == 0 {
			return ""
		}
		pick := backends[cursor%len(backends)]
		cursor++
		return pick
	}
}
```

## Walkthrough

With the bug, `x.Next()` and `y.Next()` both increment the one `cursor`. Two pools
alternating requests advance it twice per round, so each pool sees only every other
backend — and which one it starts on depends on how much traffic the *other* pool
took first.

With the closure variable, `x`'s balancer holds cursor 0,1,2… and `y`'s holds its
own. `TestSharedBalancerKeepsOneRotation` still passes because sharing is now
expressed by sharing the *value* — `rr` passed to both pools — which is exactly how
a caller should ask for it.

## Pitfalls

- Keeping the package variable and "fixing" it with a mutex: correct under race
  detection, still one rotation for the whole process.
- Storing the cursor on `Pool` instead: it works for pools, but `RoundRobin` is a
  `Balancer` and must be usable without one.
- Resetting the cursor when `len(backends)` changes, which quietly re-starts the rotation.
- Capturing the cursor by pointer into a shared struct — same sharing, more indirection.
- Trusting a test suite that only ever builds one pool.
