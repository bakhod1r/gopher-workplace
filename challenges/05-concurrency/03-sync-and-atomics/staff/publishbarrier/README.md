# Flag Snapshot Publisher

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

The config watcher rebuilds the feature-flag snapshot whenever the control plane pushes an update, and every request goroutine reads the newest one. Readers are on the hot path and take no lock; the publisher is a single goroutine. The snapshot itself is immutable once built — the only shared mutable state is the *pointer* to it, plus the flag that says whether anything has been published yet.

Under load the race detector fires on this type, and readers occasionally act on a snapshot whose flags do not belong to its generation.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [publishbarrier.go](publishbarrier.go) so that:

1. `Current` returns `nil, false` until the first `Publish`, then the newest snapshot.
2. A reader never observes a snapshot that does not match its own generation.
3. Readers stay lock-free — no mutex on the request path.
4. 100_000 publications with a reader per core are race-free under `-race`.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  no Publish yet
Output: nil, false
```

**Example 2:**

```
Input:  Publish(gen 1), Publish(gen 2)
Output: Current() = gen 2, true
```

**Example 3:**

```
Input:  Publish(gen 7) twice
Output: Current() = gen 7, true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Happens-before is not "wrote it first" | Two plain writes give a reader no ordering guarantee at all; the Go memory model only orders accesses paired by a synchronisation operation. |
| 2 | Publication needs one atomic word | `atomic.Pointer[T]` publishes the pointer *and* everything the writer wrote before storing it, in one release. |
| 3 | A flag is not a barrier | Guarding a plain pointer with a plain boolean adds a second race instead of ordering the first. |
| 4 | Race-detector-visible | This defect is reported directly by `-race`; the value assertion in the pressure test is the second line of defence. |

## Hint

Count the words a reader must inspect to answer "is there a snapshot, and what is it?" — then make that number one.

## Validate

```bash
make verify
```
