# Swap The Whole Config At Once

**Level:** staff
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

Config is reloaded a few times an hour and read on every request. A mutex around the map makes every request contend for a lock that is almost never held for writing.

## Task

Implement [cowconfig.go](cowconfig.go):

1. Read `key` from the current snapshot, reporting whether it was present.
2. Return `"", false` when no snapshot has been published yet.
3. Take no locks and allocate nothing on the read path; stay race-free under `-race`.

Replace the stub body in [cowconfig.go](cowconfig.go) with a working implementation.

## Examples

**Example 1:**

```
Input:  Get before any Set
Output: "", false
```

**Example 2:**

```
Input:  Set({"a":"1"}); Get("a")
Output: "1", true
```

**Example 3:**

```
Input:  Set({"b":"2"}); Get("a")
Output: "", false
```

_Explanation:_ The whole map is replaced, not merged.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Copy-on-write** | Writers build a new value; readers see the old one until the pointer swaps. |
| 2 | **atomic.Pointer** | A typed, race-free pointer swap that costs a plain load on the read side. |
| 3 | **Immutable snapshots** | Nobody writes a published map, so unsynchronised reads of it are safe. |

## Hint

`Load` can return nil before the first `Store` — that is the empty case.

## Validate

```bash
make verify
```
