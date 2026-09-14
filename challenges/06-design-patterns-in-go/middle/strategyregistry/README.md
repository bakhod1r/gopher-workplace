# Strategy Registry

**Level:** middle  
**Topic:** 12-design-patterns-in-go — strategy

## Context

The compression algorithm arrives as a string in a config file. Turning that string
into behaviour with a `switch` scattered through the codebase means every new codec
touches every call site. A registry keeps the mapping in one place: register at
start-up, look up by name at run time.

## Task

Implement the stub(s) in [strategyregistry.go](strategyregistry.go):

1. Choose the `Registry` field(s), and implement `NewRegistry`.
2. Implement `Register`: reject an empty name (`ErrEmptyName`), a nil strategy
   (`ErrNilStrategy`), and a name already taken (`ErrDuplicate`) — a rejected
   registration must change nothing.
3. Implement `Get` (`ErrUnknownStrategy` when absent), `Names` (sorted), and
   `Apply`, which resolves the name and runs the strategy, returning `nil` data
   on failure.

Two registries must be fully independent.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
r.Register("upper", upper)
r.Apply("upper", []byte("hi"))
Output: "HI", nil
```

**Example 2:**

```
Input:  r.Apply("nope", []byte("hi"))
Output: nil, ErrUnknownStrategy
```

**Example 3:**

```
r.Register("zstd", …); r.Register("gzip", …); r.Register("none", …)
r.Names()
Output: ["gzip", "none", "zstd"]
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Strategy pattern** | Behaviour selected by data at run time, with the selection table separated from the algorithms. |
| 2 | **Maps of functions** | `map[string]Compress` is the whole dispatch mechanism — no interfaces or type switches needed. |
| 3 | **Comma-ok lookup** | `v, ok := m[k]` distinguishes "registered" from "registered as nil", which the error cases depend on. |
| 4 | **Sentinel errors** | Callers branch with `errors.Is`, so each failure mode gets its own value. |
| 5 | **Map iteration order** | Go randomises it, so `Names` must sort explicitly — a passing unsorted run is luck. |
| 6 | **Guarding registration** | Validating before writing keeps a failed `Register` from half-updating the registry. |

## Hint

`Apply` should not re-implement the lookup — it already exists.

## Validate

```bash
make verify
```
