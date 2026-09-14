# Transfer Ledger

**Level:** senior
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Each ledger account carries its own mutex so unrelated transfers run in parallel. A transfer holds **both** locks for the duration, so no observer ever sees money in neither account. Payments between the same pair of accounts flow in both directions constantly — a merchant refund crosses a customer payment every second of the day.

The code in [transferledger.go](transferledger.go) compiles and moves money correctly. Run two transfers in opposite directions at once and the service stops answering. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Transfer` so that:

1. Both account locks are held while the balances move.
2. Concurrent transfers in opposite directions between the same pair never deadlock.
3. A short source leaves both balances untouched and returns false.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Transfer(a /*100*/, b /*0*/, 40)   => true, balances 60 and 40
```

**Example 2:**

```
Transfer(a /*30*/, b, 40)          => false, nothing moves
```

**Example 3:**

```
Transfer(a, b, 1) || Transfer(b, a, 1) concurrently   => both complete
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lock ordering** | Deadlock needs a cycle; a global order over the locks makes a cycle impossible. |
| 2 | **A stable key** | Order by something immutable and unique — the account ID here, or the pointer address. |
| 3 | **Hold-and-wait** | Each goroutine holds one lock and waits for the other; that is the whole failure. |
| 4 | **Bounded waits in tests** | The deadlock is asserted with a deadline, so the suite reports it instead of hanging. |

## Hint

Write down which lock each of the two concurrent calls takes first, and what each of them is then waiting for.

## Validate

```bash
make verify
go test -race ./...
```
