# One Question, Not a Thousand

**Level:** staff  
**Topic:** 06-design-patterns-in-go — fail fast

## Context

The breaker opens correctly, waits out its cooldown correctly, and then undoes
all of it: the instant the cooldown expires, the entire backlog is released at a
service that has one worker back and a cold cache. The upstream falls over, the
breaker trips again, and the cycle repeats every cooldown — a flap that looks,
from the graphs, like an upstream that cannot stay up.

Half-open is supposed to ask one question. It is asking a thousand.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[failfasthalfopenbug.go](failfasthalfopenbug.go). Find it and fix it.

Required behaviour of `Call`:

- closed: admitted; open: refused with `ErrOpen`, `fn` not called;
- half-open: **exactly one** call is admitted as the probe. The slot is claimed
  *before* `fn` runs and released when it returns; everybody else gets `ErrOpen`
  meanwhile, and `Probing()` reports the in-flight probe;
- a successful probe closes the breaker and normal traffic resumes;
- a failed probe reopens it and restarts the cooldown;
- each new cooldown window allows exactly one fresh probe.

The graded tests release 1000 simultaneous callers into a half-open breaker and
run five cooldown windows with 50 callers each.

Adjusting the import list is allowed; nothing else outside the markers.

## Examples

**Example 1:**

```
open breaker, cooldown just elapsed, 1000 concurrent callers
Output: 1 upstream call; 999 × ErrOpen
```

**Example 2:**

```
while the probe is in flight: b.Probing(); b.Call(ok)
Output: true; ErrOpen
```

**Example 3:**

```
five cooldown windows, 50 callers each
Output: 5 upstream calls
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Half-open as admission control** | The state is not "we are open again", it is "one request may test the water". |
| 2 | **Claim before you act** | The slot must be taken under the lock *before* `fn` runs; deciding admission from state alone lets everyone in at once. |
| 3 | **Thundering herd** | Backpressure released all at once is a load spike aimed at the least healthy moment of a recovering service. |
| 4 | **Releasing the slot** | Every outcome — success, failure, panic — has to free the probe, or the breaker locks itself out forever. |
| 5 | **State plus in-flight bookkeeping** | Three states are not enough; "half-open, probe running" is a distinct condition and needs its own field. |
| 6 | **Never hold the lock across `fn`** | The probe is a real network call. The breaker's mutex must be released for its duration. |
| 7 | **Concurrency-shaped tests** | Sequential tests pass against this bug. Only a burst of simultaneous callers exposes it. |

## Hint

`Probing` reads a field. Find where it is set to true.

## Validate

```bash
make verify
```
