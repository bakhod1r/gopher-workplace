# Tenant Token-Bucket Limiter

## Intuition

The trap in every rate limiter is that "do I have a token?" and "take a token" look like two operations. They are not. If another goroutine can slip between them, the limit is advisory: N goroutines all read `tokens == 1` and all decide yes.

So the unit of mutual exclusion is the *whole decision*. One `Lock`, one `Unlock`, everything between them. The second idea is lazy refill: instead of a goroutine ticking tokens back in, each caller credits whatever time has passed since the last caller. No timer, no background goroutine, and the arithmetic happens under the lock that already protects the balance.

## Approach

1. `Lock` and `defer Unlock` — every path out of `Allow` must release.
2. If `nowTick > b.lastTick`, add `(nowTick - b.lastTick) * b.perTick`, clamp the result down to `b.capacity`, and set `b.lastTick = nowTick`.
3. If `cost <= 0` or `b.tokens < cost`, return `false` with the balance untouched.
4. Subtract and return `true`.

## Solution

```go
func (b *Bucket) Allow(cost, nowTick int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if nowTick > b.lastTick {
		refill := (nowTick - b.lastTick) * b.perTick
		b.tokens += refill
		if b.tokens > b.capacity {
			b.tokens = b.capacity
		}
		b.lastTick = nowTick
	}
	if cost <= 0 || b.tokens < cost {
		return false
	}
	b.tokens -= cost
	return true
}
```

## Walkthrough

A hundred goroutines call `Allow(1, 0)` on a bucket of 25 with no refill:

- They queue on the mutex. The first twenty-five each see `tokens >= 1`, decrement, and return `true`.
- The twenty-sixth acquires the mutex, sees `tokens == 0`, and returns `false` without touching anything — as do the remaining seventy-four.
- The count of `true` results is exactly 25, deterministically, however the scheduler interleaves them.

Then the refill test: the bucket is drained at tick 0, and a hundred goroutines call `Allow(1, 3)` with `perTick = 2`.

- Whichever goroutine gets the mutex first sees `3 > 0`, credits `3 * 2 = 6` tokens, and sets `lastTick = 3`.
- Every later caller sees `3 > 3` is false and skips the refill entirely. Elapsed time is credited to the *bucket*, once, not to each goroutine.
- Exactly six requests are admitted and the bucket ends at zero.

## Pitfalls

- **Reading the balance under the lock, then spending under a second lock.** Classic check-then-act: the burst test admits more than `capacity` and the limiter is decorative.
- **Advancing `lastTick` outside the refill branch** (or not at all). Set it unconditionally and a rewound clock loses tokens; never set it and every caller re-credits the same ticks, so a hundred goroutines mint a hundred refills.
- **Skipping the clamp.** A tenant idle for a million ticks then gets a million-token burst — the exact thing the capacity exists to prevent.
- **`b.tokens -= cost` before checking**, then adding it back on rejection. The balance goes negative in between, and any concurrent reader sees an impossible state.
- **Making `tokens` an `atomic.Int64` and calling `Add(-cost)`.** `Add` is unconditional; it cannot refuse. A bounded resource needs either a CAS retry loop or a mutex, and here — with three fields moving together — the mutex is the honest choice.
- **Reading a wall clock inside the limiter.** It makes the behaviour untestable and forces a `time.Sleep` into the test suite; pass the tick in.
