# The Batch That Isn't Atomic

**Level:** staff  
**Topic:** 12-design-patterns-in-go — command

## Context

`Batch` was introduced so a transfer could be expressed as a list of ops applied as
one unit: debit one account, credit another, and never let anything see the money in
between. Each op takes the ledger lock, so the race detector is happy and no test
about a single op ever fails.

Reality disagrees. The reconciliation job — which does nothing but read `Total` in a
loop — reports money vanishing and reappearing thousands of times an hour. And a
batch rejected for insufficient funds turns out to have already moved everything up
to the op that failed.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[commandbatchbug.go](commandbatchbug.go). Find it and fix it.

`Batch` must be indivisible **and** all-or-nothing:

- no concurrent `Balance`, `Total` or `Snapshot` may observe a state between the
  first op and the last;
- if any op would drive an account negative, return an `*InsufficientFundsError`
  and leave the ledger completely unchanged;
- overdraft is judged against the balances the batch itself is building, so two
  debits of 60 against 100 must fail even though either alone would pass;
- an empty batch succeeds and changes nothing; an op on an unknown account creates
  it.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a=100 b=50 c=0
l.Batch(Op{"a", -40}, Op{"c", 40}, Op{"b", -90})   // the last op overdraws b

Want: error, a=100 b=50 c=0
Got:  error, a=60  b=50 c=40      // the first two ops stayed applied
```

**Example 2:**

```
6 goroutines transferring in a ring, one goroutine reading Total in a loop

Want: Total is always 4000000
Got:  Total moved 40347 times      // batches observed half-applied
```

**Example 3:**

```
a=100 b=0
l.Batch(Op{"a", -30}, Op{"b", 30})
Output: nil, a=70 b=30      // already correct in the uncontended case
```

## Difficulty dial

`TestBatchIsIndivisibleUnderConcurrency` is graded: 6 writers run 4,000 four-op
transfer rings each while a watcher reads `Total` in a tight loop. Every batch
conserves money, so the total is invariant — **zero** observed changes are allowed,
and the whole run must complete within a 20 s deadline, so throttling contention away
with sleeps does not pass. The buggy version fails within about 90 ms with tens of
thousands of violations.

The race detector is on (`go test -race`). It will not find this: there is no data
race here. Every access is properly locked; what is missing is that the batch is not
one critical section. Correctness under concurrency is a stronger requirement than
race-freedom.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Command pattern** | A batch of commands is one logical request; the lock must scope the request, not the step. |
| 2 | **Atomicity vs race-freedom** | Locking every op individually is race-free and still wrong — `-race` cannot see it. |
| 3 | **Critical section granularity** | Lock-per-iteration publishes every intermediate state to every reader. |
| 4 | **Validate then apply** | Nothing may become visible until every op is known to be legal; that is what makes rollback unnecessary. |
| 5 | **Invariants as tests** | "The total never changes" is checkable from outside and catches partial application directly. |
| 6 | **Read-your-own-writes** | Validation must see the batch's own pending deltas, or two debits each pass alone and overdraw together. |

## Hint

Count how many times the lock is taken for a four-op batch. Then ask what a reader
that arrives between op 1 and op 2 is entitled to see.

## Validate

```bash
make verify
```
