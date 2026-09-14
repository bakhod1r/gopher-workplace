# Bytes, Runes, And The Difference Between Them

**Level:** junior  
**Topic:** 10-advanced-topics

## Context

`len(s)` on a string counts bytes. For ASCII that happens to equal the number of characters, which is how a truncation bug ships: the first non-ASCII input cuts a multi-byte rune in half and the output gets a replacement character. Counting characters is a separate operation, and it costs a scan.

## Task

Implement `Measure` in [runelen.go](runelen.go):

1. Return the byte length of `s`.
2. Return the rune count from `utf8.RuneCountInString`.
3. Return `len([]rune(s))`.

## Examples

**Example 1:**

```
Input:  Measure("go")
Output: 2, 2, 2
```

**Example 2:**

```
Input:  Measure("héllo")
Output: 6, 5, 5
```

**Example 3:**

```
Input:  Measure("")
Output: 0, 0, 0
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **UTF-8 is variable width** | A rune occupies one to four bytes, so byte length is an upper bound on character count. |
| 2 | **`utf8.RuneCountInString`** | Counts without allocating; `[]rune(s)` allocates a `[]int32` of the same count. |
| 3 | **Which one an index means** | `s[i]` is a byte; ranging over a string yields runes with byte offsets. |

## Hint

Two of the three numbers always agree; only one of them is `len(s)`.

## Validate

```bash
make verify
```
