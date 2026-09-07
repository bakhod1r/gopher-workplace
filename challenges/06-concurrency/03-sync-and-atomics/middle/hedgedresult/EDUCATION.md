# Hedged Request Winner

## Intuition

A `Result` is three fields, which is far more than a machine word — so it cannot be published atomically by copying it around. But a *pointer* to a fully-built `Result` is exactly one word, and one word is what atomics operate on.

That is the pattern: build the value privately where nobody else can see it, then publish the pointer with a single atomic operation. Readers either see the old pointer or the new one, never a struct with the replica of one answer and the value of another. And because the publishing operation is `CompareAndSwap(nil, res)` rather than `Store`, it doubles as the election: it succeeds for exactly one caller and tells that caller it won.

## Approach

1. `NewRace`: `&Race{}` — an `atomic.Pointer` is nil-valued and ready to use.
2. `Offer`: return `false` immediately for an empty replica name.
3. `attempt := r.offers.Add(1)`; build `res := &Result{Replica: replica, Value: value, Attempt: attempt}` — fully populated before it is visible to anyone.
4. `if r.winner.CompareAndSwap(nil, res) { return true }`.
5. Otherwise `r.dropped.Add(1)` and return `false`.
6. `Winner`: `res := r.winner.Load()`; nil means undecided; otherwise return `*res` — the dereference copies.

## Solution

```go
func NewRace() *Race {
	return &Race{}
}

func (r *Race) Offer(replica, value string) bool {
	if replica == "" {
		return false
	}
	attempt := r.offers.Add(1)
	res := &Result{Replica: replica, Value: value, Attempt: attempt}
	if r.winner.CompareAndSwap(nil, res) {
		return true
	}
	r.dropped.Add(1)
	return false
}

func (r *Race) Winner() (Result, bool) {
	res := r.winner.Load()
	if res == nil {
		return Result{}, false
	}
	return *res, true
}
```

## Walkthrough

Sixty-four replicas answer at the same instant:

- All sixty-four allocate their own `Result` and fill it in. These allocations are private — no other goroutine has a pointer to them yet, so no synchronisation is needed to write the fields.
- All sixty-four then execute `CompareAndSwap(nil, res)`. The hardware serialises them on that one word: the first finds nil and installs its pointer; the other sixty-three compare against nil, find the installed pointer, and fail.
- Exactly one `true`, `Dropped() == 63`, and the winner's `Replica` and `Value` match each other — the test cross-checks that pairing, because a torn publication would show `replica-7` next to `value-19`.

`TestRaceReadersSeeAConsistentWinner` makes the tearing check explicit: thirty-two readers poll `Winner()` while offers land, and each verifies that the value corresponds to the replica. With `atomic.Pointer` this can never fail. With two separate `atomic.String`-ish fields, or a plain struct field, it would fail routinely.

Note also what `Winner` returns: `*res`, a copy. `TestRaceWinnerIsACopy` mutates the returned struct and then re-reads — the published result is untouched. Returning the `*Result` itself would hand every caller a pointer into shared, published state.

## Pitfalls

- **`if !r.Decided() { r.winner.Store(res) }`.** Check-then-act across two atomic operations: several replicas pass the check and the last `Store` wins, so `Offer` reports multiple winners and the installed answer is not the first one.
- **Mutating the `Result` after the CAS succeeds.** Once published, other goroutines may be reading it; any write is a race. Build it fully first, then publish.
- **A plain `*Result` field guarded by nothing.** Pointer writes are not atomic in the memory model, and `-race` reports it.
- **Storing the struct in an `atomic.Value` and changing its shape later.** `atomic.Value` panics on inconsistently-typed stores; `atomic.Pointer[Result]` is type-safe at compile time and is the better default in modern Go.
- **Returning the pointer from `Winner`.** Callers can then mutate the published result under each other's feet.
- **Counting `offers` after the CAS.** The winner's `Attempt` number then does not correspond to its position, and a reader can observe a winner whose offer was never counted.
- **Using a mutex.** It would be correct, but this is a single-word write-once publication — the case CAS was designed for, on the hottest path of a latency optimisation.
