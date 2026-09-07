# Link Harvest

## Intuition

The work here is not known when the function starts — a page's links only exist after it has been fetched. That is what makes `wg.Add` from inside a goroutine legitimate: the parent has not called `Done` yet, so the counter cannot hit zero while it is adding children. The second idea is the claim: whoever atomically flips `seen[url]` from false to true owns that page, and everybody else moves on.

## Approach

1. Guard `depth <= 0`.
2. Hold `seen map[string]bool` behind a mutex, exposed only through `claim(url) bool` which tests and sets in one critical section.
3. Define `walk(url, left)`: fetch the page, and if `left > 1`, claim and spawn each link with `left-1`.
4. Seed the crawl by claiming and spawning each seed with `depth`.
5. `wg.Wait()`, flatten `seen`, sort.

## Solution

```go
// Package linkharvest — Gopher Workplace challenge.
package linkharvest

import (
	"sort"
	"sync"
)

func HarvestLinks(seeds []string, depth int, fetch func(url string) []string) []string {
	visited := []string{}
	if depth <= 0 {
		return visited
	}

	var (
		mu   sync.Mutex
		seen = map[string]bool{}
		wg   sync.WaitGroup
	)

	claim := func(url string) bool {
		mu.Lock()
		defer mu.Unlock()
		if seen[url] {
			return false
		}
		seen[url] = true
		return true
	}

	var walk func(url string, left int)
	walk = func(url string, left int) {
		links := fetch(url)
		if left <= 1 {
			return
		}
		for _, link := range links {
			if !claim(link) {
				continue
			}
			wg.Add(1)
			go func(link string) {
				defer wg.Done()
				walk(link, left-1)
			}(link)
		}
	}

	for _, seed := range seeds {
		if !claim(seed) {
			continue
		}
		wg.Add(1)
		go func(seed string) {
			defer wg.Done()
			walk(seed, depth)
		}(seed)
	}
	wg.Wait()

	mu.Lock()
	for url := range seen {
		visited = append(visited, url)
	}
	mu.Unlock()
	sort.Strings(visited)
	return visited
}
```

## Walkthrough

- `depth_one_visits_seed_only` fetches `/` and stops at `left <= 1`, so its links are never claimed.
- `depth_three_dedupes_diamond` reaches `/shared` from both `/a` and `/b`; exactly one of them claims it, and the fetch counter shows five fetches for five visited pages.
- `self_link_is_not_revisited` would spin forever without the claim — `/loop` is already seen when it links to itself.
- `depth_beyond_graph` runs out of links before it runs out of depth, and terminates on the empty link list.
- `duplicate_seeds` claims the seed once, so the second one spawns nothing at all.

## Pitfalls

- Reading `seen[url]` and writing it in two separate lock scopes: no data race, but two goroutines can both observe `false` and both crawl the page.
- Calling `wg.Add(1)` *inside* the child goroutine — by then `Wait` may already have returned, and the counter can go negative or the crawl can end early.
- Recursing without decrementing `left`, which turns a bounded crawl into an unbounded one.
- Building the result while goroutines are still claiming, i.e. flattening `seen` before `wg.Wait()`.
