# Snapshot Publish

**Level:** staff
**Topic:** 06-concurrency → 01-goroutines
**Mode:** debugging — one planted defect

## Context

Feature flags are read by every request handler and reloaded from the control plane a few times a minute. `Snapshot` hands the handler the flag map and the handler reads from it for the rest of the request. The reload path takes the write lock, so on paper everything is guarded — and yet the service dies with `fatal error: concurrent map iteration and map write` a few times a week, always shortly after a flag change.

The code in [snapshotpublish.go](snapshotpublish.go) compiles, reads plausibly, and is wrong. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Apply` so that:

1. A snapshot already handed to a caller never changes afterwards.
2. 32 readers taking 2,000 snapshots each, against 500 concurrent reloads, see a consistent flag set every time — the graded constraint.
3. `go test -race` is clean, and the run never throws a concurrent-map error.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s.Apply(map[string]string{"beta": "on"}); s.Snapshot()["beta"] => "on"
```

**Example 2:**

```
s.Apply(nil)                                                   => flags unchanged
```

**Example 3:**

```
handler holding an older snapshot                              => still sees its own revision
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **A lock cannot protect a reference you gave away** | Once `Snapshot` returns the map, the reader touches it outside every critical section this type owns. |
| 2 | **Copy-on-write publication** | Build the next revision as a fresh map, then swap the field. Readers keep whatever revision they were handed, forever consistent. |
| 3 | **Immutable-after-publish** | The rule that makes the reference safe to share: no one mutates a map once it has been published. |
| 4 | **`concurrent map iteration and map write`** | A runtime throw, not a panic — it cannot be recovered, and it takes every in-flight request with it. |

## Hint

Follow the map a handler is holding. Which lock is held while the handler iterates it?

## Validate

```bash
make verify
go test -race ./...
```
