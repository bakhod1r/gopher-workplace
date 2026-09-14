# Ledger Entry Stream

## Intuition

Everybody learns that a channel send happens-before the corresponding receive. The trap is in what that guarantee actually covers: *the transferred value*, and every write the sender made **before** the send. It says nothing at all about what the sender does afterwards.

Reusing one `*Entry` puts the sender's next write in exactly that unprotected region. The receiver holds a pointer to memory the sender is still writing to, and the memory model gives it no ordering whatsoever — this is a genuine data race, not a "probably fine in practice". The value is also simply wrong: with one object shared by every message, a receiver that keeps the pointers ends up with a slice of N identical entries, all showing the last line.

A channel is a message queue, not shared memory. The discipline that makes it safe is **ownership transfer**: once a value has been sent, the sender must behave as though it no longer exists.

## Approach

1. Move the allocation inside the loop, so each iteration constructs a value nobody else can reach.
2. Fill it in completely and send it. From that moment the sender holds no usable reference to it.
3. Keep the loop otherwise intact — one send per entry, `close` once at the end.
4. One `Entry` per message is the correct cost: it escapes to the heap because it is published to another goroutine, and the allocation budget accounts for it.

## Solution

```go
// Package ledgerstream — Gopher Workplace challenge.
package ledgerstream

// Entry is one posted ledger line handed to the settlement writer.
type Entry struct {
	Account string
	Amount  int64
	Seq     int64
}

// StreamEntries builds n ledger entries with build and streams them to out,
// closing it when the last one has been sent. Sequence numbers start at 1.
// The receiver owns every entry it takes: it may hold the pointer for as long
// as it likes, and the value it reads must be the value that was sent.
//
// Examples:
//
//	StreamEntries(out, 3, build) => out receives entries with Seq 1, 2, 3
//	StreamEntries(out, 0, build) => out is closed immediately
func StreamEntries(out chan<- *Entry, n int, build func(i int) (string, int64)) {
	for i := 0; i < n; i++ {
		account, amount := build(i)
		e := &Entry{
			Account: account,
			Amount:  amount,
			Seq:     int64(i + 1),
		}
		out <- e
	}
	close(out)
}

// CollectEntries drains ch until it is closed and returns everything it saw,
// in arrival order.
func CollectEntries(ch <-chan *Entry) []*Entry {
	out := make([]*Entry, 0, 64)
	for e := range ch {
		out = append(out, e)
	}
	return out
}
```

## Walkthrough

- `TestEntriesAreDistinct` states the contract with no timing involved at all: 256 entries are collected and every pointer must be unique. The buggy version returns 256 copies of the same pointer, so the very first duplicate check fails, deterministically, with or without `-race`.
- `TestConcurrentReaderSeesSentValues` reads the fields as the entries arrive. Under the buggy version the receiver is reading `e.Seq` while the producer's next iteration writes it — the detector reports a write/read race on the same address, and the values are wrong besides.
- `TestScaleAndGoroutineCeiling` moves 100,000 entries through a 256-slot buffer, sampling `runtime.NumGoroutine()` as it goes. One producer, one consumer: the peak must stay within four of the baseline, which rules out "fixing" the aliasing by spawning a goroutine per entry to send a private copy.
- `TestAllocationBudget` grades the other direction with `testing.AllocsPerRun`: the fix must not copy the whole batch or build per-message closures. One `Entry` and one account string per line is what fits.

## Pitfalls

- **Believing the send makes the pointee safe.** It orders the writes that came *before* it. The next iteration's writes are after, and are unsynchronised.
- **Sending by value (`chan Entry`) as the fix.** It would work, but the signature is fixed — and at staff level the interesting point is that a value channel copies while a pointer channel shares.
- **Reusing the object "only when the channel is buffered".** A buffer makes the race *more* likely, not less: the sender runs further ahead while the receiver holds older pointers.
- **Adding a mutex around the shared `Entry`.** It removes the race report and keeps the bug: every receiver still ends up looking at the same, latest entry.
- **`sync.Pool` for the entries.** A pooled object handed to a receiver that keeps it is the same aliasing bug wearing a costume; pooling only works when the consumer returns it.
- **Deep-copying in the receiver.** That fixes it at the wrong end — the producer is the one violating ownership, and the copy costs an extra allocation per message.
