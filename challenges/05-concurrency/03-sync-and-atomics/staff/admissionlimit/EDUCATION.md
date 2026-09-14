# Downstream Admission Limiter

## Intuition

An atomic load and an atomic add are each indivisible, and putting them next to each other does not make the pair indivisible. Between "there is room" and "take the room", any number of other goroutines can also decide there is room. The cap therefore holds only when nobody is racing for it.

## Approach

1. Read the count.
2. Decide whether there is room.
3. Take the slot **only if the count is still what you read** — that is `CompareAndSwap`.
4. If the CAS fails, somebody else moved first; loop and re-decide.

## Solution

```go
func (l *Limiter) Acquire() bool {
	// CHANGE CODE BELOW THIS LINE
	for {
		current := l.inFlight.Load()
		l.hook()

		if current >= l.limit {
			return false
		}
		if l.inFlight.CompareAndSwap(current, current+1) {
			return true
		}
	}
	// CHANGE CODE ABOVE THIS LINE
}
```

## Walkthrough

Two goroutines arrive at a limiter with a cap of 1 and both read `inFlight == 0`. The buggy version has each of them conclude "there is room" and call `Add(1)`: two requests are admitted, `InFlight` reports 2, and the downstream service sees double the agreed concurrency. With CAS, the first goroutine swaps 0→1 and is admitted; the second's swap fails because the value is no longer 0, so it loops, reads 1, and is correctly rejected. Under the pressure test the atomically tracked peak stays at the cap, and the fast path is still a handful of instructions with no allocation.

## Pitfalls

- `Add(1)` first and then compare, releasing on overflow: the count briefly exceeds the cap, which is exactly what the downstream contract forbids.
- Assuming the window is too small to matter: contention makes it likely, and load spikes make it certain.
- Falling back to a mutex: correct, and it puts a contended lock on the hottest path in the service.
- Forgetting that `Release` must pair with a *successful* `Acquire` only, or the count drifts negative.
