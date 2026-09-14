# Layered Feature Flag Resolution

**Level:** middle  
**Topic:** 06-concurrency → 03-sync-and-atomics

## Context

Feature flag resolution runs on every request, and the answer comes from three layers with completely different access patterns:

- a **global kill switch** an on-call engineer flips during an incident — read on every call, written twice a year;
- **per-user overrides** support staff set for individual accounts — a large set of disjoint keys, read constantly, written continuously;
- the **rollout defaults** — a small map replaced during a deploy, read on every miss.

Reaching for one mutex for all three is the mistake. Each layer gets the primitive its pattern deserves: `atomic.Bool`, `sync.Map`, and `RWMutex`. Choosing correctly *is* the exercise.

## Task

Implement the exported function(s) in [flagoverride.go](flagoverride.go) so that:

1. `NewFlags` copies the caller's defaults map — never stores the caller's map.
2. `Enabled` counts the lookup, returns `false` if the kill switch is on, then checks `overrides` for `overrideKey(flag, user)`, and finally falls back to `defaults` under the read lock. An unknown flag is off.
3. `SetOverride` stores into the `sync.Map`; `ClearOverride` uses `LoadAndDelete` and reports whether an override existed.
4. `KillSwitch` stores into the `atomic.Bool`.

`overrideKey` is provided.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  f := NewFlags(map[string]bool{"newui": true}); f.Enabled("newui", "u1")
Output: true
```

**Example 2:**

```
Input:  f.SetOverride("newui", "u1", false); f.Enabled("newui", "u1"), f.Enabled("newui", "u2")
Output: false, true   // the override is per-user
```

**Example 3:**

```
Input:  f.KillSwitch(true); f.Enabled("newui", "u1")
Output: false   // the kill switch outranks everything
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Pick the primitive per access pattern** | Atomic for a single word, `sync.Map` for disjoint keys, `RWMutex` for a small shared map. |
| 2 | **sync.Map's niche** | Built for many keys touched by many goroutines, and for `LoadAndDelete`-style key churn. |
| 3 | **Composite keys** | Two-dimensional state in a flat map needs a separator that cannot appear in either part. |
| 4 | **Precedence order** | Cheapest and most authoritative check first — the kill switch short-circuits everything. |
| 5 | **Copy the caller's map** | Storing it lets the caller mutate your state from outside every lock. |

## Hint

`sync.Map` returns `any`, so an override comes back as `v.(bool)` — and `ok` from `Load` is what distinguishes "overridden to false" from "not overridden at all". Do not collapse those two into one.

## Validate

```bash
make verify
go test -race ./...
```
