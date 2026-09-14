# Feature Gate Resolution

## Intuition

`sync.Once` does not remember anything globally — it remembers whether *that particular Once value* has run. Declaring one inside the function makes a brand-new, never-run Once on every call, so `Do` runs its function every single time. The API reads as "run once" and the value says "first time here".

## Approach

1. Note the `resolve sync.Once` field on the struct — the state belongs to the gate.
2. Note that `Enabled` declares a local `Once` instead.
3. Call `g.resolve.Do(...)`.

## Solution

```go
func (g *Gate) Enabled(resolve func() bool) bool {
	// CHANGE CODE BELOW THIS LINE
	g.resolve.Do(func() {
		g.enabled = resolve()
	})
	// CHANGE CODE ABOVE THIS LINE

	return g.enabled
}
```

## Walkthrough

With the local `Once`, every call resolves the flag: the service is hit once per request, and worse, every caller writes `g.enabled` while every other caller reads it — an unsynchronised write/read pair that `-race` reports immediately. Using the struct's `Once`, the first caller runs the resolver while all others block inside `Do`; when it returns, `Do` establishes a happens-before edge from that write to every subsequent `Do` return, so the plain `return g.enabled` on the next line is correctly ordered. Under 100_000 concurrent calls the resolver runs exactly once.

## Pitfalls

- Copying the `Gate` after first use: the `Once` state travels with the copy, and `go vet`'s copylocks check exists for exactly this.
- Replacing `Once` with a plain `bool` and a mutex, then reading the bool outside the lock — that is the same race in a new costume.
- Assuming `Do` re-runs when the function panics: it does not; the Once is spent, and the value stays zero.
- Passing a different resolver later and expecting it to take effect; the contract caches the first answer for the gate's lifetime.
