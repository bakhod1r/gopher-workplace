# Edge Cache Warmer

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

After a deploy the edge cache is cold. A warmer walks the hot-key list and pre-loads each value from origin. The list comes from access logs, so the same key shows up many times — origin must be hit once per distinct key, and the concurrency has to stay under the limit origin will tolerate.

## Task

Implement the stubbed function in [cachewarmer.go](cachewarmer.go) so that:

1. Every distinct key is loaded exactly once, however often it repeats in `keys`.
2. At most `workers` loads run concurrently; `workers` of zero or less means one.
3. The result maps each key to the value `load` returned for it.
4. The returned map is never `nil`, even for an empty key list.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  keys: a,b workers 2, load = strings.ToUpper
Output: {a:A b:B}
```

**Example 2:**

```
Input:  keys: a,a,b workers 2, load = strings.ToUpper
Output: {a:A b:B}   (load called twice)
```

**Example 3:**

```
Input:  keys: (none) workers 4
Output: {}
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Fan-out / fan-in | One `jobs` channel splits work to N workers; one `results` channel funnels it back to a single map writer. |
| 2 | Who closes `results` | No single worker may close it. A closer goroutine does `wg.Wait()` then `close(results)`. |
| 3 | Deadlock by ordering | If the dispatcher waited for the workers before anyone drained `results`, every worker would block on send. Dispatch and wait in a goroutine; drain in the caller. |
| 4 | Map safety | Exactly one goroutine writes the map, so there is no lock and no race. |

## Hint

Dedupe first. Then: workers `range jobs` and send `{key, value}` on `results`; a separate goroutine feeds `jobs`, closes it, `wg.Wait()`s, and closes `results`; the caller `range`s `results` into the map.

## Validate

```bash
make verify
```
