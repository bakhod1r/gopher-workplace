# Slot Pool

## Intuition

`Broadcast` and a scarce resource are a deliberate pairing: the pool cannot know *which* waiter should get the freed slot, so it wakes them all and lets them race. Exactly one wins; the rest must discover they lost and go back to sleep.

"Discovering you lost" is the `for` loop. With an `if`, a woken worker treats the wake-up as a grant, decrements `free` past zero, and opens a connection the database never agreed to. The pool's entire reason for existing is gone, silently.

## Approach

1. State the predicate the caller waits on: `p.free == 0` means "not yet".
2. Loop on it: `for p.free == 0 { p.cond.Wait() }`.
3. After the loop the lock is held and the predicate is known false, so `p.free--` is safe.

## Solution

```go
func (p *Pool) Acquire() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.waiting.Add(1)
	for p.free == 0 {
		p.cond.Wait()
	}
	p.waiting.Add(-1)
	p.free--
	return p.free
}
```

## Walkthrough

- Every sequential case passes with the bug: a worker that never waits never re-checks anything.
- `TestOneReleaseAdmitsOneWorker` parks three workers on an empty pool — confirmed through the `Waiting` gauge with a bounded spin — then releases a single slot.
- With the `if`, all three proceed: `free` goes to −2 and `Acquire` returns negative numbers. The test's window checks both `Free()` and `Waiting()` and names the symptom.
- After the fix, exactly one worker is admitted, the other two remain parked, and the two remaining releases admit them one at a time.
- Because the gauge is incremented under the mutex that `Wait` releases, the test can never broadcast before a counted worker is genuinely parked.

## Pitfalls

- `if` instead of `for` — the bug. It survives every test where the resource was already available.
- Switching `Release` to `Signal` to "make the `if` correct": it papers over one case and loses wake-ups the moment a second slot is released concurrently.
- Decrementing `free` before the loop and compensating afterwards — now the invariant is broken *inside* the critical section.
- Checking the predicate once before the loop and never inside it, which is the same bug with more lines.
