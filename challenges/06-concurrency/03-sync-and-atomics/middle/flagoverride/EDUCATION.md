# Layered Feature Flag Resolution

## Intuition

There is no single "best" synchronisation primitive; there is only a best match for an access pattern. This puzzle puts three patterns side by side so the differences are impossible to miss.

The kill switch is **one word, read by everyone, written by almost nobody** — `atomic.Bool`, a plain load with no memory traffic beyond the read itself. The overrides are **many independent keys, read and written by many goroutines** — the exact workload `sync.Map` was added to the standard library for, since disjoint keys never contend. The defaults are **a small map, overwhelmingly read** — a classic `RWMutex`.

Resolution then reads as a precedence chain, cheapest and most authoritative first: kill switch, override, default.

## Approach

1. `NewFlags`: allocate a map of the right size and copy each entry from `defaults` (which may be nil — ranging over nil is fine).
2. `Enabled`: `lookups.Add(1)`; `if f.kill.Load() { return false }`; `if v, ok := f.overrides.Load(overrideKey(flag, user)); ok { return v.(bool) }`; then `RLock`/`defer RUnlock` and `return f.defaults[flag]` — a missing key yields `false`, which is the correct "unknown flags are off".
3. `SetOverride`: `f.overrides.Store(overrideKey(flag, user), on)`.
4. `ClearOverride`: `_, existed := f.overrides.LoadAndDelete(key); return existed`.
5. `KillSwitch`: `f.kill.Store(on)`.

## Solution

```go
func NewFlags(defaults map[string]bool) *Flags {
	f := &Flags{defaults: make(map[string]bool, len(defaults))}
	for name, on := range defaults {
		f.defaults[name] = on
	}
	return f
}

func (f *Flags) Enabled(flag, user string) bool {
	f.lookups.Add(1)
	if f.kill.Load() {
		return false
	}
	if v, ok := f.overrides.Load(overrideKey(flag, user)); ok {
		return v.(bool)
	}
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.defaults[flag]
}

func (f *Flags) SetOverride(flag, user string, on bool) {
	f.overrides.Store(overrideKey(flag, user), on)
}

func (f *Flags) ClearOverride(flag, user string) bool {
	_, existed := f.overrides.LoadAndDelete(overrideKey(flag, user))
	return existed
}

func (f *Flags) KillSwitch(on bool) {
	f.kill.Store(on)
}
```

## Walkthrough

`newui` defaults to `true`, and support pins it off for `u1`:

- `Enabled("newui", "u1")`: kill switch is false; `overrides.Load("newui\x00u1")` returns `(false, true)` — present, value false — so the answer is `false`.
- `Enabled("newui", "u2")`: the same lookup returns `(nil, false)` — *absent* — so it falls through to the read lock and returns the default `true`.

That pair is why the `ok` result matters. If you wrote `v, _ := f.overrides.Load(key); if v != nil {…}` you would still be right, but `if v.(bool)` alone collapses "overridden off" into "no override" and `u1` gets the feature anyway.

In the concurrent test, eight support goroutines write 240 distinct override keys while thirty-two readers resolve `stable-user` — a key nobody writes. Every one of those 1,920 lookups must return `true`, and the test asserts the exact count. Because the readers' key is disjoint from every writer's key, `sync.Map` lets them proceed with no contention at all; the same workload on one `RWMutex` would have readers blocking behind every single `Store`.

The kill-switch test flips the global flag a hundred times under twenty-four concurrent readers. Readers may see `true` or `false` depending on timing — both are correct — but the *race detector* must stay silent, which it only does because the flag is an atomic rather than a plain `bool`.

## Pitfalls

- **A plain `bool` for the kill switch.** It usually "works" and is a data race; `-race` fails the build.
- **Storing the caller's defaults map** instead of copying it. The caller can then mutate your map from outside the `RWMutex` — a race you cannot see in your own code.
- **Concatenating the key as `flag + user`.** `"news" + "letter"` and `"new" + "sletter"` collide. Use a separator that cannot appear in either component.
- **Checking the default before the override.** The precedence is inverted and support's pins stop working.
- **Holding the `RWMutex` across the `sync.Map` access.** It serialises the layer that was chosen specifically to avoid a lock.
- **Using `sync.Map` for the defaults too.** It is slower than a plain map under a read lock when the key set is small and stable — `sync.Map` earns its keep on key churn and disjointness, not on "it is concurrent".
- **Counting `Overrides()` with a length field you maintain by hand.** `Store` on an existing key is not an insert; the count drifts. `Range` is the honest answer.
