# Fleet Heartbeat Deadline

**Level:** middle
**Topic:** 06-concurrency → 02-channels

## Context

The fleet monitor keeps one goroutine per device that waits for the next heartbeat. A device that goes quiet must be marked unreachable within the SLA, so every wait carries a deadline; the health scraper also calls the same helper with a zero budget to poll without blocking the scrape.

## Task

Implement the stubbed function in [deviceheartbeat.go](deviceheartbeat.go) so that:

1. A heartbeat that arrives inside the budget is returned with `true`.
2. When the budget elapses first, return `"", false`.
3. A closed `beats` stream returns `"", false` — never a phantom empty device ID.
4. A `within` of zero or less checks the stream once and returns immediately.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  beats: dev-7 waiting, within 1s
Output: "dev-7", true
```

**Example 2:**

```
Input:  beats: empty and open, within 20ms
Output: "", false
```

**Example 3:**

```
Input:  beats: closed, within 1s
Output: "", false
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Timeout arm in `select` | `time.NewTimer(d).C` is just another channel; racing it against the data channel is the whole idiom. |
| 2 | `Timer.Stop` | Returning early leaves an armed timer holding a runtime entry until it fires — `defer timer.Stop()` releases it. |
| 3 | Comma-ok vs. timeout | A closed channel is *always* ready; without comma-ok you would report an endless stream of empty IDs. |
| 4 | `default` as a zero timeout | With no time to spare there is nothing to wait on, so the poll arm is `default`, not a 0-duration timer. |

## Hint

Handle `within <= 0` with a `select` that has a `default`. Otherwise build a `time.NewTimer`, `defer timer.Stop()`, and `select` over `beats` (comma-ok) and `timer.C`.

## Validate

```bash
make verify
```
