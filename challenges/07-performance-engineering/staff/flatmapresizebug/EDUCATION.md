# The Table That Forgot Where Its Keys Live

## Intuition

In an open-addressed table there is no separate index: a key's slot *is* its address, and that address is `hash(key) % len(slots)`. Change `len(slots)` and every address changes. `copy` moves the bytes and keeps them at the same offsets, which is exactly the one thing that must not happen — the entries end up sitting at positions the new modulus will never probe.

## Approach

1. Walk the old slot array.
2. For each slot that was in use, insert its key and value into the new table through the normal insert path, so the new modulus decides where it goes.
3. Let `insert` maintain `n`; do not count entries by hand.

## Solution

```go
for i := range old {
	if old[i].used {
		m.insert(old[i].key, old[i].val)
	}
}
```

## Walkthrough

The table starts with 8 slots and grows when the load factor would pass 3/4, so the first six keys never trigger a resize — that is why `TestBelowTheResizeThreshold` passes with the bug present.

Add a seventh key and `grow` runs. Say `"k3"` hashed to 5 in the 8-slot table. `copy` leaves it at index 5 of the 16-slot table, but `Get("k3")` now probes from `hash("k3") % 16`, which is either 5 or 13. If it is 13, the probe reads slot 13, finds `used == false`, and reports not found. A later `Add("k3", 1)` takes the same path and writes a *second* `"k3"` entry at 13, so `Len` climbs past the number of distinct keys and `Sum` splits one frame's time across two rows.

At 100000 keys the table resizes fifteen times and roughly half the keys are stranded after each one, which is what `TestScaleToOneHundredThousandKeys` reports.

## Pitfalls

- Keeping the `copy` and adding a rehash pass afterwards: the copied entries are still sitting in the new table, so the rehash inserts duplicates rather than moving anything.
- Growing without resetting `n` and letting `insert` increment it again: `n` ends up doubled and the next resize threshold fires at the wrong time.
- "Just make the initial table big enough": it delays the first resize, it does not remove it, and the failure returns on the first profile larger than the guess.
