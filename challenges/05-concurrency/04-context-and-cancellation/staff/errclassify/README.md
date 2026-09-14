# Error Classify

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

The retry layer decides what to do with a failed call by classifying its error: a timeout is retried with backoff, a client cancellation is dropped silently, anything else is surfaced. Both mistakes are expensive — retrying a cancelled request is load nobody asked for, and a timeout misread as a cancellation is an outage that never pages anyone.

By the time an error arrives, every layer below has wrapped it: `"shard 7: query users: %w"`. The fan-out layer may even join several shard errors into one.

The code in [errclassify.go](errclassify.go) compiles and classifies bare errors correctly. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Classify` so that:

1. `nil` is `KindNone`, and unrelated errors are `KindOther`.
2. A wrapped `context.DeadlineExceeded` is still `KindTimeout`, at any depth.
3. A wrapped `context.Canceled` is still `KindCanceled`, including inside `errors.Join`.
4. A cancellation reported alongside a backend error is classified as a cancellation.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Classify(ctx.Err()) for a deadline                  => KindTimeout
```

**Example 2:**

```
Classify(fmt.Errorf("shard 7: %w", ctx.Err()))      => same kind as the cause
```

**Example 3:**

```
Classify(errors.Join(ErrBackend, deadlineErr))      => KindTimeout
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`errors.Is` vs `==`** | `==` compares the outermost error; `Is` walks the whole chain. |
| 2 | **Wrapping is the norm** | `%w` at every layer is how the message gets useful — and how `==` stops matching. |
| 3 | **`errors.Join`** | Produces a *tree*; `Is` handles it, a switch cannot. |
| 4 | **Classification drives behaviour** | Retry, drop, or page — the wrong branch is a real incident either way. |

## Hint

`fmt.Errorf("shard 7: %w", context.Canceled)` — what is the dynamic type of the value the `switch` compares?

## Validate

```bash
make verify
go test -race ./...
```
