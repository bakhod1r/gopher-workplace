# Watchdog Reset

## Intuition

Arming a timer once, at construction, measures the connection's *total age*. What the watchdog is supposed to measure is the *silence since the last heartbeat* — a window that moves forward every time the peer says something.

With the reset missing, the semantics quietly change from "kill the ones that stopped talking" to "kill every connection after `idle`, healthy or not". Every long-lived stream is cut, always at the same age, and the incident looks like a network problem rather than a bug: the connections were fine, and something killed them on a schedule.

`time.AfterFunc` returns a timer whose `Reset` pushes the firing time out again. Calling it under the same mutex that `Stop` uses is what keeps it safe against the timer's own goroutine.

## Approach

1. On each heartbeat, restart the idle window.
2. `w.timer.Reset(w.idle)` under the mutex the method already holds.

## Solution

```go
// The peer is alive: restart the idle window.
w.timer.Reset(w.idle)
```

## Walkthrough

- `TestQuietConnectionIsKilled` passes with the bug — a connection that never heartbeats is killed either way, which is the test people write first.
- `TestHeartbeatsKeepTheConnectionAlive` is the discriminator: heartbeats at `idle/4` for five idle windows, checking after each one that the stream is still up.
- `TestSilenceAfterHeartbeatsStillKills` prevents the trivial "fix" of disabling the watchdog after the first heartbeat.
- `TestParentCancellationEndsTheWatchdog` and `Stop` keep the other lifetimes intact.
- `TestManyConnectionsReleaseTheirTimers` is the scale form: 2_000 watchdogs created, heartbeated and stopped, with a goroutine settle proving `Stop` really releases them.
- The mutex is already there and is load-bearing: `Reset` from the connection's goroutine races with `Stop` from the shutdown path.

## Pitfalls

- A watchdog that never resets — the defect here; it silently becomes a maximum connection lifetime.
- `context.WithTimeout` for an idle timeout: a context's deadline cannot be extended, which is why this uses a timer plus `WithCancel`.
- Resetting a timer that has already fired and expecting the cancellation to be undone: `cancel` is irreversible, so the watchdog must be recreated, not revived.
- Calling `Reset` without holding the mutex: it races with `Stop`'s `timer.Stop()`.
