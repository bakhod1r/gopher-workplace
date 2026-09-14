# Paged Export Fetcher

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

A data export is paged behind opaque cursors. The exporter fetches the pages concurrently with a small worker pool — the upstream API will not tolerate more — and assembles the bodies back into cursor order for the output file.

Exports with more pages than workers come out with holes in them.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [exportcursor.go](exportcursor.go) so that:

1. Every cursor is fetched exactly once.
2. The bodies are returned in cursor order, whatever order the workers finish in.
3. No page is missing from the result.
4. An empty cursor list returns `nil`; `workers` of zero or less means one.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  cursors c1,c2,c3 workers 2, fetch = ToUpper
Output: [C1 C2 C3]
```

**Example 2:**

```
Input:  cursors c1 workers 4
Output: [C1]
```

**Example 3:**

```
Input:  no cursors
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Sends and receives must balance | The pool sends one page per *cursor*; the collector must receive exactly that many. |
| 2 | Workers ≠ work items | The worker count bounds concurrency; it says nothing about how many results exist. |
| 3 | Buffered results hide the loss | With a buffer this large, the unreceived pages sit in the channel and nothing blocks or complains. |
| 4 | Zero values as silent corruption | A missing page is an empty string in the middle of an export file, not an error. |

## Hint

Count the sends the workers make in total. Now read the bound of the collection loop.

## Validate

```bash
make verify
```
