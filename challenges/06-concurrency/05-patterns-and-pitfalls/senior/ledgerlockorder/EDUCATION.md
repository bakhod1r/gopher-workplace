# Ledger Transfer Lock Order

## Intuition

Deadlock requires a cycle: A waits for B while B waits for A. Locking in the direction of the transfer builds that cycle by construction — transfer `a→b` takes `a` then `b`, transfer `b→a` takes `b` then `a`, and if both get their first lock, neither can ever get its second.

The classical fix is not more locking or timeouts, it is a **total order**: every goroutine acquires locks in the same globally agreed sequence. Then the goroutine holding the lowest-ranked lock can always make progress, so no cycle can form.

## Approach

1. Sort the two account names before choosing which mutex to take first.
2. Lock the lower name first and the higher name second, regardless of which is the source and which is the destination.
3. Leave the posting and the unlock order alone — releasing in reverse acquisition order is already correct and, unlike acquisition, cannot deadlock.

## Solution

```go
// Package ledgerlockorder — Gopher Workplace challenge.
package ledgerlockorder

import "sync"

// Transfer moves money between two ledger accounts.
type Transfer struct {
	From  string
	To    string
	Cents int
}

// ApplyTransfers applies every transfer concurrently. Each account has its own
// mutex and a transfer holds both accounts' locks while it posts, so no other
// transfer can observe one leg of it.
//
// audit is called once the first of the two locks is held and before the second
// is taken. The returned map is the net movement per account.
//
// Examples:
//
//	ApplyTransfers(["a" "b"], [{a b 100}], audit)             => {a:-100 b:100}
//	ApplyTransfers(["a" "b"], [{a b 100} {b a 100}], audit)   => {a:0 b:0}
//	ApplyTransfers(["a" "b"], nil, audit)                     => {a:0 b:0}
func ApplyTransfers(accounts []string, transfers []Transfer, audit func(Transfer)) map[string]int {
	locks := make(map[string]*sync.Mutex, len(accounts))
	balances := make(map[string]int, len(accounts))
	for _, a := range accounts {
		locks[a] = &sync.Mutex{}
		balances[a] = 0
	}

	var post sync.Mutex
	var wg sync.WaitGroup
	for _, t := range transfers {
		wg.Add(1)
		go func(t Transfer) {
			defer wg.Done()

			lo, hi := t.From, t.To
			if lo > hi {
				lo, hi = hi, lo
			}
			first, second := locks[lo], locks[hi]

			first.Lock()
			audit(t)
			second.Lock()

			post.Lock()
			balances[t.From] -= t.Cents
			balances[t.To] += t.Cents
			post.Unlock()

			second.Unlock()
			first.Unlock()
		}(t)
	}
	wg.Wait()

	return balances
}
```

## Walkthrough

- Every table case moves money in one direction only, so no cycle is possible and both versions pass. That is the review trap.
- `TestApplyTransfersSurvivesOpposingPairs` posts `a→b` and `b→a` at the same time and uses the audit hook to hold each goroutine after its *first* lock until both have arrived. In the broken version both arrive — one holding `a`, one holding `b` — the gate opens, and each blocks forever on the other's lock. The bounded helper reports the deadlock instead of hanging.
- With the fix, both goroutines want `acct-a` first, so the second one blocks *before* reaching `audit`. Only one goroutine is ever inside the hook, the gate is never closed, and it simply waits out its 150 ms bound and proceeds. There is no cycle to form.
- `TestApplyTransfersHandlesManyOpposingTransfers` is the blunt version: 400 opposing transfers with no hook at all. It catches the same defect statistically, which is how this bug is usually *found* — and why it is so easily missed.

## Pitfalls

- Using `TryLock` with a retry loop: it removes the deadlock but adds livelock and unbounded latency; an ordering rule costs nothing at runtime.
- Ordering by something that is not stable — a map address, an insertion index — so two code paths disagree about the order.
- Taking a single global ledger lock instead: correct, and it serialises every unrelated transfer in the bank.
- Unlocking in acquisition order rather than reverse: harmless for correctness, but it hides the intent that the two locks are held as one region.
