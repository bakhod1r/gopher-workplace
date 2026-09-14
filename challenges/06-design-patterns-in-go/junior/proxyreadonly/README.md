# Read-Only Proxy

**Level:** junior  
**Topic:** 06-design-patterns-in-go — proxy

## Context

The reporting service needs the live configuration store, but it must never be
able to change it — a stray `Set` from a report job once wiped a production key.
Handing reporting a *copy* is wrong (it would go stale), and adding a permission
flag to `MapStore` would push policy into storage. Instead we hand it a
**protection proxy**: the same `Store` interface, reads forwarded to the real
store, writes refused at the door.

## Task

Implement the stub(s) in [proxyreadonly.go](proxyreadonly.go):

1. Give `ReadOnly` its field(s) and implement `NewReadOnly`.
2. Implement `Get` — forward to the wrapped store, return its result unchanged,
   including the `("", false)` miss.
3. Implement `Set` and `Delete` — return `ErrReadOnly` and do **not** touch the
   subject, whatever the key is and whether or not it exists.

The proxy reads the *live* subject: a write made directly on the subject must be
visible through the proxy afterwards.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  s := NewMapStore(); s.Set("a", "1"); p := NewReadOnly(s)
        p.Get("a")
Output: "1", true
```

**Example 2:**

```
Input:  p.Set("a", "9")
Output: ErrReadOnly      // and s.Get("a") is still "1", true
```

_Explanation:_ refusing means the subject is never called, not that the call is
undone afterwards.

**Example 3:**

```
Input:  p.Delete("absent")
Output: ErrReadOnly
```

_Explanation:_ deleting a missing key is harmless on the subject, but the proxy
still refuses — the policy is on the method, not on the outcome.

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Proxy pattern (protection proxy)** | Same interface, narrowed powers: the proxy decides which calls the subject ever sees. |
| 2 | **Interfaces** | `ReadOnly` must implement all three methods to still be a `Store` — including the ones it refuses. |
| 3 | **Sentinel errors** | `ErrReadOnly` is a package-level `errors.New` value compared with `errors.Is`, not a string. |
| 4 | **Multiple return values** | Forwarding `(string, bool)` means returning the subject's pair as-is, miss included. |
| 5 | **Pointers vs copies** | Holding the subject means later writes are visible; copying its map would freeze a snapshot. |
| 6 | **Zero values** | The refused path returns the zero `string` and `false` naturally — no special "unset" marker. |

## Hint

A refused method still has to exist, and it is the shortest one in the file: it
never mentions the subject at all.

## Validate

```bash
make verify
```
