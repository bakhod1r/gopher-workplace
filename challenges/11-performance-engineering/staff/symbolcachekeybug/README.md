# The Symbol Cache That Confuses Two Modules

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

Symbolising collected stacks is the expensive half of rendering a profile, so the resolver memoises every program counter it has already looked up. It was validated against a single-binary profile and shipped. Once the collector started reporting frames from the shared runtime object as well, the flame graph began attributing runtime frames to application functions — always the application function at the same distance into its own module.

## Task

Fix the single planted bug in [symbolcachekeybug.go](symbolcachekeybug.go):

1. Make the memo key identify a program counter uniquely across all loaded modules.
2. Repeated lookups of the same pc must still be served from the cache, so `Stats` reports one miss and the rest hits.
3. A hundred thousand interleaved counters from two modules must each resolve to their own module's function.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  one module at base 0x400000, Resolve(0x400012)
Output: "app.serve"
```

**Example 2:**

```
Input:  Resolve(0x400012) then Resolve(0x900012), two modules loaded
Output: "app.serve" then "runtime.gopark"
```

**Example 3:**

```
Input:  Resolve of the same pc ten times
Output: Stats() => hits 9, misses 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Cache key identity** | A key must be unique over everything the cached value depends on — here, the module as well as the offset. |
| 2 | **Module base addresses** | Offsets are only meaningful relative to a base; two modules both have code at offset 0x12. |
| 3 | **Silent cache collisions** | A colliding key never errors. It returns a confident, wrong answer, and only shows up at scale. |

## Hint

The lookup depends on both the module and the offset. Ask what the key depends on.

## Validate

```bash
make verify
```
