# Which Strings Actually Share Their Bytes

**Level:** junior  
**Topic:** 10-advanced-topics

## Context

A string is a two-word header: a pointer to bytes and a length. Assigning one string to another copies the header and shares the bytes, which is why passing strings around is cheap. Converting a `[]byte` with `string(b)` does something different — it allocates and copies, because the byte slice can still be written to and a string must not change.

## Task

Implement `ShareBytes` in [stringdata.go](stringdata.go):

1. Report whether `a` and `b` are backed by the same bytes.
2. Same backing means the same first-byte address *and* the same length.

## Examples

**Example 1:**

```
Input:  s := "hello"; ShareBytes(s, s)
Output: true
```

**Example 2:**

```
Input:  b := []byte("hello"); ShareBytes(string(b), string(b))
Output: false
```

**Example 3:**

```
Input:  ShareBytes("hello", "hello"[:2])
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`unsafe.StringData`** | Returns a pointer to the string's first byte — the identity of its storage. |
| 2 | **What copies and what does not** | Assignment and reslicing share; `string(b)` copies; `unsafe.String` shares. |
| 3 | **Length is part of the answer** | A prefix has the same data pointer and is not the same bytes. |

## Hint

Two facts decide it, and one of them is not a pointer.

## Validate

```bash
make verify
```
