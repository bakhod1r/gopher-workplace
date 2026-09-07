# Session Stats

## Intuition

`sync.Map` makes each operation safe. It does not make a *sequence* of operations atomic, and "load the entry, copy its events, append one, store a new entry" is a read-modify-write spread over two map operations.

Two goroutines both read a session holding seven events. Both build an eight-event replacement. Both store it. One event is gone — and the race detector has nothing to report, because both goroutines used the concurrency-safe API correctly. This is a logic race, not a data race, and only a conservation assertion catches it.

The idiomatic shape is to make the map slot immutable and the value mutable: install a `*entry` exactly once with `LoadOrStore`, then append under that entry's own mutex. The map is written once per session; every subsequent event touches only the entry.

## Approach

1. `v, _ := s.m.LoadOrStore(session, &entry{})` — installs a fresh entry only when the session is new, and hands back whichever entry won the race.
2. Lock that entry's mutex.
3. Append the event and unlock.
4. Readers take the same per-entry lock, so the slice is never read while it is being appended to.

## Solution

```go
func (s *Stats) Record(session, event string) {
	v, _ := s.m.LoadOrStore(session, &entry{})
	e := v.(*entry)
	e.mu.Lock()
	e.events = append(e.events, event)
	e.mu.Unlock()
}
```

## Walkthrough

- All the sequential cases pass with the bug: with one goroutine, there is no window between the `Load` and the `Store`.
- `TestConcurrentRecordsAreNotLost` runs 32 goroutines × 256 events across 4 sessions. The buggy version reports a total far below 8192 and the message states how many events were lost.
- `Total` and `Count` take each entry's lock, so the assertions themselves are race-free and the fix is measured, not guessed.
- After the fix, both the grand total and every per-session count are exact.

## Pitfalls

- Reaching for `sync.Map` because "the map is shared" and then doing read-modify-write on its values — the single most common misuse of the type.
- Storing a `[]string` value directly: a slice is a header, and replacing it wholesale is exactly the lossy pattern above.
- Using `CompareAndSwap` on the map in a retry loop — correct, but far more code than a pointer plus a small lock.
- Guarding the whole `Stats` with one mutex: correct, and it discards the per-session parallelism that motivated `sync.Map` here.
