# Ingest Queue

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Ingest listeners hand payloads to the parser pool through a small in-process queue. Consumers park on a condition variable while it is empty, which is the normal state between traffic bursts.

The code in [ingestqueue.go](ingestqueue.go) compiles and drains a pre-filled queue correctly. The first consumer that arrives before a producer takes the process down. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Pop` so that:

1. A consumer that finds the queue empty parks and is woken by the next `Push`.
2. `Cond.Wait` is called while the caller holds the condition's lock.
3. Payloads come out in FIFO order and nothing is dropped.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
q.Push("a"); q.Push("b"); q.Pop(); q.Pop()   => "a", then "b"
```

**Example 2:**

```
consumer parks on empty queue; q.Push("late")   => consumer returns "late"
```

**Example 3:**

```
q.Push("a"); q.Pop(); q.Len()   => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Cond.Wait` unlocks for you** | It atomically releases `L`, parks, and re-acquires `L` before returning. |
| 2 | **The atomic release** | Unlocking yourself first opens a window where the wake-up can be lost — and then `Wait` unlocks an unlocked mutex. |
| 3 | **`fatal error: sync: unlock of unlocked mutex`** | Unrecoverable; the process dies rather than misbehaving quietly. |
| 4 | **The canonical shape** | `Lock`; `for !cond { Wait() }`; use state; `Unlock`. Nothing between. |

## Hint

Read the documentation of `sync.Cond.Wait` and ask what it does to `L` on the way in.

## Validate

```bash
make verify
go test -race ./...
```
