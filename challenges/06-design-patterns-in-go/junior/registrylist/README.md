# Listing the Registry

**Level:** junior  
**Topic:** 12-design-patterns-in-go — registry

## Context

`codecs --list` printed the registered codecs in a different order on every run,
so the docs, the golden test and the CLI never agreed. The registry stores codecs
in a map, and a map has no order — the listing has to impose one.

## Task

Implement the stub(s) in [registrylist.go](registrylist.go):

1. Implement `Names`, returning every registered name in ascending order.
2. Implement `NamesWithPrefix`, returning only the names starting with `prefix`,
   still in ascending order; an empty prefix matches everything.

Both must return an empty, non-nil slice when nothing matches, and the caller must
be free to modify the result without disturbing the registry.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Register("zstd",3); Register("gzip",6); Register("brotli",4); Names()
Output: ["brotli" "gzip" "zstd"]
```

_Explanation:_ registration order is irrelevant; the listing is sorted.

**Example 2:**

```
Input:  NamesWithPrefix("gzip")     // registry holds gzip and gzip-fast
Output: ["gzip" "gzip-fast"]
```

**Example 3:**

```
Input:  var r Registry; r.Names()
Output: []
```

_Explanation:_ an empty registry lists nothing — as an empty slice, not nil.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Registry pattern** | Enumerating a registry is a first-class operation: help text, validation and docs all read it. |
| 2 | **Map iteration order** | Go randomises it deliberately, so any stable output must sort. |
| 3 | **`maps` and `slices`** | `maps.Keys` yields an iterator; `slices.Sorted` drains it into a sorted slice. |
| 4 | **`strings.HasPrefix`** | Prefix filtering is a plain string test, applied before or after sorting — the result is the same. |
| 5 | **nil vs empty slice** | Both have length 0, but only one is `!= nil`; APIs that promise a slice should return an allocated one. |
| 6 | **Defensive copies** | Returning freshly built keys means a caller mutating the result cannot reach the registry's own state. |

## Hint

`slices.Sorted(maps.Keys(m))` does the collecting and the ordering in one step —
but check what it gives you for an empty map.

## Validate

```bash
make verify
```
