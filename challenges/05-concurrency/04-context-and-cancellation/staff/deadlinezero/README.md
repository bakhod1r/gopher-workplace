# Deadline Zero

**Level:** staff
**Topic:** 05-concurrency → 04-context-and-cancellation
**Mode:** debugging — one planted defect

## Context

Work started under a context needs to know how long it may take. Most callers arrive with a deadline and the answer is what remains of it. Some do not: batch jobs, admin tools and the local test harness all call in with a plain background context, and they must get the fallback budget rather than being refused.

A context that has genuinely run out of time reports zero — and that must not be the same answer as "this caller set no deadline".

The code in [deadlinezero.go](deadlinezero.go) compiles and computes remaining time correctly for requests that have a deadline. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Budget` so that:

1. A context with a deadline reports the time remaining.
2. An expired context reports 0.
3. A context with no deadline — `Background`, `TODO`, values-only, or merely cancellable — reports `Fallback`.
4. With nested deadlines, the nearest one wins.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ctx with 5s left       => about 5s
```

**Example 2:**

```
context.Background()   => Fallback
```

**Example 3:**

```
expired ctx            => 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Deadline` returns two values** | The `ok` says whether a deadline exists at all; the time is meaningless without it. |
| 2 | **The zero `time.Time`** | Year 1 — so `time.Until` on it is a huge negative duration that looks like "long expired". |
| 3 | **Absent ≠ expired** | They demand opposite behaviour: the fallback budget versus refusing the work. |
| 4 | **Discarding `ok` with `_`** | The compiler stops helping the moment you write that underscore. |

## Hint

What is in `deadline` when the caller passed `context.Background()`, and what does `time.Until` make of it?

## Validate

```bash
make verify
go test -race ./...
```
