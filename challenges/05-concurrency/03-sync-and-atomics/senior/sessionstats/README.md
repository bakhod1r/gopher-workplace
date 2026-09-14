# Session Stats

**Level:** senior
**Topic:** 06-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

The analytics pipeline appends events to a per-session log. Sessions are created once and appended to constantly, from every request goroutine that touches them — the workload `sync.Map` is built for, where the map itself is written only when a session first appears.

The code in [sessionstats.go](sessionstats.go) compiles, has no data races, and drops thousands of events an hour. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Record` so that:

1. Every recorded event is kept, including under 32 goroutines writing the same session.
2. The map entry is created once per session; the appends happen behind that entry's own lock.
3. `Count` on an unknown session still returns 0.
4. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
s.Record("s1", "click"); s.Count("s1")   => 1
```

**Example 2:**

```
s.Count("never-seen")   => 0
```

**Example 3:**

```
32 goroutines × 256 events over 4 sessions; s.Total()   => 8192
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`sync.Map` is per-operation safe** | `Load` then `Store` is two operations with a gap; the gap is the bug. |
| 2 | **`LoadOrStore`** | Creates the entry only if absent and returns the winner, so every goroutine ends up on the same entry. |
| 3 | **Mutable value behind a stable slot** | Put a pointer in the map once, then guard *its* contents with its own mutex. |
| 4 | **Race-free ≠ correct** | Every access here goes through a safe API; the lost events are a logic race. |

## Hint

Two goroutines both `Load` a session with 7 events. What does the map hold after both of them `Store`?

## Validate

```bash
make verify
go test -race ./...
```
