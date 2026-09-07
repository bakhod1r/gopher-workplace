# Market Feed Failover

**Level:** senior
**Topic:** 06-concurrency → 02-channels

## Context

The pricing service subscribes to a primary market feed and keeps a standby subscription from a second vendor. Ticks are read from the primary until that feed ends; the reader then switches to the standby and keeps going until it too is exhausted.

The reader currently produces nothing at all and never returns.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [failoverswitch.go](failoverswitch.go) so that:

1. Ticks are read from the primary feed first, in order.
2. When the primary closes, reading continues on the standby.
3. When both feeds are exhausted the function returns everything it read.
4. The reader never blocks on a channel that cannot deliver.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  primary t1,t2  standby t3
Output: [t1 t2 t3]
```

**Example 2:**

```
Input:  primary (closed, empty)  standby t3
Output: [t3]
```

**Example 3:**

```
Input:  primary t1  standby (closed, empty)
Output: [t1]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | The nil channel | A receive from a nil channel blocks forever — it is never ready, never closed, and never errors. |
| 2 | Declaration vs. initialisation | `var active <-chan string` is a *nil* channel, not the primary feed. The type is right and the value is useless. |
| 3 | Deliberate nil-ing | The same property is used on purpose one line down: `spare = nil` marks the standby as spent. |
| 4 | Comma-ok as the switch | `ok == false` is the failover trigger; without it a closed feed would deliver zero values forever. |

## Hint

Follow `active` from its declaration to its first use. What is it actually holding when the first receive executes?

## Validate

```bash
make verify
```
