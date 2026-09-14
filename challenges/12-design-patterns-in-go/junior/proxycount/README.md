# Counting Proxy

**Level:** junior  
**Topic:** 12-design-patterns-in-go — proxy

## Context

Nobody can say how often the catalogue service is actually called, or which keys
are hot. Changing the service itself is off the table — it is used from a dozen
places and its signature is frozen. Instead we slip a *proxy* in front of it: an
object that satisfies the same interface, forwards every call, and keeps a tally
on the way through. Callers never notice.

## Task

Implement the stub(s) in [proxycount.go](proxycount.go):

1. Give `CountingProxy` the fields it needs and implement `NewCountingProxy`.
2. Implement `Get` — count the call, forward it to the wrapped service, return
   what the service returned, unchanged.
3. Implement `Calls` (total calls) and `CallsFor` (calls for one exact key; a
   key never requested reports `0`).

The proxy must answer nothing itself: every `Get` reaches the subject. Two
proxies must not share counters.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  p := NewCountingProxy(ServiceFunc(func(k string) string { return "v:" + k }))
        p.Get("a")
Output: "v:a"
```

_Explanation:_ the proxy returns the subject's answer untouched.

**Example 2:**

```
Input:  p.Get("a"); p.Get("b"); p.Get("a"); p.Calls()
Output: 3
```

**Example 3:**

```
Input:  p.Get("a"); p.Get("b"); p.Get("a"); p.CallsFor("a"), p.CallsFor("zz")
Output: 2, 0
```

_Explanation:_ a key that was never asked for reports zero, not a missing entry.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern** | The proxy implements the same interface as its subject, so it substitutes for it invisibly. |
| 2 | **Interfaces** | `Service` is satisfied by any type with the right method set — the proxy included. |
| 3 | **Struct embedding vs a named field** | Holding `next Service` in a field keeps forwarding explicit and the counting mandatory. |
| 4 | **Pointer receivers** | Counters mutate the proxy, so `Get` must take `*CountingProxy` or the writes are lost. |
| 5 | **Maps** | A `map[string]int` reads as `0` for an absent key, which is exactly the `CallsFor` contract. |
| 6 | **Constructors** | Each `NewCountingProxy` call must build fresh state, or two proxies would share one tally. |

## Hint

The proxy is not a wrapper *around* the answer; it is a stand-in *for the
subject*. Its `Get` does two things and returns the second one's result.

## Validate

```bash
make verify
```
