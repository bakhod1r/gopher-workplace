# Every Profile Says All The Time Is In malloc

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The flame graph has one enormous frame. Three different modules export a function with that name, and the symbol cache has interned them as one entry, so every sample from any of them is attributed to whichever module was resolved first. The totals are right; the attribution is not.

## Task

Fix the single planted bug in [symbolcachekeybug.go](symbolcachekeybug.go):

1. Find and fix the one bug so symbols are identified by module and name together.
2. Resolving the same symbol again must return the same id and must not grow the cache.
3. Two frames at different offsets inside one function must stay one symbol.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Resolve({"libc.so","malloc",0x20}); Resolve({"app","malloc",0x40})
Output: two different ids, Len() == 2
```

**Example 2:**

```
Input:  Resolve({"app","main.run",0x10}) twice
Output: the same id, Len() == 1
```

**Example 3:**

```
Input:  Resolve({"app","main.run",0x10}); Resolve({"app","main.run",0x9c})
Output: the same id
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Identity vs. label** | A name is a label; identity is the smallest set of fields that never collides. |
| 2 | **Interning contracts** | An interner must map equal things together and unequal things apart — both halves are load-bearing. |
| 3 | **Struct map keys** | A comparable struct key compares field by field and needs no concatenated string, so a hit allocates nothing. |

## Hint

Count the fields that go into the key against the fields that make two symbols different.

## Validate

```bash
make verify
```
