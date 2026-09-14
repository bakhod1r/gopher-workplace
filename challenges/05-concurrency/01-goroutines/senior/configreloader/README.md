# Config Reloader

**Level:** senior
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

The config reloader pushes the new bundle to every sidecar in parallel and reports which ones refused it. The deploy tool blocks on that report.

The code in [configreloader.go](configreloader.go) compiles, reads plausibly, and is wrong: the results slice comes back full of zero values. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `ReloadConfigs` so that:

1. Fan out one goroutine per config and write into the matching slot.
2. `Wait` has to run **after** the goroutines have been started, not before.
3. The returned slice must be complete when the caller reads it.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
ReloadConfigs([]string{"a", "b"}, ok)   => [<nil> <nil>]
```

**Example 2:**

```
ReloadConfigs([]string{"bad"}, f)       => [errFailed]
```

**Example 3:**

```
ReloadConfigs(nil, ok)                  => []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Wait` on a zero counter** | `Wait` returns immediately when the counter is zero — it is not an error, just a no-op. |
| 2 | **Statement order** | The concurrency bug here is pure ordering; every individual line is correct. |
| 3 | **Ownership of a shared slice** | The caller may only read the slice once the writers are provably done. |
| 4 | **Data race** | Returning while workers write is a race, and `-race` reports it as one. |

## Hint

A `Wait` that runs before a single `Add` is a `Wait` on zero. Where is the counter first raised?

## Validate

```bash
make verify
go test -race ./...
```
