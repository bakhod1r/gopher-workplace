# Two Pointers, One Variable

**Level:** junior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A cache dedupes entries by identity, not by contents. Two records that happen to hold the same number are still two records — only the address settles it.

## Task

Implement [samepointee.go](samepointee.go):

1. Report whether `a` and `b` point at the same variable.
2. Two nil pointers are the same; a nil and a non-nil are not.
3. Do not dereference the pointers.

Replace the stub body in [samepointee.go](samepointee.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Same(&x, &x)
Output: true
```

**Example 2:**

```
Input:  Same(&x, &y) with x == y == 1
Output: false
```

_Explanation:_ Equal values, different addresses.

**Example 3:**

```
Input:  Same(nil, nil)
Output: true
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pointer comparison** | `==` on pointers compares addresses and is safe when either side is nil. |
| 2 | **Identity versus equality** | `*a == *b` asks about values; `a == b` asks about storage. |
| 3 | **Dereferencing nil** | Reading `*a` when `a` is nil panics — comparison never does. |

## Hint

One operator. Do not write `*a`.

## Validate

```bash
make verify
```
