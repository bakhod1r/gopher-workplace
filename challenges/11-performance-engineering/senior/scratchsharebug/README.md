# Two Requests Get Each Other's Labels

**Level:** senior  
**Topic:** 11-performance-engineering

## Context

A shared renderer produces labels like `req-41`. Under concurrency the logs contain `req-441`, `req-4`, and occasionally a label with two ids spliced together. Every call is passed the right id; the corruption happens between the argument and the returned string. Run one request at a time and it is flawless.

## Task

Fix the single planted bug in [scratchsharebug.go](scratchsharebug.go):

1. Find and fix the one bug so concurrent calls cannot interfere with one another.
2. Sequential behaviour and the label format must not change.
3. Do not add a mutex — concurrent calls must not serialise behind each other.

Change only the code between the `CHANGE CODE` markers.

## Examples

**Example 1:**

```
Input:  NewRenderer("req").Label(7)
Output: "req-7"
```

**Example 2:**

```
Input:  100 goroutines each labelling 0..199
Output: every result matches its own id
```

**Example 3:**

```
Input:  NewRenderer("x").Label(-3)
Output: "x--3"
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | **Shared mutable scratch** | A per-object buffer makes every method call a writer to the same memory. |
| 2 | **Read-only receivers scale** | State that is never written can be shared freely; state that is written cannot. |
| 3 | **A stack buffer is free** | A small local array that does not escape costs no allocation and is per-call by construction. |

## Hint

Two goroutines calling `Label` write into the same backing array.

## Validate

```bash
make verify
```
