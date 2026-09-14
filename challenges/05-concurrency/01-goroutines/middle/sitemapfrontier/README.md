# Sitemap Frontier

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

The crawler expands a sitemap one cycle at a time. Each cycle takes the roots it was handed, expands them, expands what they returned, and stops — the grandchildren become the next cycle's roots. Expansion is network-bound, so both levels fan out, and the URL set that comes back feeds a diff against last night's crawl, which means it must be sorted and de-duplicated.

## Task

Implement the exported function(s) in [sitemapfrontier.go](sitemapfrontier.go) so that:

1. Expand each root in its own goroutine.
2. Expand each returned child in a nested goroutine, joined before the root's goroutine finishes.
3. Record roots, children and grandchildren in a shared set guarded by a `sync.Mutex` — a map written from several goroutines is a data race.
4. Do not expand grandchildren.
5. Return the set sorted, and an empty non-nil slice when there are no roots.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  ExpandFrontier([]string{"/"}, expand)   // "/" -> /a,/b   /a -> /a1
Output: [/ /a /a1 /b]
```

**Example 2:**

```
Input:  ExpandFrontier([]string{"/p", "/q"}, expand)   // both link to /s
Output: [/p /q /s]
```

**Example 3:**

```
Input:  ExpandFrontier(nil, expand)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Nested goroutine trees** | The child level gets its own `WaitGroup`, declared inside the parent goroutine. |
| 2 | **Maps are not concurrency-safe** | Even two goroutines writing different keys is a race; take the lock. |
| 3 | **Bounded depth** | The recursion stops at depth two on purpose — an unbounded expand would spawn a goroutine per page on the internet. |
| 4 | **Set → sorted slice** | Iterating a Go map is deliberately randomised, so sorting is mandatory. |

## Hint

Record the child list once in the parent, before spawning the nested goroutines — that keeps each nested goroutine responsible for exactly one thing: recording what its own URL expands to.

## Validate

```bash
make verify
```
