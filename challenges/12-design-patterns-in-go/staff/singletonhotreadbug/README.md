# Readers Waiting on the Writer

**Level:** staff  
**Topic:** 12-design-patterns-in-go — singleton

## Context

Configuration is read on every request path and reloaded a few times a day. The
reload reads from disk and takes a few hundred milliseconds — and for that whole
window, every request in the process stops. Latency graphs show a cliff exactly as
wide as the reload.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[singletonhotreadbug.go](singletonhotreadbug.go). Find it and fix it.

Readers must not wait for a writer: while a reload is in progress they keep serving
the previous configuration. The graded test holds a reload open for 300 ms and
requires 8 goroutines' reads to complete in well under a third of that. The returned
pointer must stay a stable snapshot, and reloads must remain serialised against each
other.

Adjusting the import list is allowed; nothing else outside the markers.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
a reload that takes 300ms is in progress; 8 goroutines each call Get 1000 times

Want: they finish in a few milliseconds, seeing the old config
Got:  302ms — every reader is queued behind the writer
```

**Example 2:**

```
snap := Get(); Reload(...)

Output: snap still holds its own version      // must stay true
```

**Example 3:**

```
Reload(loader); Get().Region
Output: the newly loaded region      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | A read-mostly singleton is a publication problem: readers need the latest pointer, not exclusive access. |
| 2 | **atomic.Pointer** | A lock-free load and store for a pointer, with the release/acquire ordering that makes the pointee safely visible. |
| 3 | **Mutex vs atomic** | A mutex excludes everyone; readers of an immutable snapshot exclude nobody. |
| 4 | **Copy-on-write** | Because `Config` is replaced rather than mutated, a returned pointer stays valid and consistent forever. |
| 5 | **RWMutex is not enough** | `RLock` still blocks while a writer holds the lock, so a slow reload would still stall every reader. |
| 6 | **Latency-graded tests** | Holding the write open for a fixed window turns "readers block" into a measurable failure. |

## Hint

The writers' lock is doing two jobs. Readers only need one of them, and not the one
that blocks.

## Validate

```bash
make verify
```
