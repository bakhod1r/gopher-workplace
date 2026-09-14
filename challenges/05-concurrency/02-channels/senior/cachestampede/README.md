# Cache Warm Pass

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

After a deploy, a warm pass loads the hot keys and streams the entries to whoever asked for the warm-up. Callers range over the returned channel and then carry on with startup. A pass with nothing to warm is perfectly normal — an empty hot-key list on a fresh tenant, for example.

Tenants with no hot keys never finish starting up.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [cachestampede.go](cachestampede.go) so that:

1. Each distinct key is loaded once and streamed in order.
2. The returned channel is closed at the end of every pass.
3. A pass with no keys closes the channel immediately.
4. Callers can always range to completion.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  keys a,b, load = ToUpper
Output: {a A} {b B}, then closed
```

**Example 2:**

```
Input:  keys a,a,b
Output: {a A} {b B}, then closed
```

**Example 3:**

```
Input:  no keys
Output: an immediately closed channel
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Every exit path must close | An early `return` placed *before* the `defer` skips it entirely — deferred cleanup only covers what runs after registration. |
| 2 | `defer` registration order | `defer close(out)` is a statement, not a declaration; nothing before it is protected. |
| 3 | The empty case is a real case | "Nothing to do" still owes the consumer an end-of-stream. |
| 4 | Hang, not crash | A missing close never panics; it shows up as a caller that simply stops. |

## Hint

Which lines execute when `keys` is empty, and which of them closes anything?

## Validate

```bash
make verify
```
