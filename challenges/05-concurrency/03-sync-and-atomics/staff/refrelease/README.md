# Ref Release

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics
**Mode:** debugging — one planted defect

## Context

A pooled network buffer is shared by the reader, the parser and the writer. Whoever lets go last returns it to the pool — exactly once. Returning it twice hands the same buffer to two owners, and the damage surfaces much later and somewhere else: one request reading another request's bytes.

The code in [refrelease.go](refrelease.go) compiles, uses atomics for the count and recycles correctly when holders release one at a time. Exactly one defect is planted, between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers.

## Task

Find and fix the single defect in `Release` so that:

1. Recycling happens on the release that drops the count to zero, and not before.
2. It happens exactly once per buffer, even when the last two holders release simultaneously.
3. `Refs()` ends at 0.
4. 20_000 rounds of a simultaneous final release recycle exactly 20_000 times.
5. Do not change the signature or the tests.

Change only the code between the markers. Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
b := NewBuffer(recycle); b.Release()             => recycled once
```

**Example 2:**

```
b.Retain(); b.Release(); b.Release()             => recycled once, on the second
```

**Example 3:**

```
16 holders releasing at once                     => recycled once
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **`Add` returns the new value** | That return is the only reading of the counter that belongs to *your* decrement. |
| 2 | **Re-loading loses the claim** | Between `Add` and `Load` another goroutine can decrement too — both then read zero. |
| 3 | **Exactly-once from a counter** | The holder whose `Add` returned 0 is the unique last one; that is the whole protocol. |
| 4 | **Double-free is delayed damage** | Nothing fails at the moment it happens; the corruption appears in a later, unrelated request. |

## Hint

Two holders call `Release` together. Both `Add(-1)`, and then both call `Load`. What does each of them see?

## Validate

```bash
make verify
go test -race ./...
```
