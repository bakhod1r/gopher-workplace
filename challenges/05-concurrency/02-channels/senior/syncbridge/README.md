# Sensor Calibration Bridge

**Level:** senior
**Topic:** 05-concurrency → 02-channels

## Context

Raw readings from the field gateway cross a calibration bridge before they reach the historian. The bridge is deliberately unbuffered: it is a hand-off, not a queue, so a stalled historian pushes back on the gateway instead of letting memory grow.

The relay never returns.

## Task

Find and fix the **single** bug between the `// CHANGE CODE BELOW THIS LINE` and `// CHANGE CODE ABOVE THIS LINE` markers in [syncbridge.go](syncbridge.go) so that:

1. Every reading is calibrated exactly once and returned in the original order.
2. An empty reading set returns `nil`.
3. The bridge stays unbuffered — do not make the channel a queue.
4. `RelayReadings` always returns.

Do **not** change the function signature or the tests.

## Examples

**Example 1:**

```
Input:  readings 1,2,3, calibrate adds 10
Output: [11 12 13]
```

**Example 2:**

```
Input:  readings 5, calibrate adds 10
Output: [15]
```

**Example 3:**

```
Input:  no readings
Output: nil
```

## Topics to Master

| # | Topic | What to understand |
|---|-------|---------------------|
| 1 | Unbuffered means rendezvous | A send completes only when a receive is executing. With one goroutine there is no second party. |
| 2 | Producer and consumer are two goroutines | Not a stylistic choice: a synchronous channel between two points in the *same* goroutine cannot progress. |
| 3 | The close travels with the producer | Whatever goroutine performs the sends performs the close. |
| 4 | Buffering is not the fix | Sizing the buffer to the input hides the deadlock and throws away the backpressure the bridge exists for. |

## Hint

Count the goroutines. Which one is supposed to receive the value the very first send is waiting to hand over?

## Validate

```bash
make verify
```
