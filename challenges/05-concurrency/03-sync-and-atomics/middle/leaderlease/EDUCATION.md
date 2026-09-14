# Expiring Leader Lease

## Intuition

A lease is a lock with a deadline attached. That one addition changes what the mutex is protecting: not just "who holds it" but "who holds it **and until when**", as a single indivisible fact. Read one field without the other and you get an answer that was never true — a holder whose lease ran out, or an expiry belonging to the previous leader.

The classic failure is splitting the decision. `if !l.Held() { l.Take(node) }` reads under one lock and writes under another, and in the window between them every other node can pass the same check. Sixty-four nodes campaign, sixty-four see a free lease, sixty-four become leader, and the scheduled job runs sixty-four times. The fix is not a bigger check but a single critical section that spans the decision and the write.

Expiry is what makes the lock survive a crash. Nothing needs to notice that a node died: its lease simply stops being live, and the next `Acquire` sees an expired one and takes over. `Holder` reflects that immediately, which is why it compares against the clock rather than trusting the stored name.

`Renew` refusing an expired holder looks harsh, and it is the point: while that node was away the cluster may have elected someone else, so a node that let its lease lapse has to campaign again like anyone else.

## Approach

1. `NewLease`: store `ttl` and `now`; leave `holder` empty.
2. `Acquire`: lock; if `holder` is non-empty, is someone else, **and** the lease is still live, return false; otherwise set `holder` and `expiry = now() + ttl`, return true.
3. `Renew`: lock; require `holder == node` and a live lease; then push `expiry` out a full ttl from now.
4. `Release`: lock; if `holder != node`, return; otherwise clear both fields.
5. `Holder`: lock; return `"", false` unless a holder exists and `now()` is before `expiry`.

## Solution

```go
func NewLease(ttl time.Duration, now func() time.Time) *Lease {
	return &Lease{ttl: ttl, now: now}
}

func (l *Lease) Acquire(node string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.holder != "" && l.holder != node && l.now().Before(l.expiry) {
		return false
	}

	l.holder = node
	l.expiry = l.now().Add(l.ttl)
	return true
}

func (l *Lease) Renew(node string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.holder != node || !l.now().Before(l.expiry) {
		return false
	}

	l.expiry = l.now().Add(l.ttl)
	return true
}

func (l *Lease) Release(node string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.holder != node {
		return
	}

	l.holder = ""
	l.expiry = time.Time{}
}

func (l *Lease) Holder() (string, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	if l.holder == "" || !l.now().Before(l.expiry) {
		return "", false
	}
	return l.holder, true
}
```

## Walkthrough

- `TestAcquireAndHolder` pins the basic exclusion and the re-entrant case: the current holder acquiring again is a renewal, not a conflict.
- `TestLeaseExpires` walks the clock to one second either side of the boundary, so an off-by-one in the comparison shows up as a specific failure rather than a flaky one.
- `TestRenew` checks all three rules at once: the holder may renew, a stranger may not, the extension is a full ttl from *now*, and an expired holder is refused.
- `TestRelease` checks that a non-holder cannot release — otherwise a node that lost the lease could cancel its successor on the way out.
- `TestOnlyOneLeaderUnderContention` is the graded constraint: 64 nodes released simultaneously by a closed `start` channel, 200 terms in a row, exactly one winner each time. A check-then-act implementation produces two or more winners within a handful of terms.
- The fake clock is atomic, so the test itself is race-free while many goroutines read the time at once.

## Pitfalls

- Reading the state and writing it in two separate locked sections — the two-leader defect.
- `Holder` trusting `l.holder` without comparing the clock: it then reports a leader that expired minutes ago.
- `Renew` extending from `expiry` instead of `now`: after a long pause the "renewed" lease is already stale.
- Letting anyone `Renew` or `Release`: an old leader coming back from a network partition then evicts the current one.
- Calling `l.now()` outside the lock and passing the result in: two callers can interleave and install expiries out of order.
- `time.Now()` hard-coded inside the type: correct in production, untestable without sleeping.
