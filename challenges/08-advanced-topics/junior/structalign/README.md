# A Struct Is Wider Than Its Fields

**Level:** junior  
**Topic:** 10-advanced-topics

## Context

`Record` holds a one-byte flag and an eight-byte counter. Nine bytes of data, and `unsafe.Sizeof` reports sixteen. The compiler is not being wasteful: the counter has to start on an address the hardware can load it from in one go, so seven bytes of padding are inserted before it, and the struct's own size is rounded up so that an array of `Record` keeps every element aligned.

## Task

Implement `Layout` in [structalign.go](structalign.go):

1. Return the size of `Record`, its alignment, and the offset of its `Count` field.
2. Read the numbers from the type rather than hard-coding them.

## Examples

**Example 1:**

```
Input:  Layout()
Output: 16, 8, 8   (on a 64-bit build)
```

**Example 2:**

```
Input:  the alignment returned
Output: equal to unsafe.Alignof(int64(0))
```

**Example 3:**

```
Input:  size % align
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`unsafe.Sizeof` / `Alignof` / `Offsetof`** | Compile-time constants describing a type's layout; none of them reads memory. |
| 2 | **Struct alignment** | It is the alignment of the widest field, and the size is rounded up to a multiple of it. |
| 3 | **Padding** | The gap between `Flag` and `Count` is not storage you can use; reordering fields is how you shrink it. |

## Hint

Every number asked for has a function in `unsafe` that returns it.

## Validate

```bash
make verify
```
