# CAS Ledger

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Prepaid credit is spent by every request handler in the process at once. The balance is an atomic because it is read on every request, and one invariant has to hold no matter how the handlers interleave: a debit either takes the full amount or takes nothing, and the balance never goes negative.

Overspending here is not a rounding error — it is credit the company gave away and cannot bill for.

The code in [casledger.go](casledger.go) compiles, uses atomics throughout and is race-free by the detector's definition. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Debit` so that:

1. A debit the balance can cover succeeds and subtracts exactly that amount.
2. A debit the balance cannot cover fails and changes nothing.
3. Against 20_000 credits, exactly 20_000 concurrent debits of 1 succeed and the balance ends at 0.
4. With mixed amounts, `spent + balance` always equals the starting credit.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
NewWallet(10).Debit(4)  => true, balance 6
```

**Example 2:**

```
NewWallet(3).Debit(4)   => false, balance 3
```

**Example 3:**

```
64_000 concurrent Debit(1) against 20_000 credits  => exactly 20_000 succeed
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Atomic ≠ atomic sequence** | `Load` and `Store` are each indivisible; the pair is not. |
| 2 | **`CompareAndSwap`** | "Write this only if the value is still what I read" — the primitive that makes a decision durable. |
| 3 | **The retry loop** | A failed CAS means somebody else moved first; re-read and re-decide, do not force the write. |
| 4 | **Race-free is not correct** | The detector sees no race here; the invariant still breaks. |

## Hint

Two handlers both `Load` a balance of 1 and both decide they can afford it. What does each of them write next?

## Validate

```bash
make verify
go test -race ./...
```
