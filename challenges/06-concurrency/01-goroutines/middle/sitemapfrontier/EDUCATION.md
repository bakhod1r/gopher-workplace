# Sitemap Frontier

## Intuition

Crawling is naturally recursive, and naive recursion with goroutines is how you spawn a hundred thousand of them by accident. Fixing the depth at two turns the recursion into a shape you can reason about: N root goroutines, and beneath each one, as many children as that root linked to. The shared state is a set, and a Go map does not tolerate concurrent writes.

## Approach

1. Declare `seen map[string]bool` plus a `sync.Mutex`, and a small `record(urls ...string)` closure that locks once and inserts all of them.
2. One goroutine per root: record the root, call `expand`, record the children.
3. For each child, a nested goroutine that records the result of expanding that child — and nothing deeper.
4. `inner.Wait()` at the end of the root goroutine; `wg.Wait()` in the caller.
5. Flatten the set into a slice and `sort.Strings` it.

## Solution

```go
// Package sitemapfrontier — Gopher Workplace challenge.
package sitemapfrontier

import (
	"sort"
	"sync"
)

func ExpandFrontier(roots []string, expand func(url string) []string) []string {
	var (
		mu   sync.Mutex
		seen = map[string]bool{}
		wg   sync.WaitGroup
	)
	record := func(urls ...string) {
		mu.Lock()
		for _, u := range urls {
			seen[u] = true
		}
		mu.Unlock()
	}
	for _, root := range roots {
		wg.Add(1)
		go func(root string) {
			defer wg.Done()
			record(root)
			children := expand(root)
			record(children...)
			var inner sync.WaitGroup
			for _, child := range children {
				inner.Add(1)
				go func(child string) {
					defer inner.Done()
					record(expand(child)...)
				}(child)
			}
			inner.Wait()
		}(root)
	}
	wg.Wait()

	out := make([]string, 0, len(seen))
	for u := range seen {
		out = append(out, u)
	}
	sort.Strings(out)
	return out
}
```

## Walkthrough

- `two_levels` expands `/` (children `/a`, `/b`), then `/a` and `/b`; `/a1` is recorded as a grandchild but never expanded — which is why `/deep` is absent.
- `grandchild_not_expanded` starts one level lower and shows `/deep` appearing exactly because `/a1` is now a child, not a grandchild.
- `shared_child_deduped` has two roots pointing at `/s`; the set collapses the duplicate and `/s` is expanded twice — the call count proves it.
- `no_roots` never enters the loop, so `wg.Wait()` returns instantly and the empty map flattens into `[]string{}` via `make(..., 0, 0)`.

## Pitfalls

- Writing into the map without the mutex — `fatal error: concurrent map writes`, which the race detector does not even need to catch.
- Expanding grandchildren "while we are here" — that is a third level and an unbounded crawl.
- Returning the map iteration order without sorting; Go randomises it per run, so the test flakes.
- Locking around `expand` itself, which serialises every fetch.
