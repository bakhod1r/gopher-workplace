# A Pool Entry Must Come Back Empty

**Level:** senior
**Topic:** 10-advanced-topics / 10-advanced-topics

## Context

A template renderer borrows a `strings.Builder` from a pool for every response. Under load, responses start arriving with another request's rows glued to the front — and only under load, because an unloaded pool always hands back a fresh buffer.

## Task

Fix the single planted bug in [scratchreuse.go](scratchreuse.go):

1. Return the rows joined with a trailing newline after each.
2. Every call must produce only its own rows, however many calls came before.
3. Keep using the pool — do not replace it with a fresh builder per call.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  Render([]string{"a","b"})
Output: "a\nb\n"
```

**Example 2:**

```
Input:  Render([]string{"x"}) twice
Output: "x\n" both times
```

_Explanation:_ The second call must not see the first call's bytes.

**Example 3:**

```
Input:  Render(nil)
Output: ""
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pooled object state** | sync.Pool returns whatever was put in; it does not zero anything. |
| 2 | **Reset on borrow** | Resetting after Get is robust; resetting only before Put trusts every future code path. |
| 3 | **Load-dependent bugs** | An idle pool always allocates fresh, so the bug hides until traffic arrives. |

## Hint

A pooled object arrives dirty. Ask what state it must be in before the first write.

## Validate

```bash
make verify
```
