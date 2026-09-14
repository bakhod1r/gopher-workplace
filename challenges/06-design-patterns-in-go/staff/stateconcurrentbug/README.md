# The Machine Two Goroutines Drove at Once

**Level:** staff  
**Topic:** 12-design-patterns-in-go — state

## Context

The machine started life inside one request handler and is now shared: several
handlers fire events into it while a metrics goroutine polls `State` and
`Transitions`. The reader side was made safe when the mutex was added; the writer
side was left alone because "it's just two assignments". The transition counter now
drifts below the number of accepted events, and `go test -race` lights up.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[stateconcurrentbug.go](stateconcurrentbug.go). Find it and fix it.

A successful `Fire` must be **one atomic step**: the lookup, the move and the counter
increment, so no two goroutines can pick their next state from the same current
state. `State` and `Transitions` already take the mutex; do not weaken them, and do
not change the struct's fields.

The graded test runs 16 goroutines firing 500 always-legal events each, under the
race detector (`make test` runs `go test -race`). It requires exactly 8000
transitions and a clean detector run.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
16 goroutines x 500 legal fires on a 4-state ring

Want: Transitions() == 8000, State() == "a", no race reports
Got:  Transitions() == 4085 — 3915 updates lost — plus DATA RACE on state and moves
```

**Example 2:**

```
two goroutines fire "go" from state "a" at the same time (a -go-> b -go-> c)

Want: the machine ends in "c"
Got:  both read "a", both write "b"; one transition vanished
```

**Example 3:**

```
m.Fire("stop") from "a"
Output: error wrapping ErrInvalidTransition, Transitions() unchanged      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **State pattern under concurrency** | A transition is a read-modify-write of the state; sharing the machine makes it a critical section. |
| 2 | **Half-locked types** | Guarding the readers and not the writers protects nothing — a race needs only one unsynchronised side. |
| 3 | **Atomicity vs visibility** | Making each field atomic would remove the race but not the lost transition: lookup and move must be one step. |
| 4 | **The race detector** | `-race` reports the unsynchronised pair with both stacks; it finds the bug even when the count happens to come out right. |
| 5 | **Lost updates** | `m.moves++` from N goroutines is three operations, and interleavings drop most of them. |
| 6 | **`defer` in a hot path** | `defer mu.Unlock()` right after `Lock` keeps every return path — including the error one — correct. |

## Hint

Look at which methods take `m.mu` and which do not, and ask what the mutex is
protecting if the only code that *writes* the fields never acquires it.

## Validate

```bash
make verify
```
