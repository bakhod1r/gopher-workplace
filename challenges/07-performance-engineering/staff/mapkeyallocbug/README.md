# The Composite Key That Allocates Per Lookup

**Level:** staff  
**Topic:** 11-performance-engineering

## Context

The routing table is consulted once per request to find the node that owns a region and shard. It is a map lookup, so it was never expected to show up in a profile — yet the allocation profile puts it near the top, ahead of request decoding. The map is fine; the key is the problem.

## Task

Fix the single planted bug in [mapkeyallocbug.go](mapkeyallocbug.go):

1. Find and fix the one bug so building the composite key does not cost an allocation on the request path.
2. The key format is part of the contract and must stay exactly `"<region>|<shard>"`.
3. `Lookup` must allocate nothing, on a hit and on a miss alike.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Key("eu-west", 3)
Output: "eu-west|3"
```

**Example 2:**

```
Input:  t.Put("eu-west", 3, 7); t.Lookup("eu-west", 3)
Output: 7, true
```

**Example 3:**

```
Input:  AllocsPerRun over one Lookup on a warm table
Output: 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **What `fmt.Sprintf` costs** | Reflection over an `[]any` of boxed arguments, plus the buffer the result is built in. |
| 2 | **`strconv` versus `fmt`** | `strconv.Itoa` does one job with no interface values involved. |
| 3 | **Concatenation in a map index** | The compiler can look a concatenated key up without materialising the string at all. |
| 4 | **`testing.AllocsPerRun`** | An exact integer ceiling, measured after a warm-up, is what turns "feels fast" into a test. |

## Hint

The key is two pieces of text joined by a separator; formatting is one way to produce that, and not the cheap one.

## Validate

```bash
make verify
```
