# Flag Snapshot Publisher

## Intuition

Program order is a promise the compiler and the CPU make to *one* goroutine. Another goroutine gets no such promise: without a synchronisation operation pairing the write with the read, "I set the pointer before I set the flag" means nothing. The fix is not to add a second flag but to make the pointer itself the synchronisation point.

## Approach

1. Collapse the two-word state (`snapshot` + `published`) into one `atomic.Pointer[Snapshot]`.
2. `Publish` becomes a single release store.
3. `Current` becomes a single acquire load; nil means "nothing published yet", so the boolean is derived, not stored.

## Solution

```go
type Publisher struct {
	// CHANGE CODE BELOW THIS LINE
	snapshot atomic.Pointer[Snapshot]
}

func (p *Publisher) Publish(s *Snapshot) {
	p.snapshot.Store(s)
}

func (p *Publisher) Current() (*Snapshot, bool) {
	s := p.snapshot.Load()
	if s == nil {
		return nil, false
	}
	return s, true
}

// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

In the buggy version a reader can see `published == true` while `snapshot` still holds the previous pointer — or, on the very first publication, nil — because nothing orders the two plain writes as seen from another core. Worse, both accesses are unsynchronised, so `-race` reports them outright. With a single `atomic.Pointer`, the store is a release: every write the publisher performed while building the snapshot is visible to any goroutine whose `Load` observes that pointer. One word carries both the value and the fact that it exists, and 100_000 republications across every core stay clean.

## Pitfalls

- Making `published` an `atomic.Bool` while leaving `snapshot` plain: the race on the pointer remains, and the two words can still disagree.
- Adding a mutex to `Current`: correct, and it puts a contended lock on the request path this design exists to avoid.
- `atomic.Value` instead of `atomic.Pointer[Snapshot]`: works, but it panics on inconsistently typed stores and costs an interface conversion per read.
- Mutating a snapshot after publishing it — the pointer is published safely, and the mutation is a fresh data race.
