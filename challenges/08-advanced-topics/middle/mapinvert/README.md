# Flip A Map, Sized Up Front

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

An id-to-name lookup is built once at startup from the name-to-id table. Building it without a size hint makes the map grow and rehash through every power of two on the way up.

## Task

Implement [mapinvert.go](mapinvert.go):

1. Return a map from each value of `m` to a key that maps to it.
2. Return a non-nil empty map for a nil or empty input.
3. Preallocate with `len(m)` so the map does not rehash while filling.

Replace the stub body in [mapinvert.go](mapinvert.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Invert({"a":1,"b":2})
Output: {1:"a", 2:"b"}
```

**Example 2:**

```
Input:  Invert({"a":1,"b":1})
Output: one entry for key 1
```

_Explanation:_ Duplicate values collapse.

**Example 3:**

```
Input:  Invert(nil)
Output: empty non-nil map
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Map size hints** | `make(map[K]V, n)` allocates buckets for n entries so filling causes no growth. |
| 2 | **Non-injective inversion** | Values need not be unique; the result can be smaller than the input. |
| 3 | **Ranging a nil map** | Yields nothing, so nil needs no special branch after the make. |

## Hint

`make` with a capacity hint, then one range loop.

## Validate

```bash
make verify
```
