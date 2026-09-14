# Ledger Entry Stream

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The settlement writer consumes posted ledger lines from the posting service over a channel. Throughput matters — a hundred thousand lines a batch — so the producer was tuned to stop allocating a fresh `Entry` for every line and reuse one instead.

It reads like a sound optimisation. The struct is filled in completely before every send, and the send is a synchronisation point, so the receiver cannot possibly see a half-written entry. Both of those statements are true, and the code is still wrong.

The code in [ledgerstream.go](ledgerstream.go) compiles and looks right. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `StreamEntries` so that:

1. Every entry the receiver takes keeps the value it was sent, for as long as the receiver holds it.
2. No two entries handed to the receiver are the same object.
3. 100,000 entries stream through a 256-slot buffer with **no goroutine spawned per entry** (`runtime.NumGoroutine()` must stay within a small constant of the baseline).
4. The hot path stays within **2 allocations per message** (`testing.AllocsPerRun`).
5. The run is clean under `-race`.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
StreamEntries(out, 3, build) => out receives entries with Seq 1, 2, 3
```

**Example 2:**

```
es := CollectEntries(ch); es[0] != es[1]   => true, always
```

**Example 3:**

```
StreamEntries(out, 0, build) => out is closed immediately
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What a channel actually transfers** | A channel copies the *value* you send. Send a pointer and it copies the pointer — the pointee stays shared. |
| 2 | **Happens-before is per message** | The send/receive pair orders that one hand-off. It says nothing about writes you perform *after* the send. |
| 3 | **Ownership transfer** | The safe discipline is that the sender never touches a value again once it has been sent. |
| 4 | **Escape analysis** | An `Entry` sent on a channel escapes to the heap; one allocation per message is the correct, unavoidable cost here. |
| 5 | **Bounded goroutines** | Streaming is one producer and a buffer, never a goroutine per item. |

## Hint

The send establishes happens-before for the *pointer*, not for the memory it points at. Ask what the sender does to that memory on the next loop iteration, while the receiver is still holding the pointer it was given.

## Validate

```bash
make verify
go test -race ./...
```
