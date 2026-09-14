# Ask The Compiler How Big

**Level:** junior
**Topic:** 08-advanced-topics / 08-advanced-topics

## Context

A team argues about why a struct holding one byte and one counter costs 16 bytes per element in a large array. The fastest way to end the argument is to print the numbers the compiler already knows.

## Task

Implement [structsize.go](structsize.go):

1. Return `unsafe.Sizeof(Small{})` and `unsafe.Sizeof(Big{})`.
2. Do not compute the sizes by hand — ask the compiler.
3. Do not allocate.

Replace the stub body in [structsize.go](structsize.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  unsafe.Sizeof(Small{})
Output: 2
```

_Explanation:_ Two bytes, alignment 1, no padding.

**Example 2:**

```
Input:  unsafe.Sizeof(Big{})
Output: 16
```

_Explanation:_ The uint64 must start at an 8-byte boundary.

**Example 3:**

```
Input:  Sizes()
Output: 2, 16
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **unsafe.Sizeof** | A compile-time constant of type uintptr — no runtime work, no allocation. |
| 2 | **Alignment and padding** | A field starts at a multiple of its alignment; the struct is padded to a multiple of its own. |
| 3 | **Shallow size** | Sizeof a pointer or slice measures the header, not what it refers to. |

## Hint

`unsafe.Sizeof` takes a value, so pass a zero literal like `Small{}`.

## Validate

```bash
make verify
```
