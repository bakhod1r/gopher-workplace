# Combine Two Maps, Right Wins

**Level:** middle
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

Defaults are layered under per-request overrides on every call. Returning the defaults map with the overrides written into it corrupts the defaults for every request that follows.

## Task

Implement [mergemaps2.go](mergemaps2.go):

1. Return a new map with `a`'s entries overlaid by `b`'s.
2. Do not modify or alias either input.
3. Preallocate `len(a)+len(b)` so the fill does not rehash; handle nil inputs.

Replace the stub body in [mergemaps2.go](mergemaps2.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Merge({x:1}, {x:2, y:3})
Output: {x:2, y:3}
```

_Explanation:_ The right operand wins on a collision.

**Example 2:**

```
Input:  Merge(nil, nil)
Output: empty non-nil map
```

**Example 3:**

```
Input:  Merge({a:1}, nil)
Output: {a:1}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Maps are references** | Assigning one map to another shares it; only a fresh `make` gives independence. |
| 2 | **Overlay order** | Copying `a` first and `b` second is what makes `b` win. |
| 3 | **Worst-case sizing** | `len(a)+len(b)` may over-allocate on overlap, but it never rehashes. |

## Hint

One `make` with a size hint, then two range loops in the right order.

## Validate

```bash
make verify
```
