# Resumable Export Stream

**Level:** staff
**Topic:** 05-concurrency → 02-channels
**Mode:** debugging — one planted defect

## Context

The export streamer pushes chunks to a consumer and retries the whole export when the upstream connection resets — which it does routinely. The consumer sees the chunks of every attempt and deduplicates by offset; it stops when the channel closes.

That makes the channel's lifetime longer than any single attempt. The channel belongs to the *whole operation*, not to one try, and closing it is a one-way, once-only act: a second close panics, and so does any send that follows it. A retry loop is exactly the shape where "close when this part is done" quietly becomes "close several times".

The code in [streamretry.go](streamretry.go) compiles, retries the right number of times, and returns the right error. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Stream` so that:

1. `out` is closed **exactly once**, when the whole operation is finished — success or failure.
2. A retried attempt can still send chunks; no send ever lands on a closed channel.
3. `produce` runs until it succeeds or `attempts` are exhausted; `ErrExhausted` is returned only if every attempt failed.
4. 100,000 chunks stream across a retry with a **bounded goroutine count** (`runtime.NumGoroutine()`).
5. Retrying allocates **nothing per chunk** (`testing.AllocsPerRun`).

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
produce succeeds first time => its chunks, then out closes, nil error
```

**Example 2:**

```
produce fails once then succeeds => both attempts' chunks, then out closes, nil error
```

**Example 3:**

```
every attempt fails => out closes and ErrExhausted is returned
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Close is once, ever** | A second `close` panics; so does a send after it. There is no idempotent close. |
| 2 | **Channel lifetime vs loop iteration** | The channel outlives an attempt, so its close belongs outside the loop. |
| 3 | **`defer` for single-exit cleanup** | One `defer close(out)` covers the success return, the exhausted return, and any panic. |
| 4 | **Ownership** | Whoever creates the channel decides its lifetime; `Stream` owns `out` for the whole call. |
| 5 | **Retry is not a fresh start** | The consumer's view spans attempts, which is why it deduplicates by offset. |

## Hint

Count how many times `close(out)` executes when the first attempt fails, and what the second attempt's very first send is sending into.

## Validate

```bash
make verify
go test -race ./...
```
