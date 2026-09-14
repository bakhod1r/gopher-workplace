# A Typed Pool That Hands Back Clean Values

**Level:** staff
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

Several packages each wrap `sync.Pool` with their own untyped `Get` and a reset the caller is trusted to remember. One package forgot, and the leaked state showed up as another tenant's data in a response.

## Task

Implement [genericcache.go](genericcache.go):

1. Borrow a `*T` from the inner pool, never returning nil.
2. Hand back the zero value of `T` regardless of what the previous borrower stored.
3. Keep recycling — a warm Get/Put pair must not allocate.

Replace the stub body in [genericcache.go](genericcache.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  p.Get() on a fresh pool
Output: pointer to the zero T
```

**Example 2:**

```
Input:  Put a dirty value, then Get
Output: zero T again
```

_Explanation:_ Reset lives in Get, not in the caller.

**Example 3:**

```
Input:  Get/Put in a loop
Output: 0 allocations after warm-up
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Zeroing a type parameter** | `var zero T; *v = zero` works for any T with no reflection. |
| 2 | **Reset on the borrow side** | The lender enforces the invariant; every caller cannot be trusted to. |
| 3 | **Generics over sync.Pool** | The type assertion happens once, inside the wrapper, not at each call site. |

## Hint

Assert to `*T`, overwrite the pointee with the zero value, return it.

## Validate

```bash
make verify
```
