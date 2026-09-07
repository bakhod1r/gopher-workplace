# Breaker Half-open

**Level:** staff
**Topic:** 06-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

After the cooldown the breaker has to find out whether the backend has recovered. That probe must be a *single* request: a backend that has just come back is the least able thing in the system to absorb a queue, and releasing the whole backlog into it restarts the outage — this time with the breaker's help.

While the probe is in flight, everybody else is still rejected. The probe's result decides: success closes the breaker, failure re-opens it for another cooldown.

The code in [breakerhalfopen.go](breakerhalfopen.go) compiles, opens on repeated failures and closes after a successful probe. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `admit` so that:

1. A closed breaker passes calls through, and an open one rejects them with `ErrOpen`.
2. After the cooldown, exactly one caller reaches the backend — the rest still get `ErrOpen`.
3. A successful probe closes the breaker for everybody.
4. A failed probe re-opens it for another cooldown.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
2 failures, then Do()             => ErrOpen
```

**Example 2:**

```
after the cooldown, 200 callers   => one probe, 199 rejections
```

**Example 3:**

```
probe succeeds                    => the breaker closes
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Half-open is a state, not an instant** | It lasts until the probe *reports back*, not until the cooldown elapses. |
| 2 | **One probe** | The recovering dependency is the one thing that cannot take a thundering herd. |
| 3 | **State transitions under one lock** | The admission decision and the flag that records it must be one atomic step. |
| 4 | **Reset on both outcomes** | Success closes, failure re-opens; either way the probe flag must be cleared. |

## Hint

The cooldown has passed and two hundred callers ask at the same moment. What does the elapsed-time check answer for each of them?

## Validate

```bash
make verify
go test -race ./...
```
