# Lazy Schema Registry

**Level:** staff
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Every decode consults the schema registry, so the fast path is a lock-free atomic load. Compiling the schema is expensive and calls the registry service, so it must happen exactly once per process — the classic double-checked locking shape: check, lock, check, initialise, publish.

The registry service sees a burst of identical compile requests every time a pod starts.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [schemaregistry.go](schemaregistry.go) so that:

1. `Schema` returns the compiled schema, and always the same pointer.
2. `load` is called exactly once, however many goroutines arrive together.
3. The fast path stays lock-free for callers that arrive after publication.
4. 100_000 concurrent calls across every core produce exactly one compilation.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  first call
Output: the loaded schema; load called once
```

**Example 2:**

```
Input:  a second call afterwards
Output: the same *Schema; load not called again
```

**Example 3:**

```
Input:  100 concurrent first calls
Output: one load, one shared *Schema
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Double-checked locking has two checks | The first avoids the lock; the second is what makes the initialisation happen once. Dropping it keeps the lock and loses the point. |
| 2 | The mutex serialises, it does not deduplicate | Waiters queue up and then each run the body — serialised duplicate work is still duplicate work. |
| 3 | Publication needs the atomic | The lock orders the writers; the atomic pointer is what lets lock-free readers see a fully built schema. |
| 4 | `sync.Once` exists | It encapsulates exactly this protocol; hand-rolling it is only justified when the API must accept a per-call `load`. |

## Hint

Walk two goroutines through the function by hand: A takes the lock and compiles; B is queued on the lock. What does B do the instant A releases it?

## Validate

```bash
make verify
```
