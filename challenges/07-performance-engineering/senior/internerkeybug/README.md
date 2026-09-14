# The Interner That Merges Metrics

**Level:** senior  
**Topic:** 07-performance-engineering

## Context

Interning metric names cut the label allocations by two orders of magnitude, and then two dashboards started showing the same number. `http_requests_total` and `http_requests_failed` are different metrics; the interner disagrees, because it only ever looked at the start of the name.

## Task

Fix the single planted bug in [internerkeybug.go](internerkeybug.go):

1. Find and fix the one bug so distinct inputs intern to distinct strings.
2. Equal inputs must still return the same value and count once in `Len`.
3. The empty input must still work.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Intern("http_requests_total"), Intern("http_requests_failed"); Len()
Output: 2
```

**Example 2:**

```
Input:  Intern("http_requests_total") twice; Len()
Output: 1
```

**Example 3:**

```
Input:  InternAll(["alpha_one" "alpha_two" "alpha_one"])
Output: ["alpha_one" "alpha_two" "alpha_one"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **The key must identify the value** | A truncated or hashed key needs a full comparison behind it, or it is a collision generator. |
| 2 | **`string(b)` as a map key is free** | The compiler elides the copy for an inline lookup `m[string(b)]`; only a miss allocates. |
| 3 | **Deduplication that over-merges is corruption** | Under-merging costs memory; over-merging returns the wrong data. |

## Hint

Two names that share their first eight bytes get the same map entry.

## Validate

```bash
make verify
```
