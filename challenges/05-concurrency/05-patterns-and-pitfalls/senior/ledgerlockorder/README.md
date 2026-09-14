# Ledger Transfer Lock Order

**Level:** senior
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The ledger posts transfers concurrently. Each account carries its own mutex, and a transfer holds both accounts' locks while it posts so that no reader can observe the debit without the credit.

The code in [ledgerlockorder.go](ledgerlockorder.go) compiles and passes every single-direction test — and wedges in production the first time two transfers between the same two accounts run in opposite directions. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ApplyTransfers` so that:

1. Two transfers over the same pair of accounts, in opposite directions, can never deadlock.
2. Both accounts' locks are still held while the transfer posts.
3. The returned map is the net movement per account.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ApplyTransfers(["a" "b"], [{a b 100}], audit) => {a:-100 b:100}
```

**Example 2:**

```
ApplyTransfers(["a" "b"], [{a b 100} {b a 100}], audit) => {a:0 b:0}
```

**Example 3:**

```
ApplyTransfers(["a" "b"], nil, audit) => {a:0 b:0}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Lock ordering** | Deadlock needs a cycle in the wait-for graph; a global order over locks makes a cycle impossible. |
| 2 | **Canonical ordering key** | Any total order works — account ID here — as long as *every* code path uses the same one. |
| 3 | **Direction is not order** | Locking "source then destination" is an order that depends on the operation, which is exactly how cycles form. |
| 4 | **Reproducing deadlocks** | A hook that pins both parties between their first and second acquisition turns a rare race into a certainty. |

## Hint

Two goroutines each hold what the other wants. What property of the acquisition sequence, shared by both, would make that impossible?

## Validate

```bash
make verify
go test -race ./...
```
