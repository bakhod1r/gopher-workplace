# Link Harvest

**Level:** middle
**Topic:** 05-concurrency → 01-goroutines

## Context

The SEO crawler harvests the internal link graph from a set of seed pages, down to a configured depth. Pages link to each other, so the same URL turns up on several paths — fetching it twice wastes the crawl budget and can loop forever on a self-link. Each newly discovered page is fetched in its own goroutine, so the tree of goroutines is discovered as the crawl runs rather than known up front.

## Task

Implement the exported function(s) in [linkharvest.go](linkharvest.go) so that:

1. Return `[]string{}` without fetching when `depth <= 0`.
2. Claim a URL under a `sync.Mutex` before spawning anything for it — the claim (test-and-set on a `seen` map) is what makes each page fetched exactly once.
3. Spawn a goroutine per newly claimed URL and call `wg.Add(1)` **before** the `go`, including from inside a running goroutine.
4. Stop descending when the remaining depth reaches 1 — the page is still fetched, its links are not followed.
5. After `wg.Wait()`, return the claimed set sorted.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  HarvestLinks([]string{"/"}, 2, fetch)   // "/" -> /a,/b
Output: [/ /a /b]
```

**Example 2:**

```
Input:  HarvestLinks([]string{"/loop"}, 5, fetch)   // page links to itself
Output: [/loop]
```

**Example 3:**

```
Input:  HarvestLinks([]string{"/"}, 0, fetch)
Output: []
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Dynamic `wg.Add`** | Adding from inside a goroutine is safe as long as the counter has not already reached zero — the parent's own `Add` keeps it alive. |
| 2 | **Claim-before-spawn** | Check-then-set must be one critical section, or two goroutines both "win" the same URL. |
| 3 | **Cycle safety** | The claim is also what terminates a self-referencing graph. |
| 4 | **Bounded depth** | The depth counter is the only thing standing between this and a goroutine per page on the internet. |

## Hint

Splitting the claim into `if !seen[url] { ... seen[url] = true }` with the lock taken twice is a race with no data race — both goroutines read `false` and both fetch. Do the test and the set under one `Lock`.

## Validate

```bash
make verify
```
