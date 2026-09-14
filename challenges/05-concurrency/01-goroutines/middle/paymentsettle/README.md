# Payment Settlement

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

At the end of the day the ledger settles every authorised charge with the processor. Settlement calls are independent network round trips, so they all go out at once — but the two numbers the finance team reads back, the cleared total and the declined count, are single scalars that hundreds of goroutines increment.

## Task

Implement the exported function(s) in [paymentsettle.go](paymentsettle.go) so that:

1. Settle each charge in its own goroutine, joined with a `sync.WaitGroup`.
2. Accumulate the cleared amount in an `atomic.Int64` — `total += n` from many goroutines is a data race.
3. Count declines in a second atomic counter; a declined charge contributes no amount.
4. Read both counters only after `wg.Wait()`.
5. Return `0, 0` for an empty charge list, and settle each charge exactly once.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  SettleCharges([]Charge{{"ch_1", 500}, {"ch_2", 250}}, settle)
Output: 750, 0
```

**Example 2:**

```
Input:  SettleCharges([]Charge{{"ch_1", 500}, {"ch_2", 0}}, settle)   // ch_2 declined
Output: 500, 1
```

**Example 3:**

```
Input:  SettleCharges(nil, settle)
Output: 0, 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync/atomic` counters** | `Add` is a single indivisible read-modify-write; `x += n` is three separate steps. |
| 2 | **Atomic vs mutex** | For a bare counter the atomic is both shorter and faster; a mutex is for multi-field invariants. |
| 3 | **`sync.WaitGroup`** | `Load` before `Wait` returns a partial total that changes between runs. |
| 4 | **Loop variable capture** | Pass the `Charge` value into the goroutine so each one settles its own charge. |

## Hint

`many_small_charges` runs 200 goroutines against one counter — exactly the case where a `+=` slips past a small test but fails under `-race`.

## Validate

```bash
make verify
```
