# A String Over Existing Bytes

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A map lookup keyed by a parsed field runs on every request. `string(b)` is the obvious spelling and it copies the bytes every time — for a read-only lookup that copy buys nothing.

## Task

Implement [stringview.go](stringview.go):

1. Return a string sharing `b`'s bytes.
2. Return the empty string for a nil or empty slice.
3. Do not allocate — a plain `string(b)` conversion is not acceptable here.

Replace the stub body in [stringview.go](stringview.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  View([]byte("hello"))
Output: "hello"
```

**Example 2:**

```
Input:  b[0]='j' after s := View(b)
Output: s becomes "jello"
```

_Explanation:_ The string is a view, not a copy.

**Example 3:**

```
Input:  View(nil)
Output: ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **unsafe.String** | Builds a string header from a *byte and a length, with no copy. |
| 2 | **unsafe.SliceData** | The supported way to take a slice's data pointer, safe for an empty slice. |
| 3 | **Immutability as a contract** | The compiler assumes strings never change; a view breaks that if b is written. |

## Hint

`unsafe.String` wants a `*byte` and a length; `unsafe.SliceData` supplies the pointer.

## Validate

```bash
make verify
```
