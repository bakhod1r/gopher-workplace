# Defaults Last

**Level:** senior  
**Topic:** 12-design-patterns-in-go — functional options

## Context

Every cache in the service comes out with 1024 entries and a one-minute TTL, no
matter what the call site asks for. Ops noticed when a cache configured for
`WithMaxSize(64)` kept 1024 sessions alive. `New()` alone looks right — which is
exactly why this survived review.

## Task

Exactly one bug lives between the `// CHANGE CODE BELOW THIS LINE` and
`// CHANGE CODE ABOVE THIS LINE` markers in
[optdefaultorderbug.go](optdefaultorderbug.go). Find it and fix it.

An option must win over a default **including when it sets a field to its zero
value**: `WithMaxSize(0)` means unbounded, not "unset".

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  New(WithMaxSize(10))
Want:   Cache{Name: "cache", MaxSize: 10, TTL: 1m, Evict: true}
Got:    Cache{Name: "cache", MaxSize: 1024, TTL: 1m, Evict: true}
```

**Example 2:**

```
Input:  New(WithoutEviction())
Want:   Evict == false
Got:    Evict == true
```

**Example 3:**

```
Input:  New()
Output: Cache{Name: "cache", MaxSize: 1024, TTL: 1m, Evict: true}   // already correct
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Functional options** | Defaults are the starting point, not a post-processing step; whichever runs last wins. |
| 2 | **Zero value vs unset** | Go cannot distinguish "0 because the caller asked" from "0 because nobody wrote it" — so ordering, not zero-checking, is the fix. |
| 3 | **Order of mutation** | Options are replayed writes; the sequence *is* the semantics. |
| 4 | **Boolean options** | `WithoutEviction` sets `false`, which any "fill in the blanks if zero" default pass will happily undo. |
| 5 | **Test design** | `New()` passing tells you nothing about ordering — only a configured call does. |

## Hint

A "fill in the fields that are still zero" default pass looks like it fixes this.
`New(WithMaxSize(0))` says otherwise.

## Validate

```bash
make verify
```
