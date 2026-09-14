# Table Snapshot Reader

## Intuition

Setting a channel variable to nil is how you tell a `select` loop "this source will never produce again". That is true exactly once per source — when its close is observed. Doing it after a *successful* read throws the rest of the source away.

## Approach

1. Read the archive arm: it nils only inside `if !ok`.
2. Read the live arm: it nils inside `!ok` *and* after every successful row.
3. Delete the second one.

## Solution

```go
		case row, ok := <-live:
			if !ok {
				live = nil
				continue
			}
			rows = append(rows, row)
			// CHANGE CODE BELOW THIS LINE
			// CHANGE CODE ABOVE THIS LINE
```

## Walkthrough

With a hundred rows in the write-ahead log, the buggy merge reads `l0`, immediately nils the live arm, and spends the rest of the loop draining only the archive. The snapshot comes back missing 99 rows — no panic, no hang, no error, just a silently incomplete answer that downstream sorting will happily accept. With the premature nil removed, the live arm stays selectable until its close is observed, and both sources drain fully before the loop condition goes false.

## Pitfalls

- Nil-ing on `len(rows) == cap` or any other heuristic: the only correct trigger is the closed channel.
- Removing the nil in the `!ok` branch too: a closed channel is always ready, so the loop spins for ever and never terminates.
- Replacing the nils with a pair of booleans and keeping both arms live: receiving from a closed channel then floods the result with empty rows.
- Draining `live` fully before touching `archive`, which is correct in output and stalls whenever one reader is slow.
