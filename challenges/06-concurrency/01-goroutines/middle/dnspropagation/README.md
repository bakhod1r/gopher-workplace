# DNS Propagation

**Level:** middle
**Topic:** 06-concurrency → 01-goroutines

## Context

After a DNS cut-over the deploy pipeline blocks until the change is visible from every public resolver it tracks, for every record it changed. Lookups are slow and independent, so the check fans out over resolvers and, beneath each resolver, over records. The gate is a single boolean; the pairs still stale go into the operator's report and must be ordered.

## Task

Implement the exported function(s) in [dnspropagation.go](dnspropagation.go) so that:

1. Spawn one goroutine per resolver, and inside it one goroutine per record.
2. Join the inner tree with its own `sync.WaitGroup` before the resolver goroutine returns.
3. Collect `"resolver/record"` for every lookup that reports stale, appending under a `sync.Mutex`.
4. Sort the collected pairs and return `true` only when there are none.
5. Return `true, []string{}` when either list is empty — nothing to check is not a failure.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  CheckPropagation([]string{"8.8.8.8", "1.1.1.1"}, []string{"api", "www"}, lookup)
Output: true, []
```

**Example 2:**

```
Input:  CheckPropagation([]string{"9.9.9.9", "1.1.1.1"}, []string{"www", "api"}, lookup)  // both stale
Output: false, [1.1.1.1/api 9.9.9.9/www]
```

**Example 3:**

```
Input:  CheckPropagation([]string{"8.8.8.8"}, nil, lookup)
Output: true, []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Nested goroutine trees** | Resolvers × records is a product fan-out; each level joins its own children. |
| 2 | **Mutex-guarded aggregation** | Only the failures are collected, so the lock is cold in the happy path. |
| 3 | **Deriving the verdict** | `len(stale) == 0` after `Wait` — never a boolean flipped from inside the goroutines. |
| 4 | **Empty input semantics** | Zero checks means zero failures, which is `true`, not `false`. |

## Hint

A shared `converged := true` that goroutines set to `false` is a data race even though every writer writes the same value — derive the flag from the collected list instead.

## Validate

```bash
make verify
```
