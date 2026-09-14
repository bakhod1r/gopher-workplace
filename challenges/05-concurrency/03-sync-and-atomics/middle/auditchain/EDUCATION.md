# Tamper-Evident Audit Chain

## Intuition

There is a tempting instinct that says: the sequence number is an `atomic.Int64`, so handing it out is already thread-safe, and I can do it before taking the lock. That instinct is what this puzzle exists to break.

Atomicity of each individual operation buys you nothing when the *invariant* spans several of them. Here the invariant is "the entry with sequence number N is the Nth entry in the slice, and its hash is `linkHash` of entry N−1's hash". Three separate atomic steps can be interleaved into an order that satisfies none of it. The unit of mutual exclusion has to be the whole compound update.

The second idea is cheaper: never hand out your internal slice. `Entries` copies, and `Verify` is then free to do its hashing outside the lock, against a snapshot nobody else can move.

## Approach

1. `NewChain`: `&Chain{}` — the zero mutex, nil slice, zero head and zero counter are all correct.
2. `Append`: `Lock`/`defer Unlock`, then, in order: `c.head = linkHash(c.head, action)`; build `Entry{Seq: c.seq.Add(1), Action: action, Hash: c.head}`; `c.entries = append(c.entries, e)`; return `e`.
3. `Entries`: under the lock, `make` a slice of the right length and `copy` into it.
4. `Verify`: call `Entries()` for a snapshot, then walk it with a local `h uint64` starting at zero, checking `e.Seq == i+1` and `e.Hash == linkHash(h, e.Action)`.

## Solution

```go
func NewChain() *Chain {
	return &Chain{}
}

func (c *Chain) Append(action string) Entry {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.head = linkHash(c.head, action)
	e := Entry{Seq: c.seq.Add(1), Action: action, Hash: c.head}
	c.entries = append(c.entries, e)
	return e
}

func (c *Chain) Entries() []Entry {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]Entry, len(c.entries))
	copy(out, c.entries)
	return out
}

func (c *Chain) Verify() bool {
	entries := c.Entries()
	var h uint64
	for i, e := range entries {
		if e.Seq != int64(i+1) {
			return false
		}
		h = linkHash(h, e.Action)
		if e.Hash != h {
			return false
		}
	}
	return true
}
```

## Walkthrough

Eight handlers each append twenty-five entries:

- Every `Append` serialises on the mutex, so the head hash is folded exactly two hundred times, in the same order the entries land in the slice.
- Because `seq.Add(1)` happens *inside* that same critical section, the Nth entry in the slice always carries `Seq == N`. The test checks all two hundred sequence numbers are present exactly once — no gaps, no duplicates.
- `Verify` then replays the chain from zero and reproduces every hash, proving the ordering held.

Now imagine `seq.Add(1)` moved above `c.mu.Lock()`. Goroutine A takes seq 7, goroutine B takes seq 8, then B wins the lock and appends first. The slice holds `[…, Seq 8, Seq 7, …]`, `Verify` finds `e.Seq != i+1` at that position, and the audit trail is now formally indistinguishable from one that was edited. The counter was perfectly atomic and the result is still wrong.

`TestChainAppendsWhileVerifying` runs six auditors calling `Verify` while six writers append. Each `Verify` sees *some* prefix of the chain — the copy is taken atomically under the lock, so a snapshot is never half of one append.

## Pitfalls

- **Taking the sequence number outside the lock.** The single most common version of this bug, and the reason `Verify` checks sequence numbers at all.
- **`return c.entries`** from `Entries`. The caller gets the live backing array: they can mutate the trail, and any later `append` that grows the slice leaves them holding a stale copy. `TestChainEntriesIsACopy` catches it.
- **Computing the hash before taking the lock**, using a `c.head` read outside it — a data race on `head` *and* a chain that forks when two goroutines read the same previous head.
- **Holding the mutex across `Verify`'s hashing loop.** Correct but pathological: every handler in the service blocks while an auditor hashes the whole history. Snapshot, then compute.
- **Using an `RWMutex` and `RLock` in `Append`.** A read lock permits *other readers* to run concurrently; appends mutate, so they need exclusive access.
- **Assuming a zero `Hash` means "not set".** `linkHash` can legitimately produce any value; the check for validity is the recomputation, not a sentinel.
