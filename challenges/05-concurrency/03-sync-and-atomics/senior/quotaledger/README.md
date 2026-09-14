# Quota Ledger

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The API gateway books quota on every request. Rejections are not an exceptional path — a tenant sitting at its ceiling is refused thousands of times an hour, and each refusal must leave the ledger working for everybody else.

The code in [quotaledger.go](quotaledger.go) compiles and books quota correctly right up to the first rejection, after which the gateway stops answering entirely. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Reserve` so that:

1. A reservation within the limit is booked and returns true.
2. A reservation over the limit books nothing and returns false.
3. Every path out of `Reserve` releases the mutex.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewLedger(100).Reserve("acme", 30)   => true
```

**Example 2:**

```
NewLedger(10).Reserve("acme", 30)    => false
```

**Example 3:**

```
l.Reserve("acme", 30) /*rejected*/; l.Reserve("globex", 5)   => false, then true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The rejection path is a hot path** | "Error" branches are ordinary traffic; they need the same care as the happy path. |
| 2 | **`defer mu.Unlock()`** | Registered once, correct for every future `return` somebody adds. |
| 3 | **Who pays for the leak** | The goroutine that leaked the lock succeeded; the next tenant's request hangs. |
| 4 | **Bounded waits in tests** | Each call runs in a goroutine with a deadline, so a deadlock is reported, not hung. |

## Hint

Follow the `false` return out of the function and note what it is still holding.

## Validate

```bash
make verify
go test -race ./...
```
