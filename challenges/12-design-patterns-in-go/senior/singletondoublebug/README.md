# Check, Then Build Anyway

**Level:** senior  
**Topic:** 12-design-patterns-in-go — singleton

## Context

The cache singleton has a fast path for the common case — instance already built,
return it — and takes the mutex otherwise. In production, cache entries written during
start-up vanish, some goroutines report a different cache id than others, and `-race`
flags `Get`.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[singletondoublebug.go](singletondoublebug.go). Find it and fix it.

Exactly one cache must ever be built, and every caller must receive that same cache.
The graded test runs **under the race detector** (`make test` passes `-race`) with 64
goroutines released at once.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
64 goroutines calling Get simultaneously

Want: Builds() == 1, every goroutine holds the same cache
Got:  Builds() == 7, goroutine 12 holds cache 3 while goroutine 40 holds cache 7
```

**Example 2:**

```
32 goroutines each doing Get().Put(...)

Want: every write is readable afterwards
Got:  writes made into caches that were overwritten are gone
```

**Example 3:**

```
Get(); Get(); Get()      // sequentially
Output: one cache, Builds() == 1      // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Singleton pattern** | "Build once" is a claim about all goroutines, not about one. |
| 2 | **Double-checked locking** | The idiom needs the check *inside* the lock as well; the unlocked check alone decides nothing. |
| 3 | **Data races** | Reading `instance` unsynchronised while another goroutine writes it is a race, whatever the values happen to be. |
| 4 | **Lost writes** | Each redundant construction replaces the instance, silently discarding everything written into the previous one. |
| 5 | **sync.Once** | It expresses exactly this and cannot be got wrong — worth reaching for when no reset is needed. |
| 6 | **Race-graded tests** | Only a burst of goroutines released together exposes the window; sequential tests all pass. |

## Hint

Two goroutines can both pass the first check. What does the code do after that?

## Validate

```bash
make verify
```
