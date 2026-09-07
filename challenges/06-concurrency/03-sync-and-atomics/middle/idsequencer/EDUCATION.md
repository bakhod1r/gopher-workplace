# Leased ID Range Sequencer

## Intuition

`atomic.Add` is a hammer with one motion: it always applies. That is perfect for counters that have no upper bound — requests served, bytes written — and useless the moment the update becomes *conditional*. You cannot ask `Add` to increment "only if the result stays under the ceiling", because by the time you see the result it has already been applied and another goroutine may have read it.

`CompareAndSwap` is the conditional form. It carries the value you based your decision on, and the hardware only performs the write if that value is still there. If it is not, your decision was made on stale data, so you throw it away and decide again. That loop — load, decide, swap, retry — is the standard shape for every bounded lock-free update, and it is exactly a hand-rolled optimistic transaction.

## Approach

1. `NewSequencer`: store `start` and `limit`; if `limit < start`, clamp `limit` to `start` so the lease is simply empty; `next.Store(start)`.
2. `Next`: loop forever — `cur := s.next.Load()`; if `cur >= s.limit` the lease is exhausted, return `0, false`; `if s.next.CompareAndSwap(cur, cur+1) { return cur + 1, true }`; otherwise loop.
3. `Reserve`: reject `n == 0` up front. Loop — `cur := s.next.Load()`; if `s.limit-cur < n` there is not enough left, return `0, 0, false`; `if s.next.CompareAndSwap(cur, cur+n) { return cur + 1, cur + n, true }`.
4. `Issued` is `next - start`; `Remaining` is `limit - next`.

## Solution

```go
func NewSequencer(start, limit uint64) *Sequencer {
	s := &Sequencer{limit: limit, start: start}
	if limit < start {
		s.limit = start
	}
	s.next.Store(start)
	return s
}

func (s *Sequencer) Next() (uint64, bool) {
	for {
		cur := s.next.Load()
		if cur >= s.limit {
			return 0, false
		}
		if s.next.CompareAndSwap(cur, cur+1) {
			return cur + 1, true
		}
	}
}

func (s *Sequencer) Reserve(n uint64) (uint64, uint64, bool) {
	if n == 0 {
		return 0, 0, false
	}
	for {
		cur := s.next.Load()
		if s.limit-cur < n { // no overflow: cur <= limit always holds
			return 0, 0, false
		}
		if s.next.CompareAndSwap(cur, cur+n) {
			return cur + 1, cur + n, true
		}
	}
}
```

## Walkthrough

A lease of 40 ids, 128 goroutines each calling `Next` once:

- Say A and B both `Load` and see 7. Both decide the id 8 is available. Both attempt `CompareAndSwap(7, 8)`.
- The hardware serialises the two CAS instructions on that cache line. A wins and returns 8. B's compare finds 8 where it expected 7, so the swap does not happen and B gets `false` back.
- B loops, loads 8 this time, and takes 9. No id was handed out twice, and none was skipped.
- When the value reaches 40 every remaining goroutine sees `cur >= limit` and returns `0, false`. Exactly 40 succeed, and the test verifies the granted ids are precisely `1..40` — no duplicates, no gaps.

`Reserve` is the same shape with a wider stride, which is why the block test can assert that the granted ranges *tile* the lease: 25 blocks of 4 covering all 100 ids, each id owned by exactly one worker.

Note there is no mutex anywhere, and no goroutine ever blocks. A goroutine that loses a race does more work, but it is never parked — that is the practical difference between lock-free and lock-based, and it is why this pattern suits a counter touched on every request.

## Pitfalls

- **`if s.next.Load() < s.limit { s.next.Add(1) }`.** The check and the increment are two separate atomic operations, so a hundred goroutines can all pass the check when one id remains, and the sequencer hands out ids past the ceiling.
- **Reusing `cur` after a failed CAS.** The whole reason the CAS failed is that `cur` is stale; the loop must reload before deciding again.
- **`cur + n > s.limit` as the bounds check.** With `uint64`, a large `n` wraps the sum around zero and the test passes when it should fail. Compare `limit - cur < n` instead.
- **Returning `cur` rather than `cur+1`.** `next` holds the *highest id handed out*, so the id you just claimed is one past it. Off by one here means two processes both use `start`.
- **Handing out a partial block** when fewer than `n` ids remain. Callers use the range as a contiguous span; a short block silently overruns into the next process's range.
- **Putting a mutex around it.** It would be correct, but it parks every request goroutine on the hottest counter in the service to guard a single word — precisely what CAS exists to avoid.
- **Forgetting `n == 0`.** Without the guard, `Reserve(0)` "succeeds" and returns the range `cur+1 .. cur`, which is empty and inverted.
