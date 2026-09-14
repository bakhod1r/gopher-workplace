# In-flight Leak

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The tracker rejects a request whose id is already being processed: the mobile client retries aggressively, and processing the same payment twice is not a performance problem.

The map holds only the requests that are *currently* in flight. This process is long-lived and handles millions of requests a day, so an id that is never removed is a permanent leak — memory that only grows, and an id that can never be legitimately used again.

The code in [inflightleak.go](inflightleak.go) compiles and rejects genuine duplicates correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Do` so that:

1. A concurrent duplicate is rejected with `ErrDuplicate`.
2. Sequential requests with the same id all succeed.
3. A request that returns an error leaves nothing in the map, and its id is retryable.
4. A request that panics leaves nothing in the map either.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Do("r1", ok); Do("r1", ok)   => both succeed
```

**Example 2:**

```
Do("r1", fails)              => the error is returned, InFlight() == 0
```

**Example 3:**

```
Do("r1") while "r1" runs     => ErrDuplicate
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every exit must release** | The error path is an exit, and so is a panic. |
| 2 | **`defer` for cleanup** | Registered once, runs on every return — that is what makes it correct. |
| 3 | **State outliving its subject** | An entry for a finished request is both a leak and a wrong answer. |
| 4 | **Leaks that also break behaviour** | The id becomes permanently unusable, which the customer feels long before the OOM. |

## Hint

Follow a request whose processing returns an error. Which line does it never reach?

## Validate

```bash
make verify
go test -race ./...
```
