# Job Fan-In

**Level:** staff
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The batch runner starts a goroutine per job, adds up what they cost, and counts the malformed ones. It has run nightly for months. The night a producer starts emitting empty job names, the runner stops returning at all: no panic, no error, no CPU — the process simply sits there until the deploy timeout kills it.

The code in [jobfanin.go](jobfanin.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `RunJobs` so that:

1. The function always returns, whatever mix of valid and rejected jobs it is given.
2. A 50,000-job batch containing 50 malformed jobs completes with the exact total and reject count — the graded constraint, run under a bounded wait so a hang is a failure rather than a hung binary.
3. The counters stay race-free.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
RunJobs([]string{"a", "bb"}, cost) => 3, 0
```

**Example 2:**

```
RunJobs([]string{"", "ok"}, cost)  => 2, 1
```

**Example 3:**

```
RunJobs(nil, cost)                 => 0, 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Every `Add` needs exactly one `Done`** | `Wait` blocks until the counter reaches zero. One goroutine that returns without releasing its slot blocks it forever. |
| 2 | **`defer` is how you make that unconditional** | Registered first, it fires on every path out of the function: the early return, the late return, and the panic. |
| 3 | **A deadlock the runtime will not report** | Go only panics with `all goroutines are asleep` when *every* goroutine is blocked; in a real server there is always another one, so this hangs silently. |
| 4 | **Bounded waits in tests** | Asserting "it returns" needs a timeout channel, or the test itself hangs and reports nothing useful. |

## Hint

Follow each path out of the goroutine and count the `Done` calls on it.

## Validate

```bash
make verify
go test -race ./...
```
