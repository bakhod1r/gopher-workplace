# Read Bytes As Int32s

**Level:** middle
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A reader maps a file of fixed-width samples and hands them to a DSP routine as `[]int32`. Decoding four bytes at a time into a fresh slice doubles both the memory and the time for data that is already in the right layout.

## Task

Implement [bytesasint32.go](bytesasint32.go):

1. Reinterpret `b` as `[]int32` sharing the same memory.
2. Report false when `len(b)` is not a multiple of 4 or the data pointer is not 4-byte aligned.
3. Report an empty result and true for a nil or empty slice; do not allocate.

Replace the stub body in [bytesasint32.go](bytesasint32.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Int32s(aligned 12 bytes)
Output: 3 elements, true
```

**Example 2:**

```
Input:  Int32s(make([]byte,5))
Output: nil, false
```

_Explanation:_ 5 is not a multiple of 4.

**Example 3:**

```
Input:  Int32s(b[1:5])
Output: nil, false
```

_Explanation:_ The start is one byte off.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **unsafe.Slice** | Builds a slice header from a typed pointer and a length — the supported reinterpret. |
| 2 | **Alignment matters** | A misaligned int32 load is undefined here and traps on some architectures. |
| 3 | **Element count, not byte count** | `unsafe.Slice` takes elements, so divide the byte length by 4. |

## Hint

Three checks — length zero, length modulo 4, pointer modulo Alignof — then one `unsafe.Slice`.

## Validate

```bash
make verify
```
