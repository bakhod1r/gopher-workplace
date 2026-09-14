# The Merge That Leaks a Goroutine per Request

**Level:** staff  
**Topic:** 06-design-patterns-in-go — iterator

## Context

A feed service merges two ascending streams — a live tail and a backfill — into
one `iter.Seq[int]`. Merging has to compare the head of both inputs at once, and a
`range` loop can only drive one sequence at a time, so `Merge` uses `iter.Pull`:
each input runs in a goroutine that parks between values and resumes when `next`
is called.

The output is correct. The process is not: goroutine counts climb all day and only
fall on restart. The stacks all look the same — a sequence parked inside `yield`,
waiting for a `next` call that will never come, held by a request that finished
hours ago.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[iterpullclosebug.go](iterpullclosebug.go). Find it and fix it.

Required behaviour:

- `Merge` yields the ascending merge of both inputs, handles empty and endless
  inputs, and stays restartable;
- every path out of `Merge` — running the inputs dry, the consumer breaking after
  one value, a panic unwinding through it — leaves **no** goroutine behind;
- 500 merges of two endless sources, each stopped after one value, end with the
  goroutine count where they started.

The graded test is a dial: it samples `runtime.NumGoroutine` before and after 500
stopped merges. A second test drives one input to exhaustion so that only the
*other* pull can leak — a fix that stops just one of them still fails.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
500 × { for v := range Merge(Counter(0,2), Counter(1,2)) { break } }

Want: goroutines 3 -> 3
Got:  goroutines 3 -> 503
```

**Example 2:**

```
500 × { for v := range Merge(Of(), Counter(1,2)) { break } }   // left side finishes on its own

Want: goroutines unchanged
Got:  goroutines +500 — the leak is on the right-hand pull
```

**Example 3:**

```
Merge(Of(1, 4, 5), Of(2, 3, 6))
Output: 1, 2, 3, 4, 5, 6      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`iter.Pull`** | It converts a push sequence into `next`/`stop`, and it returns **two** functions for a reason. |
| 2 | **The coroutine behind a pull** | The sequence runs on its own goroutine, parked inside `yield` between values; nothing reclaims it on its own. |
| 3 | **`stop` is mandatory, not optional** | A pull whose sequence never finished stays alive until `stop` runs — the goroutine is unreachable but not garbage. |
| 4 | **`defer` for every resource** | Two pulls need two defers. The second one is the easy one to forget, and the compiler cannot say so. |
| 5 | **Early termination as the leak trigger** | Draining both inputs hides the bug; a consumer that `break`s is what leaves a sequence parked forever. |
| 6 | **Measuring goroutine leaks** | Sample `runtime.NumGoroutine` around N repetitions and let the count settle — one leak is noise, 500 is a diagnosis. |

## Hint

Count the `iter.Pull` calls in the function. Now count the `defer`s.

## Validate

```bash
make verify
```
