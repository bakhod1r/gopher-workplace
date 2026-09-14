# Fulfilment Lane Drain

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Fulfilment feeds two lanes — express and standard. At shutdown a drain pass empties both lanes into one work list so nothing is left in memory. Both lanes are closed by their producers; the drain returns when both are closed and empty.

Whenever the express lane closes first, the drain never comes back.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [prioritydrain.go](prioritydrain.go) so that:

1. Every order from both lanes ends up in the result.
2. The drain returns once both lanes are closed and drained.
3. A lane that closes first must not prevent the other from being read.
4. Two empty lanes return `nil`.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  express e1, standard s1
Output: [e1 s1] in some order
```

**Example 2:**

```
Input:  express (closed, empty), standard s1,s2
Output: [s1 s2]
```

**Example 3:**

```
Input:  both lanes closed and empty
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | A closed channel is always ready | It never blocks again, so its `select` arm competes on every single iteration — for ever. |
| 2 | Nil-ing a spent arm | Assigning `nil` to the local channel variable removes that arm, which is both the loop's progress and its exit condition. |
| 3 | The loop condition | `for express != nil || standard != nil` only terminates if the arms are actually retired. |
| 4 | Starvation vs. deadlock | Nothing is blocked here; the loop spins at full speed and still makes no progress. That is starvation. |

## Hint

Compare the two `!ok` branches. The standard lane does something the express lane forgot.

## Validate

```bash
make verify
```
