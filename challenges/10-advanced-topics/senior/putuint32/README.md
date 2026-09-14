# Write A Field Without Panicking

**Level:** senior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

An encoder patches a length field back into a header once the body is known. If the buffer turns out to be short, a partial write leaves a record that decodes into garbage instead of failing cleanly.

## Task

Implement [putuint32.go](putuint32.go):

1. Store `v` little-endian at byte offset `off` in `b`.
2. Report false when the four bytes do not fit, including for negative offsets.
3. A rejected call must leave `b` byte-for-byte unchanged, and nothing may allocate.

Replace the stub body in [putuint32.go](putuint32.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  PutUint32(make([]byte,12), 4, x)
Output: true, bytes 4..7 written
```

**Example 2:**

```
Input:  PutUint32(make([]byte,8), 6, x)
Output: false, buffer untouched
```

_Explanation:_ Only two bytes remain.

**Example 3:**

```
Input:  PutUint32(nil, 0, x)
Output: false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Check before write** | Validating first is what makes failure atomic; validating as you go does not. |
| 2 | **binary.LittleEndian.PutUint32** | Writes four bytes directly into the slice, no temporary. |
| 3 | **Negative offsets** | `off < 0` must be its own test — `off+4 > len(b)` does not catch it. |

## Hint

Both bounds first, then one call — never a byte at a time.

## Validate

```bash
make verify
```
