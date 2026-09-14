# Symbols Disappear From The Table Once It Outgrows Its First Size

## Intuition

A slot index is not a property of the key, it is `hash(k) & (size-1)`. Doubling the table changes the mask, so it changes where the key belongs. Copying the arrays across preserves indices and therefore preserves exactly the wrong thing: each entry now sits at an address that no lookup for that key will ever visit.

## Approach

1. Walk the old occupancy bitmap.
2. For each occupied slot, find the key's slot in the *new* table and write it there.
3. Count the entries as they are placed.

## Solution

```go
for i, u := range oldUsed {
	if u {
		j := m.slot(oldKeys[i])
		m.used[j] = true
		m.keys[j] = oldKeys[i]
		m.vals[j] = oldVals[i]
		m.n++
	}
}
```

`m.slot` already probes the new arrays, since they were installed before the loop runs.

## Walkthrough

Roughly half the keys survive by accident: a key whose low bits put it below the old size lands on the same index in the new table, so the first doubling loses about half the entries and the symptom reads like partial corruption rather than a rehash bug. `Len` also stays right, which removes the most obvious signal.

`TestEveryKeySurvivesGrowth` inserts 500 keys into a table that starts with eight slots and reads all of them back. `TestTableStaysSparseAtScale` adds the dial: 200,000 inserts under a three-second ceiling, plus a check that the table really is kept below the 3/4 load factor, because the alternative failure mode — never growing — turns every lookup into a linear scan.

## Pitfalls

- Rehashing into the old arrays, so entries collide with the ones not yet moved.
- Forgetting to reset `n` before re-inserting, or resetting it and then not counting.
- Deleting by clearing `used`, which breaks every probe path that runs through the cleared slot; open addressing needs a tombstone.
