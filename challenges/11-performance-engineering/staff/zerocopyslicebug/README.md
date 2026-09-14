# The Decoded Record Changes When The Next One Arrives

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

A decoder reuses one buffer per record — the standard way to avoid an allocation per record. The values it hands out are collected into a batch, and by the time the batch is written every entry holds whatever the *last* record contained. The prefix being returned is not a value; it is a window onto memory that is about to be overwritten.

## Task

Fix the single planted bug in [zerocopyslicebug.go](zerocopyslicebug.go):

1. Find and fix the one bug so the returned bytes are independent of `buf`.
2. The call must allocate exactly once — copy the prefix, not the whole buffer.
3. Clamping of `n` must not change, and `n <= 0` must still return no bytes.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Head([]byte("abcdef"), 3)
Output: "abc"
```

**Example 2:**

```
Input:  h := Head(buf, 3); overwrite buf
Output: h is still "abc"
```

**Example 3:**

```
Input:  Head([]byte("ab"), 10)
Output: "ab"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Slicing shares** | `buf[:n]` is a view; it copies the header, never the bytes. |
| 2 | **Zero-copy has an owner** | It is only safe while the owner promises not to write; a reused decode buffer promises the opposite. |
| 3 | **Copy the part you keep** | `bytes.Clone(buf[:n])` allocates `n` bytes, not `len(buf)`. |

## Hint

Nothing here copies anything.

## Validate

```bash
make verify
```
