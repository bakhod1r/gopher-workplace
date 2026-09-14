# Look Up The Layout Once Per Type

**Level:** senior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A logging encoder reflects over every value it writes. Profiles show the reflect walk near the top — but the answer it computes is identical for every value of a given type, so almost all of that work is repeated.

## Task

Implement [kindcache.go](kindcache.go):

1. Return the exported field names of `v`'s struct type, in declaration order.
2. Return nil when `v` is nil or is not a struct (a pointer to a struct included).
3. Cache per `reflect.Type` so a warm call allocates nothing and is safe from many goroutines.

Replace the stub body in [kindcache.go](kindcache.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Fields(Point{})
Output: [X Y]
```

_Explanation:_ The unexported `tag` field is skipped.

**Example 2:**

```
Input:  Fields(&Point{})
Output: nil
```

_Explanation:_ A pointer is not a struct.

**Example 3:**

```
Input:  Fields(Point{}) again
Output: 0 allocations
```

_Explanation:_ Served from the cache.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **reflect.Type as a map key** | Types are comparable and canonical, so they key a cache directly. |
| 2 | **sync.Map for read-heavy caches** | A stable, small key set with mostly loads is exactly its workload. |
| 3 | **Per-type versus per-value work** | Anything derived only from the type can be computed once. |

## Hint

`reflect.TypeOf` gives the key; check the cache before doing any walk.

## Validate

```bash
make verify
```
