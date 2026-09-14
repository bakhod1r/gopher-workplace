# Cond Queue

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

Workers queue at the booth for tickets. Tickets arrive in uneven bursts — a batch job finishes and returns several at once — so a release wakes everybody who is waiting, and far more workers wait than there are tickets.

The invariant is simple and absolute: a worker returns from `Take` only when it actually holds a ticket, and the booth never hands out tickets it does not have.

The code in [condqueue.go](condqueue.go) compiles, locks correctly and works whenever tickets are plentiful. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Take` so that:

1. Released tickets are handed out one per worker.
2. Releasing one ticket to 64 waiting workers lets exactly one of them proceed.
3. The booth never goes overdrawn.
4. Once every ticket is released, every worker is served and none is left parked.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
b.Release(3); three Take() calls   => Taken() == 3, not overdrawn
```

**Example 2:**

```
64 workers waiting; b.Release(1)   => exactly one returns from Take
```

**Example 3:**

```
200 workers, tickets released in bursts of 1..9  => all served, none overdrawn
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Wait` gives up the lock** | While parked, anything may change; the state you checked before is gone. |
| 2 | **Waking is not owning** | `Broadcast` wakes every waiter — being awake says nothing about the condition. |
| 3 | **`for` around `Wait`** | Re-check after every wake; the loop is part of the API contract, not defensive style. |
| 4 | **Signal vs Broadcast** | `Signal` wakes one waiter and is not a substitute for re-checking either. |

## Hint

Sixty-four workers are parked. `Release(1)` broadcasts. How many of them come back holding a ticket, and how many merely come back?

## Validate

```bash
make verify
go test -race ./...
```
