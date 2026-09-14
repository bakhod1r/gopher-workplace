# Client-Side Retry Budget

## Intuition

This is a bounded resource whose bound is not a constant — it is a function of other live state. `permitted = floor + requests × ratio / 100` changes every time a request is recorded, so it cannot be cached, decremented, or precomputed. It has to be evaluated at the moment of the decision, from the same consistent snapshot that the decision then mutates.

That rules out doing it with atomics. You could make `requests` and `retries` both `atomic.Int64`, but reading two atomics gives you two values that were never simultaneously true, and there is no compare-and-swap that spans both. When a decision depends on several fields at once, the mutex is not the lazy choice — it is the only correct one.

## Approach

1. `NewBudget`: clamp `ratio` and `minRetries` up to zero and store them.
2. `Request`: `Lock`/`defer Unlock`; `b.requests++`.
3. `AllowRetry`: `Lock`/`defer Unlock`; compute `permitted := b.minRetries + (b.requests*b.ratio)/100`; if `b.retries >= permitted`, `b.denied.Add(1)` and return `false`; else `b.retries++`, `b.allowed.Add(1)`, return `true`.
4. `Roll`: `Lock`/`defer Unlock`; zero `requests` and `retries`; `b.epoch++`; return the epoch. The cumulative atomics are deliberately untouched.

## Solution

```go
func NewBudget(ratio, minRetries int64) *Budget {
	if ratio < 0 {
		ratio = 0
	}
	if minRetries < 0 {
		minRetries = 0
	}
	return &Budget{ratio: ratio, minRetries: minRetries}
}

func (b *Budget) Request() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.requests++
}

func (b *Budget) AllowRetry() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	permitted := b.minRetries + (b.requests*b.ratio)/100
	if b.retries >= permitted {
		b.denied.Add(1)
		return false
	}
	b.retries++
	b.allowed.Add(1)
	return true
}

func (b *Budget) Roll() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.requests = 0
	b.retries = 0
	b.epoch++
	return b.epoch
}
```

## Walkthrough

200 requests, ratio 10%, floor 5 — so `permitted` is `5 + 20 = 25`. Now 128 goroutines call `AllowRetry` at once:

- They serialise on the mutex. The first twenty-five each compute `permitted == 25`, find `retries < 25`, increment, and return `true`.
- The twenty-sixth computes the same 25, finds `retries == 25`, and returns `false` — as do the remaining 102. The counter is untouched on the deny path, so the budget cannot be pushed past its limit by sheer volume.
- Exactly 25 grants, 103 denials, deterministically. That is only true because the read of `retries`, the comparison against `permitted`, and the increment happen without a gap.

`TestBudgetGrowsWithTraffic` shows the other half. Thirty-two callers interleave `Request` and `AllowRetry` at a 50% ratio, so `permitted` climbs as they go — but the final `Retries()` can never exceed `total × 50 / 100`, whatever the interleaving. The budget tracks traffic without anyone recomputing or resetting it.

`TestBudgetRollUnderLoad` rolls the window twenty times while twenty-four callers decide. `Allowed() + Denied()` still equals the number of `AllowRetry` calls: a roll changes the *window*, never the running totals.

## Pitfalls

- **Computing `permitted` under the lock, then releasing it before consuming.** Every goroutine sees the same headroom and they all take it — the cap is exceeded by roughly the number of concurrent callers, which is worst exactly when the dependency is worst.
- **Two atomics instead of a mutex.** `requests.Load()` and `retries.Load()` are separate instants; the pair may never have been true together, so the decision is made on a state that never existed.
- **`b.requests * (b.ratio / 100)`.** Integer division makes `ratio/100` zero for anything under 100%, so the ratio term always contributes nothing and only the floor ever applies.
- **Incrementing `retries` before the check** and rolling it back on denial. The count is briefly over budget, and a concurrent caller reads it.
- **Storing `permitted` as a field updated by `Request`.** It works until `ratio` changes or a roll happens, and it duplicates state that is trivially derivable. Derive it.
- **Resetting `allowed`/`denied` inside `Roll`.** Those are the cumulative service metrics; the window counters are `requests` and `retries`.
- **Counting retries as requests.** A retry that earns further retry allowance re-creates the feedback loop the budget exists to break — only real calls may call `Request`.
