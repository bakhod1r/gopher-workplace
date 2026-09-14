# Order Book Top-of-Book Pair

**Level:** staff
**Topic:** 05-concurrency → 03-sync-and-atomics

## Context

The exchange feed goroutine republishes the top of book — bid and ask together — thousands of times a second. The pricing engine reads the spread from many goroutines. The writer takes the book's mutex; the read path was left lock-free "because two aligned int64 reads cannot tear".

The engine occasionally prices a spread of minus a million, and `-race` flags the type.

## Task

Find and fix the **single** defect between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [orderbookpair.go](orderbookpair.go) so that:

1. `Spread` returns `ask - bid` for the current top of book.
2. A reader never mixes the bid of one quote with the ask of another.
3. 100_000 quote updates with a reader per core are race-free under `-race`.
4. `Spread` still allocates nothing.

Do **not** change the function signatures or the tests.

## Examples

**Example 1:**

```
Input:  zero value
Output: 0
```

**Example 2:**

```
Input:  Quote(100, 110)
Output: 10
```

**Example 3:**

```
Input:  Quote(100,110) then Quote(2000,2001)
Output: 1
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | A lock protects an invariant, not a field | The invariant here is "bid and ask come from the same quote" — it spans two words, so the reader needs the lock too. |
| 2 | One-sided locking is not locking | Mutual exclusion requires *both* parties to participate; a writer alone excludes nobody. |
| 3 | Per-word atomicity is not enough | Even if each read were atomic, two separate reads can straddle an update. |
| 4 | `-race` proves it | Unsynchronised reads concurrent with locked writes are reported as data races. |

## Hint

Ask what `b.mu` is protecting, then list every goroutine that touches the fields it protects.

## Validate

```bash
make verify
```
