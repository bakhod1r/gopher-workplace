# Validate Before You Start

**Level:** junior  
**Topic:** 06-design-patterns-in-go — fail fast

## Context

The service used to discover bad configuration the slow way: it booted, opened a
listener, spun up workers, and only then blew up on the first request because the
endpoint was `http://` instead of `https://`. Fail fast says the opposite — check
the whole configuration at start-up, before anything is built, and report *all* of
it so an operator fixes one deployment instead of four.

## Task

Implement the stub in [failfastvalidate.go](failfastvalidate.go):

`Validate` checks four rules and returns `nil` when the configuration is good.
When it is not, it returns one error joining every rule that failed, in field
order, so `errors.Is(err, ErrBadPort)` answers "did the port rule fail?".

| Field | Rule | Sentinel |
|---|---|---|
| `Name` | not empty | `ErrMissingName` |
| `Port` | `1 <= Port <= 65535` | `ErrBadPort` |
| `Workers` | `Workers >= 1` | `ErrNoWorkers` |
| `Endpoint` | starts with `https://` | `ErrBadEndpoint` |

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  Config{Name: "api", Port: 8080, Workers: 4, Endpoint: "https://api.internal"}
Output: nil
```

**Example 2:**

```
Input:  Config{Name: "", Port: 8080, Workers: 4, Endpoint: "https://api.internal"}
Output: err where errors.Is(err, ErrMissingName)
```

**Example 3:**

```
Input:  Config{Name: "", Port: 0, Workers: 0, Endpoint: "ftp://x"}
Output: one error matching all four sentinels, listed name, port, workers, endpoint
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Fail fast** | Validate everything the caller gave you before you build, connect, or write anything. |
| 2 | **Sentinel errors** | Package-level `errors.New` values give callers something stable to compare against. |
| 3 | **`errors.Join`** | Joins several errors into one whose `errors.Is` matches each of them; joining zero errors returns `nil`. |
| 4 | **Aggregation vs short-circuit** | Returning on the first bad field hides the other three; collecting them costs one slice. |
| 5 | **Boundary conditions** | `1` and `65535` are valid ports; `0` and `65536` are not. Test the edges, not the middle. |
| 6 | **String prefixes** | `strings.HasPrefix` is the check; an empty endpoint fails it too, which is what you want. |

## Hint

Collect into a `[]error`, then hand the whole slice to `errors.Join` — it already
returns `nil` when the slice is empty.

## Validate

```bash
make verify
```
