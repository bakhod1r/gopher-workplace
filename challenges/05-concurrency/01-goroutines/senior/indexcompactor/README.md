# Index Compactor

**Level:** senior
**Topic:** 05-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The index compactor rewrites every segment of a search index in parallel. A corrupt segment panics the decoder — and one corrupt segment must not lose the whole compaction.

The code in [indexcompactor.go](indexcompactor.go) compiles, reads plausibly, and is wrong: one malformed segment takes the whole process down. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `CompactSegments` so that:

1. One goroutine per segment, one error slot each, in input order.
2. A panic inside the work function is converted into that segment's error; the other segment still complete.
3. The error message must say the work panicked.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
CompactSegments([]string{"a", "b"}, ok)      => [<nil> <nil>]
```

**Example 2:**

```
CompactSegments([]string{"bad"}, f)          => [errFailed]
```

**Example 3:**

```
CompactSegments([]string{"boom"}, panicking) => [error containing "panicked"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Panic in a goroutine** | An unrecovered panic anywhere kills the whole process — the parent's `recover` cannot see it. |
| 2 | **`recover` in a deferred function** | `recover` only works when called directly from a deferred function in the panicking goroutine. |
| 3 | **Order of `defer`** | The recovering `defer` and `wg.Done` both run; both must be registered before the risky call. |
| 4 | **Turning a panic into an error** | `fmt.Errorf("...: %v", r)` keeps the incident in the result instead of in a crash. |

## Hint

Which goroutine does `recover` have to run on to catch a given panic?

## Validate

```bash
make verify
go test -race ./...
```
