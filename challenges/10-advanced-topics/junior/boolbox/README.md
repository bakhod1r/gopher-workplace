# A Pointer To A Fresh Bool

**Level:** junior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A JSON config distinguishes "absent" from "false", so its optional flags are `*bool`. Writing `&true` is not legal Go, and a package-level `var yes = true` would let one entry's edit change every other entry.

## Task

Implement [boolbox.go](boolbox.go):

1. Return a pointer to a variable holding `v`.
2. Each call must return a distinct pointer.
3. Later writes to the caller's own variable must not be visible through the result.

Replace the stub body in [boolbox.go](boolbox.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  p := BoolPtr(true); *p
Output: true
```

**Example 2:**

```
Input:  BoolPtr(true) == BoolPtr(true)
Output: false
```

_Explanation:_ Distinct variables, distinct addresses.

**Example 3:**

```
Input:  v := true; p := BoolPtr(v); v = false; *p
Output: true
```

_Explanation:_ The parameter is a copy.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Parameters are variables** | A parameter is a fresh local, so its address is legal to take and return. |
| 2 | **Escape analysis** | Returning `&v` makes the compiler move `v` to the heap; the pointer stays valid. |
| 3 | **Optional fields** | A nil pointer means absent; a pointer to false means present and false. |

## Hint

The parameter is already a variable of its own.

## Validate

```bash
make verify
```
