# Single-flight Herd

**Level:** staff
**Topic:** 05-concurrency → 05-patterns-and-pitfalls
**Mode:** debugging — one planted defect

## Context

The report behind a key takes seconds to build and hammers the warehouse. When its cache entry expires, every request that was being served from that entry arrives here in the same instant — the stampede — and one expiry must cost one rebuild, not one per waiting request.

Nothing is cached at this layer: a call that arrives *after* a rebuild has finished must rebuild again. Only *concurrent* calls share a result. The `inflight` map is where a rebuild in progress is meant to be registered so the others can wait for it.

The code in [singleflightherd.go](singleflightherd.go) compiles and returns correct values. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Do` so that:

1. Two sequential calls rebuild twice — this layer caches nothing.
2. 200 concurrent calls for one key cause exactly one rebuild, and all 200 receive its value.
3. Different keys rebuild independently and concurrently.
4. A later stampede on the same key rebuilds again — the finished rebuild is not reused.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
200 concurrent Do("q1", build)  => one build, one shared value
```

**Example 2:**

```
Do("q1"); Do("q1") sequentially  => two builds
```

**Example 3:**

```
20 keys × 20 callers            => 20 builds
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Duplicate suppression** | Concurrent identical work is one piece of work plus a set of waiters. |
| 2 | **Register before building** | The entry must be visible to latecomers *while* the build runs. |
| 3 | **`WaitGroup` as a one-shot latch** | `Add(1)` before, `Done` after, `Wait` for the waiters — no polling. |
| 4 | **Release the entry** | Deleting it afterwards is what keeps this a stampede guard rather than a cache. |

## Hint

Two hundred callers arrive together for one key. What does each of them find in `inflight`, and what would need to be there for them to wait instead of rebuild?

## Validate

```bash
make verify
go test -race ./...
```
